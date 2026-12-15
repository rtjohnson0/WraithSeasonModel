"""Earlier-only archived opportunity comparison. No live pricing or selections."""
import argparse
from collections import defaultdict
from datetime import date
import json
import math
from pathlib import Path
from replay_loss_lab import clean, stamp, number, clamp

STATS=("points","assists","rebounds","threes")
FIELDS={"points":"pts","assists":"ast","rebounds":"reb","threes":"fg3m"}

def count(v):
    return number(v) and v>=0 and v==int(v)

def minutes(v):
    if isinstance(v,str) and ":" in v:
        try:
            m,s=map(float,v.split(":"))
            if m<0 or not 0<=s<60:
                return None
            v=m+s/60
        except ValueError:
            return None
    try:
        v=float(v)
        return v if math.isfinite(v) and 0<v<=70 else None
    except (TypeError,ValueError):
        return None

def box(row):
    g=row.get("game") or {};p=row.get("player") or {};t=row.get("team") or {}
    try:
        captured=stamp(row["_stats_fetched_at"]);tip=stamp(g["datetime"])
        day=date.fromisoformat(g["date"][:10])
        if captured<=tip or row.get("_stats_endpoint")!="/nba/v1/stats" or row.get("period") not in (None,0) or g.get("status")!="Final":
            return None
        ids=(g["id"],p["id"],t["id"])
        if not all(count(x) and x>0 for x in ids) or ids[2] not in (g.get("home_team_id"),g.get("visitor_team_id")):
            return None
        if not all(count(g.get(k)) for k in ("home_team_score","visitor_team_score")) or not all(count(row.get(k)) for k in ("pts","reb","ast","fg3m")):
            return None
        m=minutes(row.get("min"))
        if m is None or not t.get("abbreviation"):
            return None
        return dict(game=ids[0],player=ids[1],team=ids[2],abbr=t["abbreviation"],date=day,at=captured,minutes=m,raw=row)
    except (KeyError,TypeError,ValueError):
        return None

def load_boxes(path):
    out=defaultdict(list)
    with path.open(encoding="utf-8-sig") as f:
        for line in f:
            if line.strip():
                b=box(json.loads(line))
                if b is not None:
                    out[b["player"]].append(b)
    return out

def load_tracking(root,stat):
    out=defaultdict(list)
    prefix={"assists":"passing","rebounds":"rebounding"}.get(stat)
    if not prefix:
        return out
    for path in sorted((root/"context").glob(prefix+"_*.jsonl")):
        with path.open(encoding="utf-8-sig") as f:
            for line in f:
                if not line.strip():continue
                w=json.loads(line);r=w.get("row") or {}
                try:
                    if r.get("type")!=prefix or r.get("period") not in (None,0) or r.get("range") not in (None,""):continue
                    at=stamp(w["captured_at"])
                    out[(r["game_id"],r["player_id"],r["team_id"])].append((at,r.get("stats") or {}))
                except (KeyError,ValueError,TypeError):continue
    return out

def history(q,boxes,cut):
    day=date.fromisoformat(q["date"]);versions={};ambiguous=set()
    for b in boxes:
        if b["abbr"].upper()!=q.get("team","").upper() or b["game"]==q["game_id"] or not 0<(day-b["date"]).days<=120 or b["at"]>=cut:
            continue
        k=b["game"];old=versions.get(k)
        if old is not None and (old["team"]!=b["team"] or old["date"]!=b["date"]):
            ambiguous.add(k);continue
        if old is None or b["at"]>old["at"]:
            versions[k]=b
        elif b["at"]==old["at"] and b!=old:
            ambiguous.add(k)
    return sorted((b for k,b in versions.items() if k not in ambiguous),key=lambda b:(b["date"],b["game"]))[-40:]

def tracking_at(b,tracking,cut):
    tip=stamp(b["raw"]["game"]["datetime"])
    versions=[(at,r) for at,r in tracking.get((b["game"],b["player"],b["team"]),[]) if tip<at<cut]
    if not versions:return None
    at=max(t for t,_ in versions)
    rows=[r for t,r in versions if t==at]
    return rows[0] if all(r==rows[0] for r in rows) else None

