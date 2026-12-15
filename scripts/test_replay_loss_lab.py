import unittest
from datetime import datetime, timezone, timedelta
from replay_loss_lab import fit, solve

class ReplayLossTest(unittest.TestCase):
    def test_fit_cutoff(self):
        at=datetime(2026,12,10,18,tzinfo=timezone.utc)
        rows=[]
        for d in range(1,6):
            for p in range(40):
                t=datetime(2026,12,d,18,tzinfo=timezone.utc)
                rows.append(dict(date=t.date().isoformat(),at=t,final=t+timedelta(hours=4),
                                 rate=.6,actualM=30,actual=20,x=[1.,0.]))
        original=fit(rows,"2026-12-10",at)
        self.assertEqual(original["n"],200)
        bad=dict(rows[0],final=at+timedelta(hours=1),actual=100)
        self.assertEqual(fit(rows+[bad],"2026-12-10",at),original)
        self.assertIsNone(fit(rows[:100],"2026-12-10",at))
        self.assertEqual(solve([[2.,0.],[0.,4.]],[4.,8.]),[2.,2.])

if __name__=="__main__":
    unittest.main()
