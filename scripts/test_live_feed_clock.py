import unittest
from datetime import datetime,timezone,timedelta
from publish_live_feed import combine
class LiveClockTests(unittest.TestCase):
 def test_same_clock_and_preserved_halftime(self):
  now=datetime(2026,12,15,23,30,tzinfo=timezone.utc)
  p=dict(model="V3",gameId=1,player="A",stat="points",originalLine=20.5,originalSide="OVER",halftimeBox={"points":11})
  old=dict(schema=1,date="2026-12-15",capturedAt=(now-timedelta(minutes=2)).isoformat(),plays=[p])
  current=dict(schema=1,date="2026-12-15",capturedAt=now.isoformat(),plays=[{k:v for k,v in p.items() if k!="halftimeBox"}])
  self.assertEqual(combine(old,current,now)["plays"][0]["halftimeBox"],{"points":11})
