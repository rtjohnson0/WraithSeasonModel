import unittest
from datetime import datetime, timezone
from provider_background_window import allowed


class BackgroundWindowTests(unittest.TestCase):
    def test_delayed_jobs_do_not_compete_with_pregame(self):
        # Winter 10:00 ET, 30 minutes remaining.
        before = datetime(2026, 12, 23, 15, tzinfo=timezone.utc)
        self.assertTrue(allowed(before, 30, "schedule"))
        self.assertFalse(allowed(before, 31, "schedule"))
        self.assertFalse(allowed(before, 240, "push"))
        self.assertFalse(allowed(before.replace(hour=17), 15, "schedule"))

    def test_dst_and_deliberate_manual_runs(self):
        summer = datetime(2026, 7, 23, 14, tzinfo=timezone.utc)
        self.assertTrue(allowed(summer, 30, "schedule"))
        self.assertFalse(allowed(summer, 31, "schedule"))
        self.assertTrue(allowed(summer.replace(hour=22), 30, "workflow_dispatch"))
