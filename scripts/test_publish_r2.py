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
