import importlib.util
import json
from pathlib import Path
import tempfile
import unittest

spec = importlib.util.spec_from_file_location('publish_r2', Path(__file__).with_name('publish-r2.py'))
publish_r2 = importlib.util.module_from_spec(spec)
spec.loader.exec_module(publish_r2)


class FakePublisher:
    def __init__(self):
        self.objects, self.order = {}, []

    def put(self, key, path, immutable=True):
        data = path.read_bytes()
        if immutable and key in self.objects and self.objects[key] != data:
            raise ValueError('Refusing to overwrite immutable object: ' + key)
        self.objects[key] = data
        self.order.append(key)

    def verify(self, key, path):
        if self.objects[key] != path.read_bytes():
            raise ValueError('mismatch')


def write(d, templates):
    body = (json.dumps(dict(schema=1, templates=templates), indent=2) + '\n').encode()
    (d / 'catalog.json').write_bytes(body)
    (d / 'catalog.sha256').write_text(publish_r2.digest(d / 'catalog.json') + '\n')


class PublishTest(unittest.TestCase):
    def test_catalog_before_pointer(self):
        with tempfile.TemporaryDirectory() as d:
            d = Path(d)
            write(d, [{'id': 'magpie'}])
            p = FakePublisher()
            publish_r2.publish(p, d, 'a' * 40, '2026-10-31T00:00:00Z')
            sha = publish_r2.digest(d / 'catalog.json')
            self.assertEqual(p.order, [f'v1/catalog/{sha}.json', 'v1/latest.json'])
            latest = json.loads(p.objects['v1/latest.json'])
            self.assertEqual(latest['sha256'], sha)
            self.assertEqual(latest['path'], f'v1/catalog/{sha}.json')

    def test_signed_catalog_uploads_signature_before_pointer(self):
        with tempfile.TemporaryDirectory() as d:
            d = Path(d)
            write(d, [{'id': 'magpie'}])
            commit = 'b' * 40
            published_at = '2026-12-10T00:00:00Z'
            publish_r2.write_pointer(d, commit, published_at)
            sig = 'untrusted comment: signature\nRWSigLine\ntrusted comment: berth-templates test\nGlobalSigLine\n'
            (d / 'latest.json.minisig').write_text(sig, encoding='utf-8')
            p = FakePublisher()
            publish_r2.publish(p, d, commit, published_at, require_signature=True)
            sha = publish_r2.digest(d / 'catalog.json')
            self.assertEqual(p.order, [f'v1/catalog/{sha}.json', 'v1/latest.json.minisig', 'v1/latest.json'])
            self.assertEqual(p.objects['v1/latest.json.minisig'].decode('utf-8'), sig)
            self.assertEqual(json.loads(p.objects['v1/latest.json'])['commit'], commit)

    def test_require_signature_rejects_missing_mismatched_or_malformed(self):
        commit = 'c' * 40
        published_at = '2026-12-10T00:00:00Z'
        with tempfile.TemporaryDirectory() as d:
            d = Path(d)
            write(d, [{'id': 'magpie'}])
            publish_r2.write_pointer(d, commit, published_at)
            p = FakePublisher()
            with self.assertRaises(ValueError):
                publish_r2.publish(p, d, commit, published_at, require_signature=True)
            self.assertEqual(p.order, [])
            (d / 'latest.json.minisig').write_text('not a minisig\n', encoding='utf-8')
            with self.assertRaises(ValueError):
                publish_r2.publish(p, d, commit, published_at, require_signature=True)
            self.assertEqual(p.order, [])
            (d / 'latest.json.minisig').write_text(
                'untrusted comment: sig\nline2\ntrusted comment: ok\nline4\n',
                encoding='utf-8',
            )
            (d / 'latest.json').write_text('{"tampered": true}\n', encoding='utf-8')
            with self.assertRaises(ValueError):
                publish_r2.publish(p, d, commit, published_at, require_signature=True)
            self.assertEqual(p.order, [])

    def test_rejects_stale_digest(self):
        with tempfile.TemporaryDirectory() as d:
            d = Path(d)
            write(d, [{'id': 'magpie'}])
            (d / 'catalog.sha256').write_text('0' * 64 + '\n')
            with self.assertRaises(ValueError):
                publish_r2.prepare(d)

    def test_rejects_duplicate_or_bad_ids(self):
        for templates in ([{'id': 'a'}, {'id': 'a'}], [{'id': 'Bad'}], []):
            with tempfile.TemporaryDirectory() as d:
                d = Path(d)
                write(d, templates)
                with self.assertRaises(ValueError):
                    publish_r2.prepare(d)


if __name__ == '__main__':
    unittest.main()
