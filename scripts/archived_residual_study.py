"""Hierarchical earlier-only workload and rate residual study, no live selections."""
import argparse,json,math,re,statistics
from collections import defaultdict
from datetime import date
from pathlib import Path
from replay_loss_lab import clean,stamp,number,clamp,workload,key

STATS=("points","assists","rebounds","threes")
ARMS=("baseline","pooled","player","opponent","combined")
def opponent(q):
    match=re.fullmatch(r"([A-Z]{2,4})\s+@\s+([A-Z]{2,4})",str(q.get("matchup","")).upper().strip())
    team=str(q.get("team","")).upper()
    if not match or match[1]==match[2] or team not in match.groups():return ""
    return match[2] if team==match[1] else match[1]
def sample(row):
    f,g=row["forecast"],row["grade"];q=f["question"]
    m,am,mean=f["projectedMinutes"],row.get("actualMinutes"),f["baselineMean"]
    if q["stat"] not in STATS or not all(number(v) for v in (m,am,mean)) or not(0<m<=48 and 0<am<=70 and mean>0):return None
    if not q.get("team"):return None
    return dict(key=key(row),date=q["date"],day=date.fromisoformat(q["date"]),at=stamp(q["logged_at"]),final=stamp(g["source_fetched_at"]),
                player=q["player_id"],team=q["team"],opp=opponent(q),stat=q["stat"],m=m,am=am,mean=mean,actual=g["actual"],
                residual=clamp(math.log((g["actual"]+.5)/(mean/m*am+.5)),-.7,.7),minuteResidual=clamp(am-m,-12,12))
def unique_minutes(rows):
    by={};conflicts=set()
    for r in rows:
        k=r["key"][:3]
        if k in by:
            old=by[k]
            if abs(old["m"]-r["m"])>1e-7 or abs(old["am"]-r["am"])>1e-7 or old["team"]!=r["team"]:
                conflicts.add(k)
        else:by[k]=r
    return [r for k,r in by.items() if k not in conflicts]
def fit(rows,day,cut):
    earlier=[r for r in rows if r["date"]<day and 0<(date.fromisoformat(day)-r["day"]).days<=90 and r["at"]<r["final"]<cut]
    stats=defaultdict(list);players=defaultdict(list);opponents=defaultdict(list);mins=defaultdict(list)
    for r in earlier:
        stats[r["stat"]].append(r)
        players[(r["stat"],r["player"],r["team"])].append(r)
        if r["opp"]:opponents[(r["stat"],r["opp"])].append(r)
    for r in unique_minutes(earlier):mins[(r["player"],r["team"])].append(r)
    return stats,players,opponents,mins
def prediction(r,fit):
    stats,players,opponents,mins=fit;pool=stats[r["stat"]]
    if len(pool)<200 or len({p["date"] for p in pool})<5:return None
    pooled=sum(p["residual"] for p in pool)/(len(pool)+120)
    personal=players[(r["stat"],r["player"],r["team"])]
    opp=opponents[(r["stat"],r["opp"])] if r["opp"] else []
    minHist=mins[(r["player"],r["team"])]
    if len(personal)<5 or len({p["date"] for p in personal})<5 or len(minHist)<5:return None
    personalDelta=sum(p["residual"]-pooled for p in personal)/(len(personal)+10)
    opponentKnown=len(opp)>=30 and len({p["date"] for p in opp})>=5
    oppDelta=sum(p["residual"]-pooled for p in opp)/(len(opp)+80) if opponentKnown else 0.
    shift=clamp(sum(p["minuteResidual"] for p in minHist)/(len(minHist)+10),-3,3)
    m=clamp(r["m"]+shift,1,48)
    factor=lambda d:math.exp(clamp(d,math.log(.9),math.log(1.1)))
    base=r["mean"];rate=base/r["m"]
    return dict(date=r["date"],key=r["key"],stat=r["stat"],actual=r["actual"],actualMinutes=r["am"],
                originalMinutes=r["m"],learnedMinutes=m,personalN=len(personal),opponentN=len(opp),opponentKnown=opponentKnown,
                baseline=base,pooled=base*factor(pooled),player=base*factor(pooled+personalDelta),
                opponent=base*factor(pooled+oppDelta),combined=m*rate*factor(pooled+personalDelta+oppDelta))
def evaluate(rows):
    cuts={}
    for r in rows:cuts[r["date"]]=min(cuts.get(r["date"],r["at"]),r["at"])
    fits={day:fit(rows,day,cut) for day,cut in cuts.items()}
    groups=defaultdict(list);pred=[]
    for r in rows:
        p=prediction(r,fits[r["date"]])
        if p is None:continue
        pred.append(p)
        for scope in ("all",r["stat"],r["stat"]+"/workload/"+workload(r["m"]),"day/"+r["date"]):
            groups[scope].append(p)
        if p["opponentKnown"]:groups[r["stat"]+"/opponent-supported"].append(p)
    scores={}
    for scope,rs in sorted(groups.items()):
        s=dict(n=len(rs),dates=len({r["date"] for r in rs}),opponentSupported=sum(r["opponentKnown"] for r in rs))
        for arm in ARMS:
            errors=[r[arm]-r["actual"] for r in rs]
            s[arm]=dict(mae=statistics.mean(map(abs,errors)),rmse=math.sqrt(statistics.mean(e*e for e in errors)),bias=statistics.mean(errors))
        scores[scope]=s
    minutes=unique_minutes([dict(key=p["key"],m=p["originalMinutes"],am=p["actualMinutes"],team="",learned=p["learnedMinutes"]) for p in pred])
    return dict(policy="archived-hierarchical-residual-v1",eligible=len(rows),compared=len(pred),scores=scores,
                minutes=dict(n=len(minutes),baseMAE=statistics.mean(abs(r["m"]-r["am"]) for r in minutes) if minutes else None,
                             candidateMAE=statistics.mean(abs(r["learned"]-r["am"]) for r in minutes) if minutes else None),
                predictions=pred,note="Known retrospective development window, no probability/selection changes. Opponent is a team residual, not a measured defensive scheme. Pooled mixed-stat MAE is descriptive only; inspect per-stat scores.")
if __name__=="__main__":
    p=argparse.ArgumentParser();p.add_argument("--graded",type=Path,required=True);p.add_argument("--out",type=Path,required=True);a=p.parse_args()
    source=json.loads(a.graded.read_bytes());rows,review,pushes=clean(source)
    r=evaluate([s for row in rows if (s:=sample(row)) is not None])
    r.update(frozenSHA=source["frozenSHA"],review=review,pushes=pushes)
    a.out.parent.mkdir(parents=True,exist_ok=True)
    with a.out.open("x") as f:json.dump(r,f,indent=2,allow_nan=False)
    print(json.dumps({k:v for k,v in r.items() if k!="predictions" and k!="scores"},indent=2))
    for k in STATS:print(k,json.dumps(r["scores"].get(k)))
