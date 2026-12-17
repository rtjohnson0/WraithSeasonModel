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

NAME="three-zero"
def analyze(rows):
    groups=defaultdict(list)
    for x in rows:
        if x["stat"]!="threes":continue
        for k in (x["side"],x["side"]+"/"+str(x["line"])):groups[k].append(x)
    out={k:summary(g) for k,g in groups.items()}
    zero=[]
    for x in rows:
        if x["stat"]=="threes" and x["line"]==.5:
            p=x["prob"] if x["side"]=="UNDER" else 1-x["prob"]
            actual=x["grade"].get("actual")
            if type(actual) not in (int,float) or not math.isfinite(actual) or actual<0 or actual%1:continue
            if x["side"] not in ("UNDER","OVER"):continue
            y=int(actual==0)
            zero.append((p,y))
    return {"policy":"exact half-point zero-event calibration audit","groups":out,"zeroEvent":{"n":len(zero),"forecast":sum(p for p,y in zero)/len(zero) if zero else None,"actual":sum(y for p,y in zero)/len(zero) if zero else None,"brier":sum((p-y)**2 for p,y in zero)/len(zero) if zero else None}}

class Tests(unittest.TestCase):
    def test_zero_requires_valid_actual(self):
        x=dict(stat="threes",side="UNDER",line=.5,prob=.7,date="2026-12-16",grade={"result":"WIN","actual":None})
        self.assertEqual(analyze([x])["zeroEvent"]["n"],0)
        x["grade"]["actual"]=0
        self.assertEqual(analyze([x])["zeroEvent"]["actual"],1)

    def test_empty(self):
        self.assertEqual(analyze([])["zeroEvent"]["n"],0)

if __name__=="__main__":
    if "--test" in sys.argv: unittest.main(argv=[sys.argv[0]])
    else: main()
