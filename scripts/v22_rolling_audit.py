#!/usr/bin/env python3
"""Read-only rolling diagnostics for frozen V2 rotation-v5 settlements."""
import argparse
import json
import math
from collections import defaultdict
from datetime import date, datetime, timedelta
from pathlib import Path

def timestamp(s):
    t = datetime.fromisoformat(s.replace("Z", "+00:00"))
    if t.tzinfo is None:
        raise ValueError("missing timezone")
    return t

def audit(rows, through):
    chosen = {}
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
            at = timestamp(r["logged_at"])
            if at >= timestamp(r["tip"]):
                excluded["not_pregame"] += 1
                continue
            p = float(r["prob"])
            if not math.isfinite(p) or not 0 < p < 1:
                raise ValueError("invalid probability")
            key = (day, r["game_id"], r["player_id"], r.get("period", "game"), r["stat"])
            # Earliest forecast, deterministic tie break; intentionally not the public record rule.
            rank = (at, str(r["side"]), float(r["line"]), str(r.get("book", "")), p)
            if key not in chosen or rank < chosen[key][0]:
                chosen[key] = (rank, r)
        except (KeyError, ValueError, TypeError, AttributeError, OverflowError):
            excluded["invalid"] += 1
    groups = defaultdict(list)
    for key, (_, r) in chosen.items():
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
        output.append(dict(window=window, group=group, questions=n, dates=days,
            wins=sum(y), hitRate=sum(y)/n, meanProbability=sum(p)/n,
            overconfidence=(sum(p)-sum(y))/n,
            brier=sum((a-b)**2 for a,b in zip(p,y))/n,
            logLoss=-sum(b*math.log(a)+(1-b)*math.log1p(-a) for a,b in zip(p,y))/n,
            insufficientEvidence=n<50 or days<5))
    return dict(schema=1, policy="rotation-v5", through=through.isoformat(),
        latestIncludedDate=max((k[0].isoformat() for k in chosen), default=None),
        selection="earliest binary-settled pregame forecast per player/game/stat/period; not public record",
        excluded=dict(excluded), groups=output, mode="descriptive_only")

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--input", type=Path, default=Path("data/v2_guardedsettled.jsonl"))
    p.add_argument("--through", type=date.fromisoformat, required=True)
    p.add_argument("--out", type=Path, default=Path("run_evidence/v22/rolling.json"))
    args = p.parse_args()
    with args.input.open(encoding="utf-8") as f:
        result = audit((json.loads(line) for line in f if line.strip()), args.through)
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(result, indent=2)+"\n", encoding="utf-8")

if __name__ == "__main__":
    main()
