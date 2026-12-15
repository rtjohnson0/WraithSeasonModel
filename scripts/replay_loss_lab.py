"""Read-only diagnostics and exploratory points mean replay on fixed archive.

Actual minutes are diagnostic/training exposure, NEVER a candidate input.
No production writes, probability repricing or recommendation selection.
"""
import argparse
from collections import defaultdict
from datetime import datetime, date
import hashlib
import json
import math
from pathlib import Path
import re
import statistics

POLICY = "archived-points-rate-residual-v1"

def stamp(s):
    if not isinstance(s, str):
        raise ValueError("missing timestamp")
    t = datetime.fromisoformat(s.replace("Z", "+00:00"))
    if t.tzinfo is None:
        raise ValueError("timezone required")
    return t

def number(x):
    return isinstance(x, (int, float)) and not isinstance(x, bool) and math.isfinite(x)

def clamp(x, lo, hi):
    return max(lo, min(hi, x))

def loss(p, y):
    p = clamp(p, .001, .999)
    return -y * math.log(p) - (1-y) * math.log1p(-p)

def verified(row):
    f, g = row["forecast"], row["grade"]
    q = f["question"]
    fields = ("date", "game_id", "player_id", "stat", "line", "book", "odds", "side", "logged_at")
    if any(q.get(k) != g.get(k) for k in fields):
        return False
    if (g.get("source_game_id") != q["game_id"] or g.get("source_player_id") != q["player_id"]
            or g.get("source_date") != q["date"] or not g.get("settlement_source")
            or not g.get("settlement_version") or not g.get("source_hash")):
        return False
    a, line = g.get("actual"), q.get("line")
    if not number(a) or not number(line) or a < 0 or line < 0:
        return False
    if q.get("side") not in ("OVER", "UNDER"):
        return False
    expected = "PUSH" if a == line else "WIN" if ((a > line) == (q["side"] == "OVER")) else "LOSS"
    if g.get("result") != expected:
        return False
    try:
        at, tip, final = map(stamp, (q["logged_at"], q["tip"], g["source_fetched_at"]))
        quote, updated = map(stamp, (q["quote_at"], q["source_updated_at"]))
        if not (quote <= at < tip <= final and updated <= at):
            return False
        if (at-quote).total_seconds() > 1800 or (at-updated).total_seconds() > 21600:
            return False
        date.fromisoformat(q["date"])
    except (KeyError, ValueError, TypeError):
        return False
    return all(number(f.get(k)) and 0 < f[k] < 1 for k in ("baselineOver", "candidateOver", "marketOver"))

def key(row):
    q = row["forecast"]["question"]
    return (q["date"], q["game_id"], q["player_id"], q["stat"])

def clean(report):
    if report.get("rules") != "dec15-fixed-components-v1" or not re.fullmatch(r"[a-f0-9]{64}", report.get("frozenSHA", "")):
        raise ValueError("unexpected replay manifest")
    rows, seen, review, pushes = [], set(), 0, 0
    for row in sorted(report["rows"], key=lambda r: (stamp(r["forecast"]["question"]["logged_at"]), key(r))):
        k = key(row)
        if k in seen:
            raise ValueError("duplicate frozen question")
        seen.add(k)
        if not verified(row):
            review += 1
            continue
        if row["grade"]["result"] == "PUSH":
            pushes += 1
            continue
        rows.append(row)
    return rows, review, pushes

def workload(m):
    return "under20" if m < 20 else "20-26" if m < 26 else "26-32" if m < 32 else "32+"

