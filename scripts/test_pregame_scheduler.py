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
        for m in (12, 19, 20, 27, 35, 36, 39, 40, 60, 80, 90):
            self.assertTrue(decision("schedule", NEAR_TIP, self.board([m]), self.now)[0])
        for m in (-10, 0, 11, 91, 180):
            self.assertFalse(decision("schedule", NEAR_TIP, self.board([m]), self.now)[0])

    def test_dedup_and_staggered_games(self):
        self.assertFalse(decision("schedule", NEAR_TIP, self.board([60], age=15), self.now)[0])
        self.assertTrue(decision("schedule", NEAR_TIP, self.board([40, 75], age=15), self.now)[0])

    def test_late_lineup_pass_has_own_dedup(self):
        self.assertTrue(decision("schedule", NEAR_TIP, self.board([25], age=35), self.now)[0])
        self.assertFalse(decision("schedule", NEAR_TIP, self.board([25], age=5), self.now)[0])
        self.assertTrue(decision("schedule", NEAR_TIP, self.board([25, 90], age=5), self.now)[0])

    def test_delayed_cron_between_windows_and_final_cutoff(self):
        self.assertTrue(decision("schedule", NEAR_TIP, self.board([38], age=10), self.now)[0])
        self.assertFalse(decision("schedule", NEAR_TIP, self.board([38], age=1), self.now)[0])
        self.assertTrue(decision("schedule", NEAR_TIP, self.board([13], age=40), self.now)[0])
        self.assertFalse(decision("schedule", NEAR_TIP, self.board([11]), self.now)[0])

    def test_missing_and_stale(self):
        self.assertFalse(decision("schedule", NEAR_TIP, {}, self.now)[0])
        b = self.board([60])
        b["date"] = "2026-12-15"
        self.assertFalse(decision("schedule", NEAR_TIP, b, self.now)[0])

    def test_eastern_date_after_utc_midnight(self):
        self.now = datetime(2026, 12, 17, 1, 0, tzinfo=timezone.utc)
        self.assertTrue(decision("schedule", NEAR_TIP, self.board([60]), self.now)[0])

    def test_actual_quote_age_not_deployment_timestamp(self):
        board = self.board([180, 210], age=1)
        def row(game, age, source_age=1):
            return {"game_id": game, "quote_at": (self.now-timedelta(minutes=age)).isoformat(),
                    "source_updated_at": (self.now-timedelta(minutes=source_age)).isoformat()}
        live = {"date": board["date"], "rows": [row(0, 2), row(1, 16)]}
        self.assertTrue(decision("schedule", NEAR_TIP, board, self.now, live)[0])
        live["rows"][1] = row(1, 2)
        self.assertFalse(decision("schedule", NEAR_TIP, board, self.now, live)[0])
        live["rows"][1] = row(1, 2, 350)
        self.assertTrue(decision("schedule", NEAR_TIP, board, self.now, live)[0])
        live["date"] = "2026-12-15"
        self.assertTrue(decision("schedule", NEAR_TIP, board, self.now, live)[0])

    def test_freshness_respects_cutoff_and_off_hours(self):
        self.assertFalse(decision("schedule", NEAR_TIP, self.board([11]), self.now, {})[0])
        self.now = datetime(2026, 12, 16, 15, tzinfo=timezone.utc)
        self.assertFalse(decision("schedule", NEAR_TIP, self.board([180]), self.now, {})[0])

    def test_publication_buffer_and_partial_feed(self):
        self.now = datetime(2026, 12, 16, 16, 30, tzinfo=timezone.utc)
        board = self.board([240])
        row = {"game_id": 0, "source_updated_at": self.now.isoformat(),
               "quote_at": (self.now-timedelta(minutes=10)).isoformat()}
        live = {"date": board["date"], "rows": [row]}
        self.assertTrue(decision("schedule", NEAR_TIP, board, self.now, live)[0])
        row["quote_at"] = self.now.isoformat()
        self.assertFalse(decision("schedule", NEAR_TIP, board, self.now, live)[0])
        live["rows"].append({"game_id": 0})
        self.assertTrue(decision("schedule", NEAR_TIP, board, self.now, live)[0])

if __name__ == "__main__":
    unittest.main()
