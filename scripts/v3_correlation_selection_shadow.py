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

NAME="correlation-selection"
def select(rows,diverse):
    result=[]; seen=set()
    for x in sorted(rows,key=lambda x:(-x["prob"],x["player_id"],x["stat"])):
        if diverse and x["player_id"] in seen:continue
        result.append(x);seen.add(x["player_id"])
        if len(result)==2:break
    return result

def analyze(rows):
    groups=defaultdict(list)
    for x in rows:
        if x.get("tier")=="PAPER":
            rev=((x.get("next") or {}).get("production") or {}).get("revision")
            if rev:groups[x["date"],x["game_id"],rev].append(x)
    # Settled-only comparison is descriptive: cannot claim a prospective replay
    # until unresolved and excluded candidate receipts are included.
    a=[];b=[];matched=0
    for g in groups.values():
        p=select(g,False);q=select(g,True)
        if len(p)==len(q)==2:a+=p;b+=q;matched+=1
    return {"policy":"settled-only diagnostic, not selection promotion","matchedGameRevisions":matched,"matchedGames":len({(x["date"],x["game_id"]) for x in a}),"uncapped":summary(a),"onePerPlayer":summary(b)}

class Tests(unittest.TestCase):
    def test_revisions_not_mixed(self):
        a=[dict(date="2026-12-16",game_id=1,player_id=i,stat="points",prob=.7,tier="PAPER",next={"production":{"revision":str(i)}}) for i in (1,2)]
        self.assertEqual(analyze(a)["matchedGameRevisions"],0)

    def test_cap(self):
        a=[{"player_id":1,"stat":"points","prob":.7},{"player_id":1,"stat":"pra","prob":.69},{"player_id":2,"stat":"points","prob":.65}]
        self.assertEqual([x["player_id"] for x in select(a,True)],[1,2])

if __name__=="__main__":
    if "--test" in sys.argv: unittest.main(argv=[sys.argv[0]])
    else: main()
