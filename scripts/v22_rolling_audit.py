#!/usr/bin/env python3
"""Read-only rolling diagnostics for frozen V2 rotation-v5 settlements."""
import argparse
import json
import math
from collections import defaultdict
from datetime import date, datetime, timedelta, timezone
from zoneinfo import ZoneInfo
from pathlib import Path

def timestamp(s):
    t = datetime.fromisoformat(s.replace("Z", "+00:00"))
    if t.tzinfo is None:
        raise ValueError("missing timezone")
    return t

def audit(rows, through):
    chosen = {}
    duplicates = 0
    excluded = defaultdict(int)
    for r in rows:
        try:
            day = date.fromisoformat(r["date"])
            if day > through or day < through - timedelta(days=29):
                continue
            if r["result"] not in ("WIN", "LOSS"):
                excluded["not_binary_settled"] += 1
                continue
            if r.get("audit_version") != 2 or r.get("source_game_id") != r["game_id"] or r.get("source_player_id") != r["player_id"]:
                excluded["identity_or_audit"] += 1
                continue
            if r.get("period") != "game" or r["stat"] not in ("points","rebounds","assists","threes") or r["side"] not in ("OVER","UNDER") or r.get("rotation",{}).get("policy")!="rotation-v5":
                excluded["wrong_period_stat_or_policy"] += 1
                continue
            if r.get("settlement_version",0)<1 or not r.get("source_hash") or r.get("source_date")!=r["date"] or not r.get("source_team_id") or r.get("source_player","").strip().casefold()!=r.get("player","").strip().casefold() or not r.get("player"):
                excluded["settlement_provenance"] += 1
                continue
            actual,line=float(r["actual"]),float(r["line"])
            if not all(map(math.isfinite,(actual,line))) or actual<0:
                raise ValueError("invalid actual/line")
            win=actual>line if r["side"]=="OVER" else actual<line
            if actual==line or win!=(r["result"]=="WIN"):
                excluded["grade_mismatch"] += 1
                continue
            at = timestamp(r["logged_at"])
            tip=timestamp(r["tip"])
            quoted=timestamp(r["quote_at"])
            updated=timestamp(r["source_updated_at"])
            fetched=timestamp(r["source_fetched_at"])
            if at >= tip:
                excluded["not_pregame"] += 1
                continue
            if fetched<=tip or quoted>at or updated>at or quoted>=tip or at-quoted>timedelta(minutes=30) or at-updated>timedelta(hours=6):
                excluded["quote_or_final_timing"] += 1
                continue
            p = float(r["prob"])
            if not math.isfinite(p) or not 0 < p < 1:
                raise ValueError("invalid probability")
            key = (day, r["game_id"], r["player_id"], r["period"], r["stat"])
            # Earliest forecast, deterministic tie break; intentionally not the public record rule.
            rank = (at, str(r["side"]), float(r["line"]), str(r.get("book", "")), p)
            if key in chosen:
                duplicates += 1
            revision=(fetched,str(r["source_hash"]),actual,r["result"])
            if key not in chosen or rank < chosen[key][0] or (rank==chosen[key][0] and revision>chosen[key][2]):
                chosen[key] = (rank, r, revision)
        except (KeyError, ValueError, TypeError, AttributeError, OverflowError):
            excluded["invalid"] += 1
    groups = defaultdict(list)
    for key, (_, r, _) in chosen.items():
        for window in (7, 14, 30):
            if key[0] < through - timedelta(days=window-1):
                continue
            for group in ("all", r["stat"], r["stat"] + ":" + r["side"].upper()):
                groups[(window, group)].append(r)
    output = []
    for (window, group), rs in sorted(groups.items()):
        n = len(rs)
        y = [int(r["result"] == "WIN") for r in rs]
        p = [float(r["prob"]) for r in rs]
        days = len({r["date"] for r in rs})
        gap=(sum(p)-sum(y))/n
        by_day=defaultdict(list)
        for r,prob,actual in zip(rs,p,y):by_day[r["date"]].append(prob-actual)
        se=None
        if days>1:
            variance=sum((sum(v)-gap*len(v))**2 for v in by_day.values())
            se=max(math.sqrt(days/(days-1)*variance)/n,math.sqrt(.25/n))
        bins=[]
        for lo,hi in ((0,.5),(.5,.55),(.55,.6),(.6,.65),(.65,.7),(.7,1)):
            members=[i for i,prob in enumerate(p) if lo<=prob<hi]
            if members:
                bins.append(dict(lower=lo,upper=hi,questions=len(members),
                    meanProbability=sum(p[i] for i in members)/len(members),
                    hitRate=sum(y[i] for i in members)/len(members)))
        output.append(dict(window=window, group=group, questions=n, dates=days,
            wins=sum(y), hitRate=sum(y)/n, meanProbability=sum(p)/n,
            overconfidence=gap, dateClusteredSE=se, overconfidenceZ=gap/se if se else None,
            calibrationBins=bins, brier=sum((a-b)**2 for a,b in zip(p,y))/n,
            logLoss=-sum(b*math.log(a)+(1-b)*math.log1p(-a) for a,b in zip(p,y))/n,
            insufficientEvidence=n<50 or days<5))
    return dict(schema=1, policy="rotation-v5", generatedAt=datetime.now(timezone.utc).isoformat(), through=through.isoformat(), duplicatesCollapsed=duplicates,
        latestIncludedDate=max((k[0].isoformat() for k in chosen), default=None),
        selection="earliest binary-settled pregame forecast per player/game/stat/period; not public record",
        excluded=dict(excluded), groups=output, mode="descriptive_only", lagDays=(through-max(k[0] for k in chosen)).days if chosen else None, note="Posted forecast cohort only. Calibration error is not sportsbook edge. Correlated questions use date-clustered error with a conservative floor; fewer than five dates is insufficient.")

