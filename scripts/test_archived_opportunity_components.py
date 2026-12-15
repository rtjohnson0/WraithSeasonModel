import unittest
from datetime import date,datetime,timezone,timedelta
from archived_opportunity_components import estimate,components,tracking_at
class OpportunityComponentsTest(unittest.TestCase):
 def test_earlier_only_and_split_points(self):
  cut=datetime(2026,12,10,18,tzinfo=timezone.utc)
  f=dict(question=dict(date="2026-12-10",team="BOS",game_id=99,logged_at=cut.isoformat()),fitCutoff=cut.isoformat(),projectedMinutes=30,baselineMean=18)
  boxes=[]
  for i in range(1,6):
   d=date(2026,12,i);t=datetime(2026,12,i,18,tzinfo=timezone.utc)
   boxes.append(dict(game=i,player=1,team=2,abbr="BOS",date=d,at=t+timedelta(hours=4),minutes=30,raw=dict(game=dict(datetime=t.isoformat()),pts=20,fgm=7,fga=14,fg3m=3,fg3a=6,ftm=3,fta=4,ast=5,reb=7)))
  result=estimate(f,boxes,{},"points")
  self.assertIsNotNone(result)
  self.assertGreater(result["candidate"],18)
  late=dict(boxes[0],game=88,at=cut+timedelta(hours=1))
  self.assertEqual(estimate(f,boxes+[late],{},"points"),result)
  self.assertIsNone(estimate(f,boxes[:4],{},"points"))
  self.assertIsNone(components(boxes[0],{},cut,"assists"))
  tracking={(1,1,2):[(boxes[0]["at"],dict(ast=5,potential_ast=9))]}
  self.assertEqual(components(boxes[0],tracking,cut,"assists"),([9],[5]))
  tracking={(1,1,2):[(boxes[0]["at"],dict(reb=7,oreb=2,dreb=5,oreb_chances=4,dreb_chances=8,reb_chances=12))]}
  self.assertEqual(components(boxes[0],tracking,cut,"rebounds"),([4,8],[2,5]))
  self.assertEqual(components(boxes[0],{},cut,"threes"),([6],[3]))
