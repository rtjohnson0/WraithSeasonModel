import json
import unittest
from v22_minutes_points import evaluate, POLICY


def question(**changes):
    r=dict(sourceID='a'*64, date='2026-12-10', playerGame='one', stat='points', side='UNDER', status='posted',
           loggedAt='2026-12-10T18:00:00Z', tip='2026-12-10T23:00:00Z', liveOver=.4, candidateOver=.45,
           line=18.5, actual=25, actualMinutes=35, liveMinutes=30, baseMinutes=34, candidateMinutes=32,
           projection=18, relevantOut=1, supported=False)
    r.update(changes)
    return r


def frozen(r, **changes):
    f={k:r[k] for k in ('sourceID','date','tip','liveOver','candidateOver','liveMinutes','candidateMinutes','baseMinutes')}
    f.update(policy=POLICY, capturedAt='2026-12-10T18:01:00Z')
    f.update(changes)
    return f


class MinutesPointsTests(unittest.TestCase):
    def test_loss_components_add_to_miss_and_do_not_invent_forward_evidence(self):
        r=question()
        result=evaluate([r],[])
        g=result['lossDiagnostics'][0]
        self.assertAlmostEqual(g['minutesComponent']+g['rateComponent'],7)
        self.assertEqual(g['extraThreeMinutes'],1)
        self.assertEqual(result['prospective']['questions'],0)
        self.assertEqual(result['historical']['liveMinutesMAE'],5)
        self.assertEqual(result['historical']['candidateMinutesMAE'],3)

    def test_future_capture_cannot_validate_historical_candidate(self):
        r=question()
        result=evaluate([r],[frozen(r,capturedAt='2026-12-11T01:00:00Z')])
        self.assertEqual(result['prospective']['questions'],0)
        self.assertEqual(result['rejectedForwardCaptures'],1)

    def test_forward_requires_exact_math_and_identity(self):
        r=question()
        for change in [dict(candidateOver=.9),dict(liveMinutes=27),dict(policy='other'),dict(date='2026-12-09'),dict(tip='2026-12-11T23:00:00Z')]:
            with self.subTest(change=change):
                result=evaluate([r],[frozen(r,**change)])
                self.assertEqual(result['prospective']['questions'],0)
        good=frozen(r)
        result=evaluate([r,r],[good,good])
        self.assertEqual(result['prospective']['questions'],1)
        self.assertGreater(result['historical']['gainVsLive'],0)

    def test_pregame_slices_use_inputs_and_keep_posted_separate(self):
        r=question(spread=12)
        result=evaluate([r],[])
        groups={g['group']:g for g in result['pointsUnderSlices']}
        self.assertIn('spread:10+',groups)
        self.assertIn('absence:unsupported',groups)
        self.assertEqual(groups['all']['wins'],0)
        self.assertAlmostEqual(groups['all']['meanProbability'],.6)
        self.assertIn('points:UNDER',result['bySide'])

    def test_bad_question_and_unknown_selection_fail_closed(self):
        r=question(liveOver=float('nan'))
        result=evaluate([r],[])
        self.assertEqual(result['invalidQuestions'],1)
        self.assertEqual(result['historical']['questions'],0)
        result=evaluate([question(status='unknown')],[])
        self.assertTrue(all(not g['group'].startswith('exact_quote_posted') for g in result['lossDiagnostics']))

    def test_conflicting_finals_cannot_enter_forward_scores(self):
        a=question();b=question(actual=26)
        for rows in ([a,b],[b,a]):
            result=evaluate(rows,[frozen(a)])
            self.assertEqual(result['historical']['questions'],0)
            self.assertEqual(result['prospective']['questions'],0)

    def test_minutes_count_player_once_and_se_needs_dates(self):
        a=question();b=question(sourceID='b'*64,stat='assists')
        result=evaluate([a,b],[])
        self.assertEqual(result['historical']['playerGames'],1)
        self.assertIsNone(result['historical']['dateClusteredSE'])
        self.assertEqual(result['historical']['status'],'small_sample')


if __name__=='__main__':
    unittest.main()
