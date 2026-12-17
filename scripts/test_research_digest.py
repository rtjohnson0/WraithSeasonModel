import unittest,io,zipfile
from research_digest import candidate,artifact_bytes
class DigestTest(unittest.TestCase):
    def test_pr_results_not_current(self):
        r=dict(id=1,event="schedule",head_branch="main",created_at="2026-12-15T17:00:00Z")
        later=dict(r,id=2,event="pull_request",created_at="2026-12-15T18:00:00Z")
        self.assertEqual(candidate([later,r],"main"),r)
        self.assertIsNone(candidate([later],"main"))
    def test_report_archive(self):
        b=io.BytesIO()
        with zipfile.ZipFile(b,"w") as z:z.writestr("report.json",'{"scores":[]}')
        self.assertEqual(artifact_bytes(b.getvalue(),"report.json")[1],{"scores":[]})
        with self.assertRaises(ValueError):artifact_bytes(b.getvalue(),"wrong.json")

    def test_new_shadow_sources(self):
        from research_digest import SOURCES
        for key in ('minuteTail','correlationSelection','reboundOpportunity','threeZero','dailyLoss'):
            workflow, artifact, basename = SOURCES[key]
            self.assertEqual(workflow, artifact + '.yml')
            self.assertEqual(basename, 'report.json')
