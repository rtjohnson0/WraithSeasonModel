"""Fixed chronological calibration study on #47 archive; never publishes picks."""
import argparse
from collections import defaultdict
from pathlib import Path
import json
import math
from replay_loss_lab import clean, stamp, key, clamp, loss

POLICY = "archived-stat-calibration-v1"
ARMS = ("original", "repaired", "market", "halfMarket", "learned")

def sample(row):
    f,g=row["forecast"],row["grade"]
    q=f["question"]
    return dict(key=key(row),date=q["date"],stat=q["stat"],at=stamp(q["logged_at"]),
                final=stamp(g["source_fetched_at"]),original=f["baselineOver"],
                repaired=f["candidateOver"],market=f["marketOver"],y=int(g["actual"]>q["line"]))

def fit(rows, stat, day, at):
    # Fixed convex grid, penalty toward the repaired incumbent. No selection
    # based on evaluation-day results. Weight is independently fit by stat.
    train=[r for r in rows if r["stat"]==stat and r["date"]<day and r["at"]<r["final"]<at]
    days=len({r["date"] for r in train})
    if len(train)<200 or days<5:
        return None
    def objective(w):
        return sum(loss((1-w)*r["repaired"]+w*r["market"],r["y"]) for r in train)/len(train)+.005*w*w
    weight=min((i/20 for i in range(21)),key=lambda w:(objective(w),w))
    return dict(weight=weight,n=len(train),days=days,through=max(r["date"] for r in train))

def evaluate(rows):
    rows=sorted(rows,key=lambda r:(r["at"],r["key"]))
    cuts={}
    for r in rows:
        cuts[r["date"]]=min(cuts.get(r["date"],r["at"]),r["at"])
    fits={}
    groups=defaultdict(list)
    predictions=[]
    for r in rows:
        k=(r["stat"],r["date"])
        if k not in fits:
            fits[k]=fit(rows,*k,cuts[r["date"]])
        m=fits[k]
        if m is None:
            continue
        p=r["repaired"];q=r["market"];w=m["weight"]
        item=dict(date=r["date"],key=r["key"],stat=r["stat"],y=r["y"],fit=m,
                  original=r["original"],repaired=p,market=q,halfMarket=(p+q)/2,learned=(1-w)*p+w*q)
        predictions.append(item)
        for scope in ("all",r["stat"],"day/"+r["date"],r["stat"]+"/day/"+r["date"]):
            groups[scope].append(item)
    scores={}
    for scope,rs in sorted(groups.items()):
        n=len(rs)
        scores[scope]=dict(n=n,dates=len({r["date"] for r in rs}),arms={
            a:dict(logLoss=sum(loss(r[a],r["y"]) for r in rs)/n,
                   brier=sum((r[a]-r["y"])**2 for r in rs)/n,
                   hits=sum((r[a]>=.5)==bool(r["y"]) for r in rs))
            for a in ARMS})
    return dict(policy=POLICY,eligible=len(rows),compared=len(predictions),scores=scores,
                predictions=predictions,note="Retrospective known development dates. Not a prospective validation, shortlist, or production probability change.")

if __name__=="__main__":
    parser=argparse.ArgumentParser()
    parser.add_argument("input",type=Path)
    parser.add_argument("--out",type=Path,required=True)
    a=parser.parse_args()
    source=json.loads(a.input.read_bytes())
    rows,review,pushes=clean(source)
    report=evaluate([sample(r) for r in rows])
    report.update(frozenSHA=source["frozenSHA"],review=review,pushes=pushes)
    a.out.parent.mkdir(parents=True,exist_ok=True)
    with a.out.open("x") as f:
        json.dump(report,f,indent=2,allow_nan=False)
    print(json.dumps({k:v for k,v in report.items() if k not in ("predictions","scores")}))
    for k in ("all","points","assists","rebounds","threes"):
        print(k,json.dumps(report["scores"].get(k)))
