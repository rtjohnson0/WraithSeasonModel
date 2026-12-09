import unittest
from datetime import date
from v22_rolling_audit import audit

class RollingAuditTest(unittest.TestCase):
    def row(self, **changes):
        r = dict(date="2026-12-07", result="WIN", audit_version=2,
                 game_id=1, player_id=2, source_game_id=1, source_player_id=2,
                 logged_at="2026-12-07T12:00:00Z", tip="2026-12-07T23:00:00Z",
                 prob=.75, stat="assists", side="UNDER", line=5.5)
        r.update(changes)
        return r

    def test_earliest_and_invalid(self):
        rows = [self.row(result="LOSS", logged_at="2026-12-07T13:00:00Z"),
                self.row(), self.row(player_id=3),
                self.row(logged_at="2026-12-08T00:00:00Z")]
        result = audit(rows, date(2026,12,8))
        g = next(g for g in result["groups"] if g["window"]==7 and g["group"]=="all")
        self.assertEqual(g["questions"], 1)
        self.assertEqual(g["wins"], 1)
        self.assertAlmostEqual(g["brier"], .0625)
        self.assertTrue(g["insufficientEvidence"])
        self.assertEqual(result["excluded"]["identity_or_audit"], 1)
        self.assertEqual(result["excluded"]["not_pregame"], 1)

    def test_stale_window(self):
        result = audit([self.row()], date(2026,12,20))
        self.assertFalse(any(g["window"]==7 for g in result["groups"]))
        self.assertEqual(result["latestIncludedDate"], "2026-12-07")

if __name__ == "__main__":
    unittest.main()
