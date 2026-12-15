"""Earlier-available historical regulation half labels, not live forecasts."""
import argparse,json,math
from collections import defaultdict
from datetime import date,datetime,time,timedelta
from zoneinfo import ZoneInfo
from pathlib import Path

def stamp(s):
    t=datetime.fromisoformat(s.replace("Z","+00:00"))
    if t.tzinfo is None:raise ValueError("missing timezone")
    return t
def number(v):return isinstance(v,(int,float)) and not isinstance(v,bool) and math.isfinite(v)
def counts(xs):return isinstance(xs,list) and len(xs)==4 and all(number(x) and x>=0 and x==int(x) for x in xs)
def decode(doc):
    g=doc["game"];day=date.fromisoformat(g["date"]);at=stamp(doc["capturedAt"])
    cut=datetime.combine(day,time.min,ZoneInfo("America/New_York"))
    teams={g["home_team"]["ID"] if "ID" in g["home_team"] else g["home_team"]["id"],g["visitor_team"]["ID"] if "ID" in g["visitor_team"] else g["visitor_team"]["id"]}
    if doc["schema"]!=1 or g["status"]!="Final" or len(teams)!=2 or min(teams)<=0 or g["id"]<=0 or at<=cut:raise ValueError("bad game")
    seen=set();sums=defaultdict(lambda:[0.,0.]);out=[]
    for p in doc["players"]:
        m,n=p["firstMinutes"],p["secondMinutes"];a,b=p["first"],p["second"]
        if p["id"]<=0 or p["id"] in seen or p["team"] not in teams or not all(number(x) and 0<=x<=24 for x in (m,n)) or not counts(a) or not counts(b):raise ValueError("bad player")
        if (m==0 and sum(a)>0) or (n==0 and sum(b)>0):raise ValueError("counts without minutes")
        seen.add(p["id"]);sums[p["team"]][0]+=m;sums[p["team"]][1]+=n
        out.append(dict(game=g["id"],date=day,at=at,cut=cut,player=p["id"],team=p["team"],m=m,n=n,a=a,b=b))
    if set(sums)!=teams or any(not 118<=x<=122 for values in sums.values() for x in values):raise ValueError("incomplete team")
    return out
def predict(r,prior):
    # The evaluation-day cutoff is conservative: before local midnight.
    hist=[p for p in prior if p["player"]==r["player"] and p["team"]==r["team"] and p["date"]<r["date"] and p["at"]<r["cut"] and 0<(r["date"]-p["date"]).days<=90 and p["m"]>0]
    hist=sorted(hist,key=lambda p:(p["date"],p["game"]))[-20:]
    if len(hist)<5 or sum(p["n"] for p in hist)<60 or r["m"]<=0:return None
    # Estimate second-half workload residual, shrink toward mirroring H1.
    shift=sum(p["n"]-p["m"] for p in hist)/(len(hist)+10)
    target=min(24,max(0,r["m"]+max(-4,min(4,shift))))
    exposure=sum(p["n"] for p in hist)
    rates=[sum(p["b"][k] for p in hist)/exposure for k in range(4)]
    adaptive=[(r["a"][k]+24*rates[k])/(r["m"]+24) for k in range(4)]
    return dict(n=len(hist),minutes=target,stats=[target*x for x in adaptive])
def study(rows):
    groups=defaultdict(list);descriptive=defaultdict(lambda:dict(n=0,firstMinutes=0.,secondMinutes=0.))
    for r in rows:
        if r["m"]<=0:continue
        band="under10" if r["m"]<10 else "10-15" if r["m"]<15 else "15+"
        s=descriptive[band];s["n"]+=1;s["firstMinutes"]+=r["m"];s["secondMinutes"]+=r["n"]
        p=predict(r,rows)
        if p is None:continue
        for scope in ("all",band,"day/"+str(r["date"])):
            groups[scope].append((r,p))
    scores={}
    for scope,rs in sorted(groups.items()):
        n=len(rs)
        scores[scope]=dict(n=n,dates=len({r["date"] for r,p in rs}),mirrorMinutesMAE=sum(abs(r["n"]-r["m"]) for r,p in rs)/n,
            learnedMinutesMAE=sum(abs(r["n"]-p["minutes"]) for r,p in rs)/n,
            mirrorStatMAE=[sum(abs(r["b"][k]-r["a"][k]) for r,p in rs)/n for k in range(4)],
            learnedStatMAE=[sum(abs(r["b"][k]-p["stats"][k]) for r,p in rs)/n for k in range(4)])
    for s in descriptive.values():
        s["firstMinutes"]/=s["n"];s["secondMinutes"]/=s["n"]
    return dict(policy="regulation-half-tendency-v1",players=len(rows),games=len({r["game"] for r in rows}),descriptive=dict(descriptive),scores=scores,
        note="Reconstructed regulation-only study, not frozen live predictions. Training uses only labels captured before the evaluation date; backfilled labels cannot be backdated. Descriptive groups are hindsight summaries.")
def main():
    p=argparse.ArgumentParser();p.add_argument("--data",type=Path,default=Path("data/half_context"));p.add_argument("--out",type=Path,required=True);a=p.parse_args()
    rows=[];games=set()
    for path in sorted(a.data.glob("*.json")):
        doc=json.loads(path.read_bytes());g=doc["game"]["id"]
        if g in games:raise ValueError("duplicate game")
        games.add(g);rows.extend(decode(doc))
    r=study(rows);a.out.parent.mkdir(parents=True,exist_ok=True);a.out.write_text(json.dumps(r,indent=2,allow_nan=False)+"\n")
    print(json.dumps(r,indent=2))
if __name__=="__main__":main()
