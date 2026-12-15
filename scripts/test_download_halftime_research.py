import unittest
from download_halftime_research import ordered_receipts
class ReceiptOrderingTest(unittest.TestCase):
    def test_earliest_first_and_unique(self):
        a=dict(id=1,created_at="2026-12-15T20:00:00Z")
        b=dict(id=2,created_at="2026-12-15T20:05:00Z")
        c=dict(id=3,created_at="2026-12-15T20:10:00Z")
        rows,truncated=ordered_receipts([c,b,a,a],2)
        self.assertEqual([x["id"] for x in rows],[1,2])
        self.assertTrue(truncated)
        self.assertEqual(ordered_receipts([a,a]),([a],False))