def diagnostic(rows):
    groups = defaultdict(list)
    players = {}
    for row in rows:
        f, g = row["forecast"], row["grade"]
        q = f["question"]
        m, actual_m, mean = f["projectedMinutes"], row.get("actualMinutes"), f["candidateMean"]
        y = float(g["actual"] > q["line"])
        p = f["candidateOver"]
        names = ["all", q["stat"], "day/"+q["date"], q["stat"]+"/"+("OVER" if p >= .5 else "UNDER")]
        exposure = number(m) and 0 < m <= 48 and number(actual_m) and 0 < actual_m <= 70 and number(mean) and mean >= 0
        item = {"hit": int((p >= .5) == bool(y)), "marketHit": int((f["marketOver"] >= .5) == bool(y)),
                "loss": loss(p, y), "marketLoss": loss(f["marketOver"], y)}
        if exposure:
            err = actual_m-m
            oracle = mean*actual_m/m
            item.update(minutesError=abs(err), meanError=abs(g["actual"]-mean), oracleMeanError=abs(g["actual"]-oracle),
                        minutesContribution=oracle-mean, rateContribution=g["actual"]-oracle)
            names.extend([q["stat"]+"/workload/"+workload(m), q["stat"]+"/minutes/"+("low5+" if err < -5 else "high5+" if err > 5 else "within5")])
            pk = key(row)[:3]
            if pk not in players:
                players[pk] = (m, actual_m)
        for name in names:
            groups[name].append(item)
    out = {}
    for name, items in sorted(groups.items()):
        s = {"n": len(items), "hits": sum(x["hit"] for x in items), "marketHits": sum(x["marketHit"] for x in items),
             "loss": statistics.mean(x["loss"] for x in items), "marketLoss": statistics.mean(x["marketLoss"] for x in items)}
        a = [x for x in items if "minutesError" in x]
        s["minutesCovered"] = len(a)
        if a:
            for k in ("minutesError", "meanError", "oracleMeanError"):
                s[k] = statistics.mean(x[k] for x in a)
            s["absoluteMinutesContribution"] = statistics.mean(abs(x["minutesContribution"]) for x in a)
            s["absoluteRateContribution"] = statistics.mean(abs(x["rateContribution"]) for x in a)
        out[name] = s
    return {"groups": out, "uniquePlayerGames": len(players),
            "minutesMAE": statistics.mean(abs(a-b) for a,b in players.values()) if players else None}

def points_sample(row):
    f, g = row["forecast"], row["grade"]
    q = f["question"]
    if q["stat"] != "points":
        return None
    m, actual_m, mean = f["projectedMinutes"], row.get("actualMinutes"), f["baselineMean"]
    if not (number(m) and 0 < m <= 48 and number(actual_m) and 0 < actual_m <= 70 and number(mean) and mean > 0):
        return None
    rate = mean/m
    rot = f.get("pregameRotation") or {}
    at = stamp(q["logged_at"])
    # Only explicitly timestamped tracking opportunities. Missing capture
    # information does not turn into a zero opportunity signal.
    delta, known = 0., 0.
    for o in rot.get("opportunities") or []:
        if o.get("stat") != "points" or not o.get("available") or not number(o.get("delta")):
            continue
        try:
            if o.get("through", "") < q["date"] and o.get("through") and stamp(o["latestCapture"]) <= at and o.get("games", 0) >= 5:
                delta, known = clamp(o["delta"], -.5, .5)*2, 1.
        except (KeyError, ValueError, TypeError):
            pass
    alloc = rot.get("allocationMinutes")
    shift = clamp((alloc-m)/10,-2,2) if number(alloc) and alloc > 0 else 0.
    return {"key": key(row), "date": q["date"], "at": at, "final": stamp(g["source_fetched_at"]),
            "m": m, "mean": mean, "actual": g["actual"], "actualM": actual_m, "rate": rate,
            "x": [1., clamp((m-26)/12,-2,2), clamp((rate-.6)/.4,-2,2), shift, delta, known],
            "opportunityKnown": bool(known)}

def solve(a, b):
    # Small strictly positive ridge system; deterministic pivoted elimination.
    n = len(b)
    z = [list(a[i])+[b[i]] for i in range(n)]
    for i in range(n):
        pivot = max(range(i,n), key=lambda j: abs(z[j][i]))
        z[i], z[pivot] = z[pivot], z[i]
        d = z[i][i]
        if abs(d) < 1e-12:
            raise ValueError("singular ridge system")
        z[i] = [v/d for v in z[i]]
        for j in range(n):
            if j != i:
                scale = z[j][i]
                z[j] = [u-scale*v for u,v in zip(z[j],z[i])]
    return [r[-1] for r in z]