def components(b,tracking,cut,stat):
    r=b["raw"];y=r[FIELDS[stat]]
    if stat=="points":
        if not all(count(r.get(k)) for k in ("fgm","fga","fg3m","fg3a","ftm","fta")):return None
        a=[r["fga"]-r["fg3a"],r["fg3a"],r["fta"]];s=[r["fgm"]-r["fg3m"],r["fg3m"],r["ftm"]]
        if sum(w*x for w,x in zip((2,3,1),s))!=y:return None
    elif stat=="threes":
        a=[r.get("fg3a")];s=[y]
    else:
        tr=tracking_at(b,tracking,cut)
        if tr is None:return None
        if stat=="assists":
            if tr.get("ast")!=y:return None
            a=[tr.get("potential_ast")];s=[y]
        else:
            if tr.get("reb")!=y:return None
            a=[tr.get("oreb_chances"),tr.get("dreb_chances")];s=[tr.get("oreb"),tr.get("dreb")]
            if not all(count(x) for x in a+s) or sum(s)!=y:return None
            if tr.get("reb_chances")!=sum(a):return None
    if not all(count(x) for x in a+s) or any(x>v for x,v in zip(s,a)):return None
    return a,s

def estimate(f,boxes,tracking,stat):
    q=f["question"]
    try:
        cut=stamp(f["fitCutoff"])
        if cut>stamp(q["logged_at"]):return None
    except (KeyError,ValueError,TypeError):return None
    m=f["projectedMinutes"];base=f["baselineMean"]
    if not number(m) or not 0<m<=48 or not number(base) or base<=0:return None
    hist=history(q,boxes,cut)
    covered=[]
    for i,b in enumerate(hist):
        v=components(b,tracking,cut,stat)
        if v is not None:covered.append((i,b,*v))
    recent=[r for r in covered if r[0]>=len(hist)-10]
    if len(recent)<5 or len(recent)<.6*min(10,len(hist)) or recent[-1][0]<len(hist)-2:return None
    exposure=sum(b["minutes"] for _,b,_,_ in recent)
    if exposure<60:return None
    weights={"points":(2,3,1),"rebounds":(1,1)}.get(stat,(1,))
    long_a=[sum(a[k] for _,_,a,_ in covered) for k in range(len(weights))]
    long_s=[sum(s[k] for _,_,_,s in covered) for k in range(len(weights))]
    recent_a=[sum(a[k] for _,_,a,_ in recent) for k in range(len(weights))]
    if sum(long_a)<15:return None
    direct=sum(b["raw"][FIELDS[stat]] for _,b,_,_ in recent)/exposure
    # Beta(.5,.5) stabilizes conversion; a component with no historical
    # attempts contributes zero when recent attempts are also zero.
    rates=[recent_a[k]/exposure*(long_s[k]+.5)/(long_a[k]+1) for k in range(len(weights))]
    separate=sum(w*r for w,r in zip(weights,rates))
    def adjusted(rate):return base*clamp(.5+.5*rate/(base/m),.8,1.2)
    return dict(recentGames=len(recent),conversionGames=len(covered),directRate=direct,
                componentRate=separate,componentRates=rates,baseline=base,
                recent=adjusted(direct),candidate=adjusted(separate))

def run(source,root,stat):
    doc=json.loads(source.read_bytes());rows,review,pushes=clean(doc)
    boxes=load_boxes(root/"stats_2026.jsonl");tracking=load_tracking(root,stat)
    eligible=0;pred=[];groups=defaultdict(list)
    for row in rows:
        f=row["forecast"];q=f["question"]
        if q["stat"]!=stat:continue
        eligible+=1
        v=estimate(f,boxes[q["player_id"]],tracking,stat)
        if v is None:continue
        v.update(date=q["date"],game=q["game_id"],player=q["player_id"],actual=row["grade"]["actual"])
        pred.append(v);groups["all"].append(v);groups["day/"+q["date"]].append(v)
    scores={}
    for name,rs in sorted(groups.items()):
        n=len(rs);s=dict(n=n,dates=len({r["date"] for r in rs}))
        for arm in ("baseline","recent","candidate"):
            s[arm+"MAE"]=sum(abs(r[arm]-r["actual"]) for r in rs)/n
            s[arm+"RMSE"]=math.sqrt(sum((r[arm]-r["actual"])**2 for r in rs)/n)
        scores[name]=s
    return dict(policy="archived-opportunity-components-v1",stat=stat,frozenSHA=doc["frozenSHA"],
                eligible=eligible,covered=len(pred),scores=scores,predictions=pred,
                note="Retrospective mean comparison, no target minutes, live probability or production change.")

if __name__=="__main__":
    p=argparse.ArgumentParser()
    p.add_argument("--stat",choices=STATS,required=True);p.add_argument("--data",type=Path,required=True)
    p.add_argument("--graded",type=Path,required=True);p.add_argument("--out",type=Path,required=True)
    a=p.parse_args();r=run(a.graded,a.data,a.stat)
    a.out.parent.mkdir(parents=True,exist_ok=True)
    with a.out.open("x") as f:json.dump(r,f,indent=2,allow_nan=False)
    print(json.dumps({k:v for k,v in r.items() if k!="predictions"},indent=2))
