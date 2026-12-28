import unittest
from datetime import datetime
from zoneinfo import ZoneInfo
from workflow_mode import select

class ModeTests(unittest.TestCase):
    def test_engine_push_window(self):
        from workflow_mode import push_refresh
        now = datetime(2026,12,28,16,tzinfo=ZoneInfo('America/New_York'))
        self.assertFalse(push_refresh(['site/src/V3.jsx','internal/v3/engine_test.go','data/live.json'],now))
        for path in ['internal/v3/selection_overlap.go','scripts/pregame_scheduler.py','cmd/v3/main.go']:
            self.assertTrue(push_refresh([path],now))
            self.assertFalse(push_refresh([path],now.replace(hour=10)))

    def test_dst_pair_and_queue_delay(self):
        for month, accepted, rejected in [(7,13,14),(11,14,13)]:
            # An evening queue start still resolves the intended morning cron slot.
            now=datetime(2026,month,10,22,tzinfo=ZoneInfo('America/New_York'))
            self.assertEqual(select('schedule','',f'17 {accepted} * * *','main','main',now),('daily',True))
            self.assertEqual(select('schedule','',f'17 {rejected} * * *','main','main',now),('daily',False))
    def test_independent_settlement_dst_and_manual(self):
        for month, accepted, rejected in [(7,10,11),(12,11,10)]:
            now=datetime(2026,month,10,9,tzinfo=ZoneInfo('America/New_York'))
            self.assertEqual(select('schedule','',f'23 {accepted} * * *','main','main',now),('settle',True))
            self.assertEqual(select('schedule','',f'23 {rejected} * * *','main','main',now),('settle',False))
        self.assertEqual(select('workflow_dispatch','settle','','main','main'),('settle',True))

    def test_morning_settlement_retry_dst_pair(self):
        for month, accepted, rejected in [(7,14,15),(12,15,14)]:
            now=datetime(2026,month,10,11,tzinfo=ZoneInfo('America/New_York'))
            self.assertEqual(select('schedule','',f'53 {accepted} * * *','main','main',now),('settle',True))
            self.assertEqual(select('schedule','',f'53 {rejected} * * *','main','main',now),('settle',False))

    def test_half_hourly_pregame_window(self):
        cron='7,37 0-4,15-23 * * *'
        for month in (1,7):
            for hour,active in ((0,False),(10,False),(11,True),(17,True),(23,True)):
                now=datetime(2026,month,10,hour,37,tzinfo=ZoneInfo('America/New_York'))
                self.assertEqual(select('schedule','',cron,'main','main',now),('pretip',active))

    def test_manual_mode_and_branch(self):
        self.assertEqual(select('workflow_dispatch','site','','main','main'),('site',True))
        self.assertEqual(select('workflow_dispatch','fast','','main','main'),('fast',True))
        self.assertEqual(select('workflow_dispatch','daily','','main','main'),('daily',True))
        self.assertEqual(select('push','','','main','main'),('site',True))
        self.assertEqual(select('push','daily','','main','main'),('daily',True))
        self.assertEqual(select('push','pretip','','main','main'),('pretip',True))
        self.assertEqual(select('push','fast','','main','main'),('site',True))
        with self.assertRaises(ValueError):select('workflow_dispatch','site','','feature','main')

if __name__=='__main__':unittest.main()
