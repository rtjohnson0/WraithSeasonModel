import unittest
from pathlib import Path

class FreshRosterTest(unittest.TestCase):
    def test_each_linux_prediction_path_refreshes_roster_before_snapshot(self):
        scripts = Path(__file__).parent
        for name in ("daily.sh", "fast_pregame.sh", "pretip.sh"):
            script = (scripts / name).read_text()
            self.assertIn("set -euo pipefail", script)
            before = script.split("go run ./cmd/pull snapshot")[0]
            self.assertIn("go run ./cmd/pull players", before, name)
            self.assertNotIn("go run ./cmd/pull players ||", before, name)
