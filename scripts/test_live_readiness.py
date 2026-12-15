import unittest
from live_readiness import gate
class TestGate(unittest.TestCase):
    def test_empty(self):self.assertFalse(gate({})["publicEnabled"])
    def test_small(self):self.assertFalse(gate({"probabilityScores":[{"Resolved":1,"Dates":1}]})["scores"][0]["readyForReview"])
