import json
import tempfile
import unittest
from datetime import datetime, timezone
from pathlib import Path
from auto_train_v3 import train

class AutomaticV3TrainingTests(unittest.TestCase):
    def test_success_then_reuse_then_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            data = Path(tmp) / "data"
            evidence = Path(tmp) / "evidence"
            data.mkdir()
            (data / "model.json").write_text('{"trained_before":"2026-11-17"}')
            (data / "calibration.json").write_text('{}')
            now = datetime(2026, 12, 15, 15, tzinfo=timezone.utc)
            plan = {"modelID":"abc", "asOf":"2026-12-15T15:00:00Z",
                    "trainedBefore":"2026-12-14", "choices":{"assists":{"method":"combined"}}}
            def success(args, timeout):
                if "-refresh" in args:
                    (data / "v3_production.json").write_text(json.dumps(plan))
                    Path(args[-1]).write_text('{"trained_before":"2026-12-14"}')
                return True, "ok"
            a = train(data, evidence, runner=success, now=now)
            self.assertEqual(a["status"], "validated")
            self.assertEqual(a["activeV3TrainedBefore"], "2026-12-14")
            self.assertEqual(a["baseTrainedBefore"], "2026-11-17")
            self.assertTrue(a["v2Unchanged"])
            self.assertEqual(train(data, evidence, runner=success, now=now)["status"], "reused")
            def failed(args, timeout):
                return False, "exit_1"
            b = train(data, evidence, runner=failed, now=now)
            self.assertEqual(b["status"], "fallback_no_valid_recipe")
            self.assertIsNone(b["activeV3TrainedBefore"])
            self.assertIsNone(b["candidateSHA256"])
            self.assertEqual(json.loads((evidence / "receipt.json").read_text()), b)
    def test_rejected_candidate_retained_without_promotion(self):
        with tempfile.TemporaryDirectory() as tmp:
            data = Path(tmp) / "data"
            data.mkdir()
            (data / "model.json").write_text('{}')
            (data / "calibration.json").write_text('{}')
            evidence = Path(tmp) / "evidence"
            def rejected(args, timeout):
                if "-refresh" in args:
                    Path(args[-1]).write_text('{"trained_before":"2026-12-14"}')
                return False, "exit_1"
            r = train(data, evidence, runner=rejected)
            self.assertEqual(r["candidateTrainedBefore"], "2026-12-14")
            self.assertIsNone(r["activeV3TrainedBefore"])
            self.assertTrue((evidence / "candidate_model.json").exists())

    def test_interrupted_pair_rolls_back_only_preverified_same_day(self):
        with tempfile.TemporaryDirectory() as tmp:
            data = Path(tmp)/"data"; data.mkdir()
            evidence = Path(tmp)/"evidence"
            (data/"model.json").write_text("{}")
            (data/"calibration.json").write_text("{}")
            plan = data/"v3_production.json"; model = data/"v3_production_model.json"
            original = b'{"date":"2026-12-15","modelID":"prior","asOf":"2026-12-15T12:00:00Z"}'
            weights = b'{"version":6,"trained_before":"2026-12-14"}'
            plan.write_bytes(original); model.write_bytes(weights)
            def runner(args, timeout):
                if "-refresh" in args:
                    model.write_bytes(b'{"version":6,"different":true}')
                    return False,"timeout"
                ok = plan.read_bytes()==original and model.read_bytes()==weights
                return ok,"ok" if ok else "mismatch"
            now = datetime(2026,12,15,17,tzinfo=timezone.utc)
            r = train(data,evidence,runner=runner,now=now)
            self.assertEqual(r["rollback"],"restored_verified")
            self.assertEqual(r["status"],"rollback_verified_same_day_recipe")
            self.assertEqual(model.read_bytes(),weights)
            self.assertEqual(plan.read_bytes(),original)
            self.assertTrue(r["v2Unchanged"])

    def test_no_rollback_of_prior_day(self):
        with tempfile.TemporaryDirectory() as tmp:
            data=Path(tmp)/"data";data.mkdir()
            (data/"model.json").write_text("{}");(data/"calibration.json").write_text("{}")
            (data/"v3_production.json").write_text('{"date":"2026-12-14"}')
            (data/"v3_production_model.json").write_text("{}")
            r=train(data,Path(tmp)/"evidence",runner=lambda args,timeout:(False,"timeout"),
                    now=datetime(2026,12,15,17,tzinfo=timezone.utc))
            self.assertEqual(r["rollback"],"no_verified_same_day_pair")
            self.assertEqual(r["status"],"fallback_no_valid_recipe")
