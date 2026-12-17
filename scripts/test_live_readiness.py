import unittest
from live_readiness import gate
class TestGate(unittest.TestCase):
    def test_empty(self):self.assertFalse(gate({})["publicEnabled"])
    def test_small(self):self.assertFalse(gate({"probabilityScores":[{"Resolved":1,"Dates":1}]})["scores"][0]["readyForReview"])

    def test_invalid_counts_fail_closed(self):
        good=dict(Resolved=350,Dates=20,Captured=400,MarketLoss=.7,ModelLoss=.68,ModelBrier=.24,MarketBrier=.25)
        self.assertTrue(gate({"probabilityScores":[good]})["scores"][0]["readyForReview"])
        for patch in (dict(Resolved=401),dict(Dates=351),dict(Captured=None),dict(Resolved=True),dict(ModelLoss=-1),dict(ModelBrier=True)):
            with self.subTest(patch=patch):
                self.assertFalse(gate({"probabilityScores":[dict(good,**patch)]})["scores"][0]["readyForReview"])