def evaluation_coverage(data, through):
    """Inventory only: file counts do not certify replay validity."""
    result={"replayDecisionFiles":len(list((data/"v2_rotation/guarded/replay").glob("decisions_*.jsonl"))),
            "replayModelFiles":len(list((data/"v2_rotation/guarded/replay").glob("model_*.json"))),
            "warnings":[]}
    if not result["replayDecisionFiles"] or not result["replayModelFiles"]:
        result["warnings"].append("V5 replay inputs are incomplete in this checkout; paired ablations cannot be reproduced here.")
    try:
        lab=json.loads((data/"v21_lab.json").read_text(encoding="utf-8"))
        last=date.fromisoformat(lab["through"])
        result["v21Lab"]={"through":last.isoformat(), "lagDays":(through-last).days,
            "policy":lab.get("model"), "dates":lab.get("dates"), "status":lab.get("status")}
        if last<through or lab.get("model")!="rotation-v5":
            result["warnings"].append("V2.1 Lab is older or uses a different policy; it does not evaluate the current V5 board.")
    except (OSError,ValueError,KeyError,TypeError):
        result["warnings"].append("V2.1 Lab coverage is unavailable.")
    return result

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--input", type=Path, default=Path("data/v2_guardedsettled.jsonl"))
    p.add_argument("--through", type=date.fromisoformat, default=None)
    p.add_argument("--out", type=Path, default=Path("run_evidence/v22/rolling.json"))
    args = p.parse_args()
    args.through=args.through or (datetime.now(ZoneInfo("America/New_York")).date()-timedelta(days=1))
    with args.input.open(encoding="utf-8") as f:
        result = audit((json.loads(line) for line in f if line.strip()), args.through)
    result["evaluationCoverage"]=evaluation_coverage(args.input.parent,args.through)
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(result, indent=2)+"\n", encoding="utf-8")
    print(f"V2 rolling audit through {args.through}: latest {result['latestIncludedDate']}, lag {result['lagDays']} days; {args.out}")
    for g in result["groups"]:
        if g["window"]==7:
            print(f"  {g['group']:16} N={g['questions']:4} days={g['dates']} hit={g['hitRate']:.1%} forecast={g['meanProbability']:.1%} insufficient={g['insufficientEvidence']}")

if __name__ == "__main__":
    main()
