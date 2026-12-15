import unittest
from datetime import datetime,timezone,timedelta
from replay_calibration_lab import fit,evaluate

class CalibrationTest(unittest.TestCase):
    def test_earlier_only_and_matched_arms(self):
        rows=[]
        for d in range(1,8):
            at=datetime(2026,12,d,18,tzinfo=timezone.utc)
            for i in range(40):
                y=i%2
                rows.append(dict(key=(str(d),i),date=at.date().isoformat(),stat="points",
                                 at=at,final=at+timedelta(hours=4),original=.5,repaired=.5,
                                 market=.75 if y else .25,y=y))
        at=datetime(2026,12,6,18,tzinfo=timezone.utc)
        m=fit(rows,"points","2026-12-06",at)
        self.assertEqual(m["n"],200)
        self.assertGreater(m["weight"],0)
        bad=dict(rows[0],final=at+timedelta(hours=1),y=0)
        self.assertEqual(m,fit(rows+[bad],"points","2026-12-06",at))
        r=evaluate(rows)
        self.assertEqual(r["compared"],80)
        a=r["scores"]["all"]["arms"]
        self.assertLess(a["learned"]["logLoss"],a["repaired"]["logLoss"])
        self.assertIsNone(fit(rows,"assists","2026-12-06",at))

if __name__=="__main__":
    unittest.main()
