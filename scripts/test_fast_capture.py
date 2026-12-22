import unittest
from datetime import datetime, timezone, timedelta
from verify_fast_capture import inspect
class CaptureTests(unittest.TestCase):
    def test_missing_and_partial_capture(self):
        now=datetime(2026,12,22,22,tzinfo=timezone.utc)
        start=now-timedelta(minutes=10)
        board={"date":"2026-12-22","games":[{"id":1,"tip":(now+timedelta(hours=1)).isoformat()}]}
        self.assertIn("DEGRADED",inspect(board,{},start,now))
        live={"date":board["date"],"at":now.isoformat(),"rows":[]}
        self.assertIn("DEGRADED",inspect(board,live,start,now))
        live["rows"]=[{"game_id":1,"quote_at":now.isoformat(),"source_updated_at":now.isoformat()}]
        self.assertIn("OK",inspect(board,live,start,now))
        live["rows"][0]["quote_at"]=(now-timedelta(minutes=31)).isoformat()
        self.assertIn("DEGRADED",inspect(board,live,start,now))
        board["games"]=[]
        self.assertIn("OK",inspect(board,{},start,now))

    def test_writer_lock_shared_by_both_production_workflows(self):
        from pathlib import Path
        root=Path(__file__).resolve().parents[1]/".github/workflows"
        groups=[]
        for filename in ("daily.yml","game-market-refresh.yml"):
            workflow=(root/filename).read_text()
            groups.append(next(line.strip() for line in workflow.splitlines() if line.strip().startswith("group: wraithpicks-")))
            self.assertIn("branches: [main]",workflow)
        self.assertEqual(groups[0],groups[1])
        self.assertIn("github.event.repository.default_branch",groups[0])
