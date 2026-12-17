import argparse,json,math
from pathlib import Path
def gate(doc):
    rows=[]
    for s in doc.get("probabilityScores",[]):
        reasons=[]
        counts=[s.get(k) for k in ("Resolved","Dates","Captured")]
        valid_counts=all(type(n) is int and n>=0 for n in counts)
        if not valid_counts or (valid_counts and (counts[0]>counts[2] or counts[1]>counts[0])):
            reasons.append("invalid sample counts")
            valid_counts=False
        if not valid_counts or counts[0]<300 or counts[1]<14:reasons.append("insufficient forward sample")
        if any(type(s.get(k)) not in (int,float) or not math.isfinite(s[k]) or s[k]<0 for k in ("MarketLoss","ModelLoss","ModelBrier","MarketBrier")):reasons.append("missing or invalid scores")
        elif s["MarketLoss"]-s["ModelLoss"]<.001 or s["ModelBrier"]>s["MarketBrier"]:reasons.append("market comparison failed")
        if not valid_counts or counts[2]<=0 or counts[0]/counts[2]<.7:reasons.append("insufficient resolved coverage")
        rows.append(dict(scope=s.get("Scope"),readyForReview=not reasons,reasons=reasons))
    return dict(policy="live-readiness-v1",scores=rows,publicEnabled=False,note="Review only; requires prospective receipts, independent selection testing and provider verification.")
def main():
    p=argparse.ArgumentParser();p.add_argument("--input",type=Path,required=True);p.add_argument("--out",type=Path,required=True);a=p.parse_args();r=gate(json.loads(a.input.read_bytes()));a.out.parent.mkdir(parents=True,exist_ok=True);a.out.write_text(json.dumps(r,indent=2))
if __name__=="__main__":main()
