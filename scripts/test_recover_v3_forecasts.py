import json
import tempfile
import unittest
from pathlib import Path
from recover_v3_forecasts import recover

class V3RecoveryTests(unittest.TestCase):
    def test_recover_first_capture_without_losing_current_rows(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            target = root / "v3_production_forecasts.jsonl"
            source = root / "retained.jsonl"
            a = dict(policy="v3-opportunity-v1", date="2026-12-20", game_id=1,
                     player_id=1, stat="points", logged_at="2026-12-20T17:00:00Z")
            earlier = dict(a, logged_at="2026-12-20T16:00:00Z")
            new = dict(a, player_id=2)
            target.write_text(json.dumps(a)+"\n"+json.dumps(new)+"\n")
            source.write_text(json.dumps(earlier)+"\n")
            recover(source,target)
            self.assertEqual([json.loads(x) for x in target.read_text().splitlines()], [earlier,new])
