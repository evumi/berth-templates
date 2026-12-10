#!/usr/bin/env python3
"""Publish dist/catalog.json to the public R2 origin; commit the latest.json pointer last.

Same shape as Berth's scripts/ci/publish-r2.py:
  <prefix>/v1/catalog/<sha256>.json  immutable, content addressed, never overwritten
  <prefix>/v1/latest.json.minisig    no-store minisign signature of v1/latest.json
  <prefix>/v1/latest.json            no-store pointer {schema, sha256, size, path, commit, published_at}
Every object is downloaded back through the public origin and compared before the pointer moves.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import urllib.request
from urllib.parse import urlsplit

SCHEMA = 1


def digest(path):
    h = hashlib.sha256()
    with path.open('rb') as f:
        for b in iter(lambda: f.read(1024 * 1024), b''):
            h.update(b)
    return h.hexdigest()


def prepare(directory):
    catalog = directory / 'catalog.json'
    if catalog.is_symlink() or not catalog.is_file() or catalog.stat().st_size <= 0:
        raise ValueError('catalog.json must be a regular, non-empty file')
    sha = digest(catalog)
    recorded = (directory / 'catalog.sha256').read_text().strip()
    if recorded != sha:
        raise ValueError('catalog.sha256 does not match catalog.json')
    data = json.loads(catalog.read_text())
    if data.get('schema') != SCHEMA or not isinstance(data.get('templates'), list) or not data['templates']:
        raise ValueError('Unexpected catalog schema')
    ids = [t.get('id') for t in data['templates']]
    if len(set(ids)) != len(ids) or not all(isinstance(i, str) and re.fullmatch(r'[a-z0-9][a-z0-9-]{0,40}', i) for i in ids):
        raise ValueError('Invalid or duplicate template ids')
    return catalog, sha


class Publisher:
    def __init__(self):
        self.bucket = os.environ['R2_BUCKET']
        account = os.environ['R2_ACCOUNT_ID']
        self.prefix = os.environ.get('R2_PREFIX', 'berth-templates')
        origin = os.environ['R2_PUBLIC_URL'].rstrip('/')
        u = urlsplit(origin)
        if u.scheme != 'https' or not u.hostname or u.username is not None or u.query or u.fragment or u.path or u.port or u.hostname.endswith(('.r2.dev', '.r2.cloudflarestorage.com')):
            raise ValueError('R2_PUBLIC_URL must be an HTTPS custom-domain origin')
        if not re.fullmatch(r'[a-f0-9]{32}', account) or not re.fullmatch(r'[a-z0-9][a-z0-9-]{1,61}[a-z0-9]', self.bucket) or not re.fullmatch(r'[A-Za-z0-9_-]+(?:/[A-Za-z0-9_-]+)*', self.prefix):
            raise ValueError('Invalid R2 account, bucket or prefix')
        self.public = origin + '/' + self.prefix
        self.endpoint = f'https://{account}.r2.cloudflarestorage.com'
        self.env = dict(os.environ, AWS_ACCESS_KEY_ID=os.environ['R2_ACCESS_KEY_ID'], AWS_SECRET_ACCESS_KEY=os.environ['R2_SECRET_ACCESS_KEY'], AWS_DEFAULT_REGION='auto', AWS_EC2_METADATA_DISABLED='true', AWS_REQUEST_CHECKSUM_CALCULATION='when_required', AWS_RESPONSE_CHECKSUM_VALIDATION='when_required')

    def aws(self, *args):
        r = subprocess.run(['aws', '--endpoint-url', self.endpoint, 's3api', *args], env=self.env, capture_output=True, text=True)
        if r.returncode:
            if '(NoSuchKey)' in r.stderr or '(404)' in r.stderr or '(NotFound)' in r.stderr:
                return None
            raise RuntimeError('R2 request failed: ' + args[0])
        return json.loads(r.stdout or '{}')

    def put(self, key, path, immutable=True):
        sha = digest(path)
        existing = self.aws('head-object', '--bucket', self.bucket, '--key', self.prefix + '/' + key)
        if immutable and existing is not None:
            if existing.get('Metadata', {}).get('sha256') != sha or existing['ContentLength'] != path.stat().st_size:
                raise ValueError('Refusing to overwrite immutable object: ' + key)
            return
        content_type = 'application/json' if key.endswith('.json') else 'text/plain; charset=utf-8'
        result = self.aws('put-object', '--bucket', self.bucket, '--key', self.prefix + '/' + key, '--body', str(path), '--metadata', 'sha256=' + sha, '--cache-control', 'public, max-age=31536000, immutable' if immutable else 'no-store', '--content-type', content_type)
        if result is None:
            raise RuntimeError('R2 upload failed')

    def verify(self, key, path):
        req = urllib.request.Request(self.public + '/' + key, headers={'Cache-Control': 'no-cache', 'User-Agent': 'berth-templates-publisher'})
        with urllib.request.urlopen(req, timeout=60) as r:
            body = r.read()
        if body != path.read_bytes():
            raise ValueError('Public download verification failed: ' + key)


def pointer(sha, size, commit, published_at):
    return dict(schema=SCHEMA, sha256=sha, size=size, path=f'v1/catalog/{sha}.json', commit=commit, published_at=published_at)


def pointer_bytes(sha, size, commit, published_at):
    return (json.dumps(pointer(sha, size, commit, published_at), sort_keys=True, indent=2) + '\n').encode()


def write_pointer(directory, commit, published_at):
    catalog, sha = prepare(directory)
    latest = directory / 'latest.json'
    latest.write_bytes(pointer_bytes(sha, catalog.stat().st_size, commit, published_at))
    print('Wrote pointer:', latest, sha, flush=True)
    return latest, sha


def validate_signature(sig_path):
    if sig_path.is_symlink() or not sig_path.is_file() or sig_path.stat().st_size <= 0:
        raise ValueError('latest.json.minisig must be a regular, non-empty file')
    lines = [line for line in sig_path.read_text(encoding='utf-8').splitlines() if line.strip()]
    if len(lines) < 4 or not lines[0].startswith('untrusted comment:'):
        raise ValueError('latest.json.minisig is not a valid minisign signature')


def publish(publisher, directory, commit, published_at, require_signature=False):
    catalog, sha = prepare(directory)
    expected_latest = pointer_bytes(sha, catalog.stat().st_size, commit, published_at)
    sig_path = directory / 'latest.json.minisig'
    latest_path = directory / 'latest.json'
    signed = sig_path.exists() or sig_path.is_symlink()
    if require_signature and not signed:
        raise ValueError('latest.json.minisig is required')
    if signed:
        if latest_path.is_symlink() or not latest_path.is_file() or latest_path.read_bytes() != expected_latest:
            raise ValueError('latest.json must match the catalog pointer signed by latest.json.minisig')
        validate_signature(sig_path)
    key = f'v1/catalog/{sha}.json'
    publisher.put(key, catalog)
    publisher.verify(key, catalog)
    print('Verified public catalog:', key, flush=True)
    if signed:
        publisher.put('v1/latest.json.minisig', sig_path, immutable=False)
        publisher.verify('v1/latest.json.minisig', sig_path)
        print('Verified public pointer signature: v1/latest.json.minisig', flush=True)
        publisher.put('v1/latest.json', latest_path, immutable=False)
        publisher.verify('v1/latest.json', latest_path)
    else:
        with tempfile.TemporaryDirectory() as d:
            latest = Path(d) / 'latest.json'
            latest.write_bytes(expected_latest)
            publisher.put('v1/latest.json', latest, immutable=False)
            publisher.verify('v1/latest.json', latest)
    print('Published catalog', sha)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('directory', type=Path)
    parser.add_argument('--commit', required=True)
    parser.add_argument('--published-at', required=True)
    parser.add_argument('--write-pointer', action='store_true')
    parser.add_argument('--require-signature', action='store_true')
    args = parser.parse_args()
    if not re.fullmatch(r'[0-9a-f]{40}', args.commit):
        raise SystemExit('--commit must be a full commit sha')
    if args.write_pointer:
        write_pointer(args.directory, args.commit, args.published_at)
    else:
        publish(Publisher(), args.directory, args.commit, args.published_at, require_signature=args.require_signature)
