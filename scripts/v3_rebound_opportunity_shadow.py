import json, math, sys, unittest
from pathlib import Path
from collections import defaultdict
from datetime import datetime, timezone

def stamp(s):
    try:
        t=datetime.fromisoformat(s.replace("Z","+00:00"))
        return t if t.tzinfo else None
    except (ValueError, AttributeError, TypeError):
        return None

def load(path):
    rows={}
    for line in Path(path).open():
        x=json.loads(line)
        g=x.get("grade",{})
        a,b,c=map(stamp,(x.get("logged_at"),x.get("tip"),g.get("source_fetched_at")))
        if not (a and b and c and a<b<c and c<=datetime.now(timezone.utc)): continue
        if g.get("result") not in ("WIN","LOSS") or not g.get("source_hash") or not g.get("settlement_version"): continue
        if any(g.get(k)!=x.get(k) for k in ("date","game_id","player_id","stat","line","side","logged_at","book","odds")): continue
        if g.get("source_game_id")!=x.get("game_id") or g.get("source_player_id")!=x.get("player_id"): continue
        if not isinstance(x.get("prob"),(int,float)) or not .5<=x["prob"]<1: continue
        k=(x["date"],x["game_id"],x["player_id"],x["stat"],(x.get("next",{}).get("production") or {}).get("revision","unknown"))
        if k not in rows or a<stamp(rows[k]["logged_at"]): rows[k]=x
    return sorted(rows.values(),key=lambda x:(x["date"],x["game_id"],x["player_id"],x["stat"]))

def prior(rows,x):
    t=stamp(x["logged_at"])
    return [r for r in rows if r["date"]<x["date"] and stamp(r["grade"]["source_fetched_at"])<t and (r.get("next",{}).get("production") or {}).get("revision")== (x.get("next",{}).get("production") or {}).get("revision")]

def summary(rows):
    n=len(rows)
    if not n:return {"n":0}
    p=[x["prob"] for x in rows]; y=[int(x["grade"]["result"]=="WIN") for x in rows]
    return {"n":n,"dates":len({x["date"] for x in rows}),"hitRate":sum(y)/n,"meanConfidence":sum(p)/n,"brier":sum((a-b)**2 for a,b in zip(p,y))/n,"flatROI":sum(x["grade"].get("flat",0) for x in rows)/n}

def main():
    rows=load("data/v3_production_settled.jsonl")
    out=analyze(rows)
    dest=Path("run_evidence")/NAME/"report.json"
    dest.parent.mkdir(parents=True,exist_ok=True)
    dest.write_text(json.dumps(out,indent=2,allow_nan=False)+"\n")
    print(dest)

NAME="rebound-opportunity"
def bucket(x):
    e=(x.get("next") or {}).get("reboundEnvironment") or {}
    return "environment-covered" if e.get("available") else "environment-missing"

def finite(x):
    return type(x) in (int,float) and math.isfinite(x)

def analyze(rows):
    groups=defaultdict(list)
    for x in rows:
        if x["stat"]!="rebounds":continue
        for k in ("all",x["side"],x["side"]+"/"+bucket(x)):groups[k].append(x)
    out={}
    for k,g in groups.items():
        d=summary(g)
        errors=[x["grade"]["actual"]-x["proj_mean"] for x in g if finite(x.get("proj_mean")) and finite(x["grade"].get("actual"))]
        d["meanResidual"]=sum(errors)/len(errors) if errors else None
        rates=[x["grade"]["actual"]/x["actualMinutes"]-x["proj_mean"]/x["proj_min"] for x in g if finite(x.get("actualMinutes")) and 0<x["actualMinutes"]<=70 and finite(x.get("proj_min")) and 0<x["proj_min"]<=48 and finite(x.get("proj_mean")) and finite(x["grade"].get("actual"))]
        d["meanResidualN"]=len(errors)
        d["perMinuteResidualN"]=len(rates)
        d["perMinuteResidual"]=sum(rates)/len(rates) if rates else None
        out[k]=d
    return {"policy":"diagnostic only","groups":out}

class Tests(unittest.TestCase):
    def test_missing_projection_not_counted(self):
        x=dict(stat="rebounds",side="OVER",prob=.7,date="2026-12-16",actualMinutes=30,proj_min=32,grade={"actual":5,"result":"LOSS"})
        g=analyze([x])["groups"]["all"]
        self.assertEqual(g["perMinuteResidualN"],0)
        self.assertIsNone(g["meanResidual"])

    def test_missing_not_covered(self):
        self.assertEqual(bucket({"next":{}}),"environment-missing")

if __name__=="__main__":
    if "--test" in sys.argv: unittest.main(argv=[sys.argv[0]])
    else: main()
