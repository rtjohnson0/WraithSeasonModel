import unittest
from datetime import datetime, timedelta, timezone
from pregame_scheduler import decision, ROUTINE, NEAR_TIP

class SchedulerTests(unittest.TestCase):
    def setUp(self):
        self.now = datetime(2026, 12, 16, 23, 0, tzinfo=timezone.utc)

    def board(self, minutes, age=180):
        return {"date": "2026-12-16", "at": (self.now-timedelta(minutes=age)).isoformat(),
                "games": [{"id": i, "tip": (self.now+timedelta(minutes=m)).isoformat()}
                          for i, m in enumerate(minutes)]}

    def test_routine_and_manual(self):
        self.assertTrue(decision("schedule", ROUTINE, {}, self.now)[0])
        self.assertTrue(decision("workflow_dispatch", "", {}, self.now)[0])

    def test_tip_window(self):
        for m in (20, 27, 35, 40, 60, 80):
            self.assertTrue(decision("schedule", NEAR_TIP, self.board([m]), self.now)[0])
        for m in (-10, 0, 19, 36, 39, 81, 180):
            self.assertFalse(decision("schedule", NEAR_TIP, self.board([m]), self.now)[0])

    def test_dedup_and_staggered_games(self):
        self.assertFalse(decision("schedule", NEAR_TIP, self.board([60], age=15), self.now)[0])
        self.assertTrue(decision("schedule", NEAR_TIP, self.board([40, 75], age=15), self.now)[0])

    def test_late_lineup_pass_has_own_dedup(self):
        self.assertTrue(decision("schedule", NEAR_TIP, self.board([25], age=35), self.now)[0])
        self.assertFalse(decision("schedule", NEAR_TIP, self.board([25], age=5), self.now)[0])
        self.assertTrue(decision("schedule", NEAR_TIP, self.board([25, 80], age=5), self.now)[0])

    def test_missing_and_stale(self):
        self.assertFalse(decision("schedule", NEAR_TIP, {}, self.now)[0])
        b = self.board([60])
        b["date"] = "2026-12-15"
        self.assertFalse(decision("schedule", NEAR_TIP, b, self.now)[0])

    def test_eastern_date_after_utc_midnight(self):
        self.now = datetime(2026, 12, 17, 1, 0, tzinfo=timezone.utc)
        self.assertTrue(decision("schedule", NEAR_TIP, self.board([60]), self.now)[0])

if __name__ == "__main__":
    unittest.main()
