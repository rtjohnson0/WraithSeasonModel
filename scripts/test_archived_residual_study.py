import unittest
from datetime import datetime,date,timedelta,timezone
from archived_residual_study import fit,prediction,opponent,unique_minutes
class ResidualTest(unittest.TestCase):
    def test_earlier_only_hierarchy(self):
        cut=datetime(2026,12,10,18,tzinfo=timezone.utc)
        rows=[]
        for d in range(1,6):
            at=datetime(2026,12,d,18,tzinfo=timezone.utc)
            for p in range(40):
                rows.append(dict(key=(at.date().isoformat(),d,p,"points"),date=at.date().isoformat(),day=at.date(),at=at,final=at+timedelta(hours=4),
                                 stat="points",team="BOS",opp="NYK",player=p,m=30.,am=32.,mean=18.,actual=22.,residual=.1,minuteResidual=2.))
        q=dict(rows[0],date=cut.date().isoformat(),day=cut.date(),at=cut)
        old=prediction(q,fit(rows,q["date"],cut))
        self.assertIsNotNone(old)
        self.assertGreater(old["combined"],18)
        late=dict(rows[0],final=cut+timedelta(hours=1),residual=-.7)
        self.assertEqual(old,prediction(q,fit(rows+[late],q["date"],cut)))
        self.assertIsNone(prediction(dict(q,team="LAL"),fit(rows,q["date"],cut)))
        self.assertEqual(opponent(dict(team="BOS",matchup="NYK @ BOS")),"NYK")
        self.assertEqual(opponent(dict(team="BOS",matchup="NYK @ LAL")),"")
        a=rows[0];b=dict(a,key=a["key"][:3]+("assists",),am=20.)
        self.assertEqual(unique_minutes([a,b]),[])
