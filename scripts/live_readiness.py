import argparse,json,math
from pathlib import Path
def gate(doc):
    rows=[]
    for s in doc.get("probabilityScores",[]):
        reasons=[]
        if s.get("Resolved",0)<300 or s.get("Dates",0)<14:reasons.append("insufficient forward sample")
        if any(not isinstance(s.get(k),(int,float)) or not math.isfinite(s[k]) for k in ("MarketLoss","ModelLoss","ModelBrier","MarketBrier")):reasons.append("missing or invalid scores")
        elif s["MarketLoss"]-s["ModelLoss"]<.001 or s["ModelBrier"]>s["MarketBrier"]:reasons.append("market comparison failed")
        if s.get("Captured",0)<=0 or s.get("Resolved",0)/s["Captured"]<.7:reasons.append("insufficient resolved coverage")
        rows.append(dict(scope=s.get("Scope"),readyForReview=not reasons,reasons=reasons))
    return dict(policy="live-readiness-v1",scores=rows,publicEnabled=False,note="Review only; requires prospective receipts, independent selection testing and provider verification.")
def main():
    p=argparse.ArgumentParser();p.add_argument("--input",type=Path,required=True);p.add_argument("--out",type=Path,required=True);a=p.parse_args();r=gate(json.loads(a.input.read_bytes()));a.out.parent.mkdir(parents=True,exist_ok=True);a.out.write_text(json.dumps(r,indent=2))
if __name__=="__main__":main()