def fit(samples, day, at):
    train = [r for r in samples if r["date"] < day and r["at"] < r["final"] < at]
    days = len({r["date"] for r in train})
    if len(train) < 200 or days < 5:
        return None
    n = len(train[0]["x"])
    a = [[120. if i == j else 0. for j in range(n)] for i in range(n)]
    b = [0.]*n
    targets = []
    for r in train:
        expected = r["rate"] * r["actualM"]
        y = clamp(math.log((r["actual"]+.5)/(expected+.5)), -.7,.7)
        targets.append(y)
        for i,x in enumerate(r["x"]):
            b[i] += x*y
            for j,v in enumerate(r["x"]):
                a[i][j] += x*v
    return {"n": len(train), "days": days, "coef": solve(a,b), "pooled": sum(targets)/(len(train)+120.)}

def points_study(rows):
    samples = [s for r in rows if (s := points_sample(r)) is not None]
    samples.sort(key=lambda r: (r["at"],r["key"]))
    cuts = {}
    for r in samples:
        cuts[r["date"]] = min(cuts.get(r["date"],r["at"]),r["at"])
    fits = {d:fit(samples,d,at) for d,at in cuts.items()}
    groups = defaultdict(list)
    evaluated = []
    for r in samples:
        model = fits[r["date"]]
        if model is None:
            continue
        factor = lambda v: math.exp(clamp(v,math.log(.9),math.log(1.1)))
        p = r["mean"]*factor(model["pooled"])
        q = r["mean"]*factor(sum(a*b for a,b in zip(model["coef"],r["x"])))
        item = {"date":r["date"],"key":r["key"],"baseline":r["mean"],"pooled":p,"candidate":q,"actual":r["actual"],
                "trainN":model["n"],"trainDays":model["days"],"opportunityKnown":r["opportunityKnown"]}
        evaluated.append(item)
        for name in ["all","day/"+r["date"],"workload/"+workload(r["m"])]:
            groups[name].append(item)
    scores = {}
    for name,rs in sorted(groups.items()):
        scores[name] = {"n":len(rs),"dates":len({r["date"] for r in rs})}
        for k in ("baseline","pooled","candidate"):
            scores[name][k+"MAE"] = statistics.mean(abs(r[k]-r["actual"]) for r in rs)
            scores[name][k+"RMSE"] = math.sqrt(statistics.mean((r[k]-r["actual"])**2 for r in rs))
    return {"eligible":len(samples),"compared":len(evaluated),"opportunityKnown":sum(r["opportunityKnown"] for r in samples),
            "scores":scores,"predictions":evaluated,
            "note":"Exploratory points mean study on known development dates; no probability or selection claims. Actual minutes used only as training exposure."}

def run(path):
    raw = path.read_bytes()
    report = json.loads(raw)
    rows,review,pushes = clean(report)
    return {"policy":POLICY,"inputSHA":hashlib.sha256(raw).hexdigest(),"frozenSHA":report["frozenSHA"],
            "resolved":len(rows),"review":review,"pushes":pushes,"diagnostics":diagnostic(rows),"points":points_study(rows),
            "note":"Actual-minute substitution is hindsight sensitivity, not a playable forecast or causal attribution."}

if __name__ == "__main__":
    p=argparse.ArgumentParser()
    p.add_argument("input",type=Path)
    p.add_argument("--out",type=Path,required=True)
    a=p.parse_args()
    r=run(a.input)
    a.out.parent.mkdir(parents=True,exist_ok=True)
    with a.out.open("x") as f:
        json.dump(r,f,indent=2,allow_nan=False)
    print(json.dumps({"resolved":r["resolved"],"review":r["review"],"points":{k:v for k,v in r["points"].items() if k!="predictions"}},indent=2))
