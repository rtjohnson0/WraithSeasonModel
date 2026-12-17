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

NAME="minute-tail"
def risk(x,history):
    # One observation per earlier player-game; avoid duplicated combo exposure.
    seen={}
    for r in history:
        m=r.get("actualMinutes"); p=r.get("proj_min")
        if type(m) not in (int,float) or type(p) not in (int,float) or not 0<m<=70 or not 0<p<=48:continue
        if abs(p-x["proj_min"])>6:continue
        seen.setdefault((r["date"],r["game_id"],r["player_id"]),m-p)
    if len(seen)<80 or len({k[0] for k in seen})<7:return None
    return sum((e<=-5 if x["side"]=="OVER" else e>=5) for e in seen.values())/len(seen)

def analyze(rows):
    groups=defaultdict(list)
    for x in rows:
        if type(x.get("proj_min")) not in (int,float) or not 0<x["proj_min"]<=48:continue
        if x.get("side") not in ("OVER","UNDER"):continue
        q=risk(x,prior(rows,x))
        groups["all"].append(x)
        groups["insufficient" if q is None else "risk>=30%" if q>=.3 else "risk<30%"].append(x)
    return {"policy":"shadow only; no promotion","groups":{k:summary(v) for k,v in groups.items()}}

class Tests(unittest.TestCase):
    def test_invalid_projection(self):
        for p in (True,float("nan"),49,-1,None):
            self.assertEqual(analyze([{"proj_min":p,"side":"OVER"}])["groups"],{})

    def test_no_early_support(self):
        self.assertIsNone(risk({"proj_min":30,"side":"OVER"},[]))

if __name__=="__main__":
    if "--test" in sys.argv: unittest.main(argv=[sys.argv[0]])
    else: main()
