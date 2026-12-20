import json
import tempfile
import unittest
from pathlib import Path
from ledger_storage import pack, hydrate, canonical, folder, is_shard

class LedgerStorageTests(unittest.TestCase):
    def test_round_trip_and_append(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            path = canonical("v2_guardedlog", root)
            rows = [{"date":"2026-12-15","value":1,"unknown":{"a":2}},
                    {"date":"2026-12-16","value":2}]
            raw = "".join(json.dumps(row)+"\n" for row in rows)
            path.write_text(raw)
            pack(root)
            self.assertFalse(path.exists())
            self.assertEqual(len(list(folder("v2_guardedlog",root).glob("*.jsonl"))),2)
            hydrate(root)
            self.assertEqual(path.read_text(), raw)
            with path.open("a") as out:
                out.write(json.dumps(dict(date="2026-12-17",value=3))+"\n")
            pack(root)
            hydrate(root)
            self.assertEqual(len(path.read_text().splitlines()),3)
            with self.assertRaises(RuntimeError):
                hydrate(root)

    def test_v3_production_round_trip_preserves_frozen_rows(self):
        for name in ("v3_production_forecasts", "v3_production_settled"):
            with self.subTest(name=name), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                path = canonical(name, root)
                rows = [{"date": "2026-12-18", "player_id": 1, "next": {"rotation": [1, 2]}},
                        {"date": "2026-12-20", "player_id": 2, "grade": {"result": "WIN"}}]
                raw = "".join(json.dumps(row) + "\n" for row in rows)
                path.write_text(raw)
                pack(root)
                self.assertFalse(path.exists())
                self.assertEqual(len(list(folder(name, root).glob("*.jsonl"))), 2)
                self.assertTrue(is_shard("data/ledger_shards/" + name + "/2026-12-20.jsonl"))
                hydrate(root)
                self.assertEqual(path.read_text(), raw)

    def test_invalid_date_preserves_original(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            path = canonical("v2_guardedsettled",root)
            path.write_text('{"date":"../bad"}\n')
            with self.assertRaises(ValueError):
                pack(root)
            self.assertTrue(path.exists())

    def test_state_path_allowlist(self):
        self.assertTrue(is_shard("data/ledger_shards/v2_guardedlog/2026-12-16.jsonl"))
        self.assertFalse(is_shard("data/ledger_shards/other/2026-12-16.jsonl"))

if __name__ == "__main__":
    unittest.main()
