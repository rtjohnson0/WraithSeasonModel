#!/usr/bin/env python3
"""Private matched V5/minutes-challenger scores and points-under loss diagnostics.

Inputs are emitted only after Go's checkpoint, replay, quote and final checks.
Historical scores are exploratory. Prospective scores additionally require a
matching immutable pre-tip v22_shadow capture. Nothing writes production data.
"""
import argparse
import json
import math
from collections import defaultdict
from datetime import datetime, timezone
from pathlib import Path

POLICY = 'v22-half-minutes-v1'


def timestamp(value):
    at = datetime.fromisoformat(value.replace('Z', '+00:00'))
    if at.tzinfo is None:
        raise ValueError('timezone required')
    return at


def logloss(p, y):
    return -y * math.log(p) - (1-y) * math.log1p(-p)


def metrics(rows):
    if not rows:
        return dict(questions=0, dates=0, status='awaiting_verified_results')
    live, candidate, gains = [], [], []
    live_brier, candidate_brier = [], []
    minutes_live, minutes_candidate = {}, {}
    daily = defaultdict(list)
    for r in rows:
        y = int(r['actual'] > r['line'])
        a, b = logloss(r['liveOver'], y), logloss(r['candidateOver'], y)
        live_brier.append((r["liveOver"]-y)**2)
        candidate_brier.append((r["candidateOver"]-y)**2)
        live.append(a)
        candidate.append(b)
        gains.append(a-b)
        daily[r['date']].append(a-b)
        key = r['playerGame']
        # Same canonical first question per player-game for both variants.
        if key not in minutes_live:
            minutes_live[key] = abs(r['actualMinutes']-r['liveMinutes'])
            minutes_candidate[key] = abs(r['actualMinutes']-r['candidateMinutes'])
    n, days = len(rows), len(daily)
    mean = sum(gains)/n
    se = None
    if days > 1:
        variance = sum((sum(v)-mean*len(v))**2 for v in daily.values())
        se = math.sqrt(days/(days-1)*variance)/n
    return dict(questions=n, dates=days, status='exploratory' if n >= 50 and days >= 5 else 'small_sample',
                liveLogLoss=sum(live)/n, candidateLogLoss=sum(candidate)/n,
                gainVsLive=mean, dateClusteredSE=se, liveBrier=sum(live_brier)/n, candidateBrier=sum(candidate_brier)/n,
                sideFlips=sum((r["liveOver"]>=.5)!=(r["candidateOver"]>=.5) for r in rows),
                playerGames=len(minutes_live), liveMinutesMAE=sum(minutes_live.values())/len(minutes_live),
                candidateMinutesMAE=sum(minutes_candidate.values())/len(minutes_candidate))


def breakdown(rows):
    groups = defaultdict(list)
    for r in rows:
        if r['stat'] != 'points' or r['side'] != 'UNDER':
            continue
        outcome = 'wins' if r['actual'] < r['line'] else 'losses'
        groups['all_points_unders:'+outcome].append(r)
        if r['status'] == 'posted':
            groups['exact_quote_posted:'+outcome].append(r)
    output = []
    for name, rs in sorted(groups.items()):
        n = len(rs)
        rate = lambda r: r['projection']/r['liveMinutes']
        output.append(dict(group=name, questions=n, dates=len({r['date'] for r in rs}),
                           minutesBias=sum(r['actualMinutes']-r['liveMinutes'] for r in rs)/n,
                           minutesComponent=sum((r['actualMinutes']-r['liveMinutes'])*rate(r) for r in rs)/n,
                           rateComponent=sum(r['actual']-r['actualMinutes']*rate(r) for r in rs)/n,
                           extraThreeMinutes=sum(r['actualMinutes']>r['liveMinutes']+3 for r in rs),
                           relevantAbsences=sum(r['relevantOut']>0 for r in rs),
                           unsupportedAbsences=sum(r['relevantOut']>0 and not r['supported'] for r in rs)))
    return output


def points_under_slices(rows):
    groups = defaultdict(list)
    for r in rows:
        if r['stat'] != 'points' or r['side'] != 'UNDER':
            continue
        minutes = r['liveMinutes']
        shift = minutes-r['baseMinutes']
        labels = ['all', 'minutes:<26' if minutes < 26 else 'minutes:26-32' if minutes < 32 else 'minutes:32+',
                  'shift:cut>1' if shift < -1 else 'shift:added>1' if shift > 1 else 'shift:within1',
                  'absence:supported' if r['relevantOut'] and r['supported'] else 'absence:unsupported' if r['relevantOut'] else 'absence:none']
        spread = r.get('spread')
        if type(spread) in (int, float) and math.isfinite(spread):
            labels.append('spread:close<=3.5' if spread <= 3.5 else 'spread:mid<10' if spread < 10 else 'spread:10+')
        else:
            labels.append('spread:unknown')
        for label in labels:
            groups[label].append(r)
    result = []
    for label, rs in sorted(groups.items()):
        n = len(rs)
        result.append(dict(group=label, questions=n, dates=len({r['date'] for r in rs}),
                           wins=sum(r['actual'] < r['line'] for r in rs),
                           meanProbability=sum(1-r['liveOver'] for r in rs)/n,
                           minutesBias=sum(r['actualMinutes']-r['liveMinutes'] for r in rs)/n,
                           rateComponent=sum(r['actual']-r['actualMinutes']*r['projection']/r['liveMinutes'] for r in rs)/n))
    return result


