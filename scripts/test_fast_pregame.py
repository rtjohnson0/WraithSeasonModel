import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


class FastPregamePathTests(unittest.TestCase):
    def test_no_slow_downloads_or_retraining_in_fast_run(self):
        script = (ROOT / "scripts/fast_pregame.sh").read_text(encoding="utf-8")
        pulls = [line.strip() for line in script.splitlines() if 'cmd/pull stats' in line]
        self.assertEqual(len(pulls), 1)
        self.assertTrue(pulls[0].startswith('timed_stage timeout 120s go run ./cmd/pull stats -seasons "$season" -new ||'))
        self.assertLess(script.index('if [ "$coverage_status" = 3 ]'), script.index('cmd/pull stats'))
        self.assertLess(script.index('cmd/pull stats'), script.index('cmd/pull snapshot'))
        for forbidden in ("cmd/pull advanced",
                          "cmd/pull context -seasons", "refresh_models.py",
                          "calibrate_games.py", "cmd/rotationaudit",
                          "cmd/minutesaudit", "cmd/accuracy",
                          "cmd/pull props", "cmd/pull gameodds"):
            self.assertNotIn(forbidden, script)
        self.assertIn("data/stats_", script)
        self.assertIn("go run ./cmd/pull snapshot", script)

    def test_cached_v2_settlement_runs_before_new_picks_and_off_night_exit(self):
        script=(ROOT / "scripts/fast_pregame.sh").read_text()
        self.assertIn("go run ./cmd/v2 settle",script)
        self.assertIn("go run ./cmd/games -settle",script)
        self.assertIn("go run ./cmd/gamepace -fast",script)
        self.assertLess(script.index("go run ./cmd/v2 settle"),script.index('--empty-slate'))
        self.assertLess(script.index("go run ./cmd/v2 settle"),script.index("1260s"))

    def test_fast_predict_skips_only_non_selection_scenarios(self):
        script = (ROOT / "scripts/fast_pregame.sh").read_text(encoding="utf-8")
        self.assertIn('-fastdetails', script)
        self.assertIn('1260s "$predict_bin" -rotationpolicy', script)
        self.assertLess(script.index('go build -o "$predict_bin" ./cmd/predict'), script.index('go run ./cmd/pull snapshot'))
        self.assertIn('WRAITH_FAST_SKIP_V22=1', script)
        self.assertIn('cmd/pull snapshot', script)
        # Only diagnostic scenario fields are optional; current injury check
        # remains mandatory and is never masked by an echo fallback.
        self.assertNotIn('verify_pregame_injuries.py ||', script)
        self.assertIn('--empty-slate', script)

    def test_complete_injuries_must_be_checked_before_picks(self):
        script = (ROOT / "scripts/fast_pregame.sh").read_text(encoding="utf-8")
        self.assertLess(script.index("go run ./cmd/pull snapshot"),
                        script.index("python3 scripts/verify_pregame_injuries.py"))
        self.assertLess(script.index("verify_pregame_injuries.py"),
                        script.index("1260s"))
        self.assertLess(script.index("verify_pregame_injuries.py"),
                        script.index("go run ./cmd/games\n"))
        self.assertIn("set -euo pipefail", script)

    def test_verified_roster_cache_and_quick_settlement(self):
        script = (ROOT / "scripts/fast_pregame.sh").read_text()
        self.assertIn("go run ./cmd/v3 -settle -quick", script)
        self.assertLess(script.index("active_roster_cache.py reuse"),
                        script.index("go run ./cmd/pull players"))
        self.assertLess(script.index("go run ./cmd/pull players"),
                        script.index("active_roster_cache.py record"))
        self.assertLess(script.index("active_roster_cache.py record"),
                        script.index("go run ./cmd/pull snapshot"))
        self.assertNotIn("go run ./cmd/pull players ||", script)
        workflow = (ROOT / ".github/workflows/daily.yml").read_text()
        self.assertEqual(workflow.count("path: data/roster_cache.json"), 2)
        # Do not invalidate the version of the much larger season input cache.
        self.assertEqual(workflow.count("data/players_active.jsonl"), 2)
        self.assertIn('active-roster-v1-', workflow)
        self.assertIn("mode != 'fast' && steps.mode.outputs.mode != 'pretip'", workflow)

    def test_manual_fast_and_scheduled_pretip_share_fast_route(self):
        workflow = (ROOT / ".github/workflows/daily.yml").read_text(encoding="utf-8")
        self.assertIn("default: fast", workflow)
        self.assertIn("steps.mode.outputs.mode == 'fast'", workflow)
        self.assertIn("steps.mode.outputs.mode == 'pretip'", workflow)
        self.assertGreaterEqual(workflow.count("run: bash scripts/fast_pregame.sh"), 2)
        self.assertIn("steps.mode.outputs.mode == 'daily'", workflow)


if __name__ == "__main__":
    unittest.main()

class V3ForwardWorkflowTests(unittest.TestCase):
    def test_v3_grades_off_nights_and_captures_after_current_game_model(self):
        from pathlib import Path
        script=(Path(__file__).resolve().parent/'fast_pregame.sh').read_text()
        self.assertLess(script.index('go run ./cmd/v3 -settle'),script.index('if python3 scripts/verify_pregame_injuries.py --empty-slate'))
        self.assertGreater(script.index('go run ./cmd/v3 -defer-report ||'),script.index('go run ./cmd/gamepace -fast'))
        root=Path(__file__).resolve().parents[1]
        capture=(root/'cmd/v3/main.go').read_text()
        self.assertLess(capture.index('v3.CaptureGames('),capture.index('v3.WriteDiagnostics('))
        self.assertLess(capture.index('v3.WriteDiagnostics('),capture.index('if *deferReport {'))
        self.assertLess(capture.index('if *deferReport {'),capture.index('v3.ReportFor('))
        self.assertIn('v3.ReportFor(', (root/'cmd/export/v3.go').read_text())
        for name in ('daily.sh','pretip.sh','daily.ps1','pretip.ps1'):
            text=(Path(__file__).resolve().parent/name).read_text()
            self.assertIn('go run ./cmd/v3',text,name)
            self.assertGreater(text.rindex('go run ./cmd/v3'),text.index('go run ./cmd/gamepace'),name)
