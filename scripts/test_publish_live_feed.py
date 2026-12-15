import unittest
from datetime import datetime, timezone, timedelta
from publish_live_feed import combine

class FeedTests(unittest.TestCase):
    def test_no_games_and_end_clear(self):
        now=datetime.now(timezone.utc)
        base={"schema":1,"date":"2026-12-15","capturedAt":now.isoformat(),"plays":[]}
        self.assertIsNone(combine(None,base,now))
        old={**base,"capturedAt":(now-timedelta(minutes=1)).isoformat(),"plays":[{"player":"Test"}]}
        self.assertEqual(combine(old,base,now)["plays"],[])
        self.assertIsNone(combine(base,old,now))
    def test_stale_rejected(self):
        now=datetime.now(timezone.utc)
        with self.assertRaises(ValueError):
            combine(None,{"schema":1,"capturedAt":(now-timedelta(minutes=10)).isoformat(),"plays":[]},now)
