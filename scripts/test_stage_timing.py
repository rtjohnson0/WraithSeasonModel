import os,subprocess,tempfile,unittest
from pathlib import Path
class TimingTest(unittest.TestCase):
    def test_preserves_status_and_redacts_arguments(self):
        script=Path(__file__).with_name("stage_timing.sh").resolve()
        with tempfile.TemporaryDirectory() as d:
            out=Path(d)/"report.tsv"
            env=dict(os.environ,STAGE_TIMING_FILE=str(out))
            subprocess.run(["bash","-ec",'source "$1"; stage_timing_init; timed_stage true secret; timed_stage false secret || test "$?" = 1',"_",str(script)],env=env,check=True)
            rows=out.read_text().splitlines()
            self.assertEqual(len(rows),3)
            self.assertTrue(rows[1].endswith("\t0"))
            self.assertTrue(rows[2].endswith("\t1"))
            self.assertNotIn("secret",out.read_text())

    def test_bounded_go_stage_label(self):
        script=Path(__file__).with_name('stage_timing.sh').resolve()
        with tempfile.TemporaryDirectory() as d:
            out=Path(d)/'report.tsv'
            env=dict(os.environ,STAGE_TIMING_FILE=str(out))
            subprocess.run(['bash','-ec','source "$1"; stage_timing_init; timeout() { return 124; }; timed_stage timeout 900s go run ./cmd/predict secret || test "$?" = 124','_',str(script)],env=env,check=True)
            self.assertIn('./cmd/predict\t',out.read_text())
            self.assertNotIn('secret',out.read_text())

    def test_stage_timing_distinguishes_roster_snapshot_and_quick_v3(self):
        script=Path(__file__).with_name('stage_timing.sh').resolve()
        with tempfile.TemporaryDirectory() as d:
            out=Path(d)/'report.tsv'
            env=dict(os.environ,STAGE_TIMING_FILE=str(out))
            subprocess.run(['bash','-ec','source "$1"; stage_timing_init; timeout() { return 0; }; go() { return 0; }; timed_stage timeout 240s go run ./cmd/pull players; timed_stage timeout 360s go run ./cmd/pull snapshot; timed_stage go run ./cmd/v3 -settle -quick', '_',str(script)],env=env,check=True)
            self.assertEqual([line.split('\t')[0] for line in out.read_text().splitlines()[1:]], ['./cmd/pull/players','./cmd/pull/snapshot','./cmd/v3/settle-quick'])