def evaluate(rows, frozen):
    valid, invalid, conflicts = {}, 0, set()
    for r in rows:
        try:
            numbers = [r[k] for k in ('liveOver', 'candidateOver', 'line', 'actual', 'actualMinutes',
                                     'liveMinutes', 'candidateMinutes', 'baseMinutes', 'projection')]
            if not all(type(x) in (int, float) and math.isfinite(x) for x in numbers):
                raise ValueError('nonfinite')
            if not (0 < r['liveOver'] < 1 and 0 < r['candidateOver'] < 1 and r['liveMinutes'] > 0 and r['actualMinutes'] > 0):
                raise ValueError('invalid probability/minutes')
            if r['actual'] == r['line'] or r['actual'] < 0 or timestamp(r['loggedAt']) >= timestamp(r['tip']):
                raise ValueError('push or nonpregame')
            if len(r['sourceID']) != 64 or not r['playerGame']:
                raise ValueError('missing identity')
            if r['sourceID'] in conflicts:
                raise ValueError('conflicting question')
            if r['sourceID'] in valid and valid[r['sourceID']] != r:
                valid.pop(r['sourceID'])
                conflicts.add(r['sourceID'])
                raise ValueError('conflicting question')
            valid[r['sourceID']] = r
        except (KeyError, ValueError, TypeError, AttributeError):
            invalid += 1
    prospective, rejected = {}, 0
    for f in frozen:
        try:
            if f['sourceID'] not in valid:
                continue  # pending or another earliest quote; not a graded comparison
            r = valid[f['sourceID']]
            at = timestamp(f['capturedAt'])
            if f['policy'] != POLICY or not timestamp(r['loggedAt']) <= at < timestamp(r['tip']):
                raise ValueError('not frozen pre-tip')
            if f['date'] != r['date'] or f['tip'] != r['tip']:
                raise ValueError('source identity mismatch')
            for key in ('liveOver', 'candidateOver', 'liveMinutes', 'candidateMinutes', 'baseMinutes'):
                if type(f[key]) not in (int, float) or not math.isfinite(f[key]) or abs(f[key]-r[key]) > 1e-9:
                    raise ValueError('frozen math mismatch')
            prospective[f['sourceID']] = r
        except (KeyError, ValueError, TypeError, AttributeError):
            rejected += 1
    cohort = list(valid.values())
    result = dict(policy=POLICY, researchOnly=True, generatedAt=datetime.now(timezone.utc).isoformat(),
                  through=max((r["date"] for r in cohort), default=None), historical=metrics(cohort),
                  prospective=metrics(list(prospective.values())), byStat={}, bySide={}, lossDiagnostics=breakdown(cohort), pointsUnderSlices=points_under_slices(cohort),
                  invalidQuestions=invalid, rejectedForwardCaptures=rejected,
                  note='Historical comparisons are exploratory, not independent validation. Exact-quote posted is a subset of earliest replay decisions, not the public record. Signed components are accounting decompositions, not causal absence effects. Leans and production selections are unchanged.')
    for stat in ('points', 'rebounds', 'assists', 'threes'):
        result['byStat'][stat] = metrics([r for r in cohort if r['stat'] == stat])
    for side in ('OVER', 'UNDER'):
        result['bySide']['points:'+side] = metrics([r for r in cohort if r['stat'] == 'points' and r['side'] == side])
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--input', type=Path, default=Path('run_evidence/guarded-v5/v22_questions.jsonl'))
    parser.add_argument('--forward', type=Path, default=Path('data/v22_shadow'))
    parser.add_argument('--out', type=Path, default=Path('run_evidence/v22-minutes-points/report.json'))
    args = parser.parse_args()
    with args.input.open(encoding='utf-8') as stream:
        rows = [json.loads(line) for line in stream if line.strip()]
    frozen = []
    for path in sorted(args.forward.glob('forecasts_*.json')):
        frozen.extend(json.loads(path.read_text(encoding='utf-8')))
    result = evaluate(rows, frozen)
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(result, indent=2, allow_nan=False)+'\n', encoding='utf-8')
    print(f"V2.2 minutes study through {result['through']}: {result['historical']['questions']} historical / {result['prospective']['questions']} verified forward questions; {args.out}")


if __name__ == '__main__':
    main()
