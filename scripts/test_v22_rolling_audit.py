import unittest
from datetime import date
from v22_rolling_audit import audit, evaluation_coverage
from pathlib import Path
from tempfile import TemporaryDirectory
import json

class RollingAuditTest(unittest.TestCase):
    def row(self, **changes):
        r = dict(date="2026-12-07", result="WIN", audit_version=2,
                 game_id=1, player_id=2, source_game_id=1, source_player_id=2,
                 logged_at="2026-12-07T12:00:00Z", tip="2026-12-07T23:00:00Z",
                 prob=.75, stat="assists", side="UNDER", line=5.5)
        r.update(dict(period="game",rotation={"policy":"rotation-v5"},settlement_version=1,source_hash="fixture",source_date="2026-12-07",source_team_id=1,player="Test",source_player="Test",actual=4,quote_at="2026-12-07T11:59:00Z",source_updated_at="2026-12-07T11:59:00Z",source_fetched_at="2026-12-08T04:00:00Z"))
        if changes.get("result")=="LOSS":r["actual"]=7
        r.update(changes)
        return r

    def test_earliest_and_invalid(self):
        rows = [self.row(result="LOSS", logged_at="2026-12-07T12:01:00Z"),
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

    def test_lab_coverage_does_not_masquerade_as_current(self):
        with TemporaryDirectory() as folder:
            data=Path(folder)
            (data/"v21_lab.json").write_text(json.dumps(dict(through="2026-11-21",model="rotation-v4",dates=4)))
            coverage=evaluation_coverage(data,date(2026,12,7))
            self.assertEqual(coverage["v21Lab"]["lagDays"],16)
            self.assertEqual(len(coverage["warnings"]),2)
            self.assertEqual(coverage["replayDecisionFiles"],0)

    def test_other_policy_replays_do_not_count_as_v5(self):
        with TemporaryDirectory() as folder:
            data=Path(folder)
            replay=data/"v2_rotation/context/replay"
            replay.mkdir(parents=True)
            (replay/"decisions_2026-12-07.jsonl").write_text("{}")
            (replay/"model_example.json").write_text("{}")
            report=evaluation_coverage(data,date(2026,12,7))
            self.assertEqual(report["replayDecisionFiles"],0)
            self.assertEqual(report["replayModelFiles"],0)
            guarded=data/"v2_rotation/guarded/replay"
            guarded.mkdir(parents=True)
            (guarded/"decisions_2026-12-07.jsonl").write_text("{}")
            (guarded/"model_example.json").write_text("{}")
            report=evaluation_coverage(data,date(2026,12,7))
            self.assertEqual(report["replayDecisionFiles"],1)
            self.assertEqual(report["replayModelFiles"],1)

    def test_stale_window(self):
        result = audit([self.row()], date(2026,12,20))
        self.assertFalse(any(g["window"]==7 for g in result["groups"]))
        self.assertEqual(result["latestIncludedDate"], "2026-12-07")

    def test_rejects_unverified_or_wrong_cohort(self):
        cases = [({"period":"1q"}, "wrong_period_stat_or_policy"),
                 ({"rotation":{"policy":"rotation-v4"}}, "wrong_period_stat_or_policy"),
                 ({"source_hash":""}, "settlement_provenance"),
                 ({"source_player":"Somebody else"}, "settlement_provenance"),
                 ({"actual":9}, "grade_mismatch"),
                 ({"quote_at":"2026-12-07T10:00:00Z"}, "quote_or_final_timing"),
                 ({"source_fetched_at":"2026-12-07T10:00:00Z"}, "quote_or_final_timing"),
                 ({"quote_at":"2026-12-07T12:01:00Z"}, "quote_or_final_timing"),
                 ({"prob":float("nan")}, "invalid")]
        for change, reason in cases:
            with self.subTest(change=change):
                result=audit([self.row(**change)], date(2026,12,8))
                self.assertEqual(result["excluded"], {reason:1})
                self.assertFalse(result["groups"])

    def test_corrected_final_is_order_independent(self):
        old=self.row()
        revised=self.row(result="LOSS", source_fetched_at="2026-12-09T04:00:00Z")
        for rows in ([old,revised],[revised,old]):
            result=audit(rows,date(2026,12,8))
            self.assertEqual(result["duplicatesCollapsed"],1)
            self.assertTrue(all(g["wins"]==0 for g in result["groups"]))

    def test_windows_and_clustered_evidence(self):
        rows=[]
        for day in range(1,8):
            for player in range(10):
                rows.append(self.row(date=f"2026-12-{day:02}", source_date=f"2026-12-{day:02}", player_id=player+1,source_player_id=player+1))
        report=audit(rows,date(2026,12,8))
        g=next(g for g in report["groups"] if g["window"]==7 and g["group"]=="all")
        self.assertEqual(g["questions"],60)
        self.assertEqual(g["dates"],6)
        self.assertFalse(g["insufficientEvidence"])
        self.assertIsNotNone(g["dateClusteredSE"])
        self.assertEqual(sum(b["questions"] for b in g["calibrationBins"]),60)
        self.assertEqual(report["lagDays"],1)

if __name__ == "__main__":
    unittest.main()
