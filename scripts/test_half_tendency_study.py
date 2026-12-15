import unittest
from datetime import datetime,date,timedelta,timezone
from half_tendency_study import predict,study
class HalfTendencyTest(unittest.TestCase):
    def test_prior_cutoff_and_identity(self):
        cut=datetime(2026,12,10,tzinfo=timezone.utc)
        q=dict(game=9,date=cut.date(),at=cut+timedelta(hours=23),cut=cut,player=1,team=2,m=14.,n=10.,a=[10,3,2,1],b=[5,1,1,0])
        prior=[]
        for i in range(1,6):
            d=cut-timedelta(days=i)
            prior.append(dict(q,game=i,date=d.date(),at=d+timedelta(hours=1),cut=d,n=16.))
        p=predict(q,prior)
        self.assertIsNotNone(p)
        self.assertGreater(p["minutes"],14)
        self.assertEqual(p,predict(q,prior+[dict(prior[0],at=cut+timedelta(seconds=1),n=1),dict(prior[0],team=3,n=1)]))
        self.assertIsNone(predict(q,prior[:4]))
        self.assertEqual(study([])["scores"],{})
