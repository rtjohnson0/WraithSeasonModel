"""Estimate remaining-count dispersion using earlier available regulation halves."""
import argparse,json
from pathlib import Path
from collections import defaultdict
from half_tendency_study import decode,predict
def study(rows):
    out=defaultdict(lambda:[0,0.,0.])
    for r in rows:
        p=predict(r,rows)
        if p is None:continue
        for k,mean in enumerate(p["stats"]):
            if mean<=0:continue
            s=out[k];s[0]+=1;s[1]+=(r["b"][k]-mean)**2-mean;s[2]+=mean**2
    return {str(k):dict(n=n,alpha=max(0,min(2,num/den)) if n>=100 and den>0 else None) for k,(n,num,den) in out.items()}
def main():
    p=argparse.ArgumentParser();p.add_argument("--data",type=Path,default=Path("data/half_context"));p.add_argument("--out",type=Path,required=True);a=p.parse_args()
    rows=[];seen=set()
    for f in sorted(a.data.glob("*.json")):
        d=json.loads(f.read_bytes());g=d["game"]["id"]
        if g in seen:raise ValueError("duplicate game")
        seen.add(g);rows.extend(decode(d))
    a.out.parent.mkdir(parents=True,exist_ok=True);a.out.write_text(json.dumps(dict(policy="half-dispersion-study-v1",scores=study(rows)),indent=2,allow_nan=False))
if __name__=="__main__":main()
