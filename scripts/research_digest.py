"""Read-only inventory of recent default-branch research reports.
A digest is not an activation manifest; no models or ledgers are written.
"""
import argparse
from datetime import datetime,timezone
import hashlib,io,json,os,subprocess,zipfile
from pathlib import Path

SOURCES={
 "minuteTail":("v3-minute-tail-shadow.yml","v3-minute-tail-shadow","report.json"),
 "correlationSelection":("v3-correlation-selection-shadow.yml","v3-correlation-selection-shadow","report.json"),
 "reboundOpportunity":("v3-rebound-opportunity-shadow.yml","v3-rebound-opportunity-shadow","report.json"),
 "threeZero":("v3-three-zero-shadow.yml","v3-three-zero-shadow","report.json"),
 "dailyLoss":("v3-daily-loss-shadow.yml","v3-daily-loss-shadow","report.json"),
 "pregameProbability":("v3-challenger-gate.yml","v3-probability-readiness","report.json"),
 "coverage":("v3-research-coverage.yml","v3-research-coverage","report.json"),
 "freshness":("v3-model-freshness.yml","v3-model-freshness","report.json"),
 "directionalDrift":("v3-directional-drift.yml","v3-directional-drift","report.json"),
 "minutes":("minutes-promotion-gate.yml","minutes-promotion-readiness","receipt.json"),
 "halftime":("halftime-research-grade.yml","halftime-mean-grades","report.json"),
 "halfTendencies":("half-tendency-study.yml","half-tendency-study","report.json"),
 "halfDispersion":("half-dispersion.yml","half-dispersion","half-dispersion.json"),
}
def stamp(s):
    t=datetime.fromisoformat(s.replace("Z","+00:00"))
    if t.tzinfo is None:raise ValueError("missing timezone")
    return t
def gh(path):
    return subprocess.check_output(["gh","api",path],timeout=60)
def candidate(runs,branch):
    # Do not use successful PR fixture runs in place of actual scheduled data.
    rows=[r for r in runs if r.get("head_branch")==branch and r.get("event") in ("schedule","workflow_dispatch")]
    return max(rows,key=lambda r:(stamp(r["created_at"]),int(r["id"])),default=None)
def artifact_bytes(raw,basename):
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        names=[n for n in z.namelist() if n.rsplit("/",1)[-1]==basename]
        if len(names)!=1 or z.getinfo(names[0]).file_size>5_000_000:raise ValueError("unexpected report format")
        b=z.read(names[0]);doc=json.loads(b)
        if not isinstance(doc,dict):raise ValueError("report is not an object")
        return b,doc
def load_source(repo,branch,now,spec):
    workflow,name,basename=spec
    entry={"workflow":workflow,"artifactName":name,"status":"missing"}
    runs=json.loads(gh(f"repos/{repo}/actions/workflows/{workflow}/runs?branch={branch}&per_page=30"))["workflow_runs"]
    r=candidate(runs,branch)
    if r is None:return entry
    entry.update(runId=r["id"],runURL=r["html_url"],runCreatedAt=r["created_at"],headSHA=r["head_sha"],runStatus=r["status"],conclusion=r["conclusion"])
    if r["status"]!="completed" or r["conclusion"]!="success":
        entry["status"]="latest run not successful";return entry
    age=(now-stamp(r["created_at"])).total_seconds()/3600
    entry["ageHours"]=round(age,2)
    if age<0 or age>36:
        entry["status"]="stale or future run";return entry
    artifacts=json.loads(gh(f"repos/{repo}/actions/runs/{int(r['id'])}/artifacts?per_page=100"))["artifacts"]
    matches=[a for a in artifacts if a["name"]==name and not a["expired"]]
    if len(matches)!=1:
        entry["status"]="missing or ambiguous artifact";return entry
    a=matches[0]
    if a["size_in_bytes"]>3_000_000:
        entry["status"]="oversized artifact";return entry
    b,doc=artifact_bytes(gh(f"repos/{repo}/actions/artifacts/{int(a['id'])}/zip"),basename)
    # Preserve exact separate report schemas; do not combine incompatible metrics.
    entry.update(status="available",artifactId=a["id"],sha256=hashlib.sha256(b).hexdigest(),report=doc)
    return entry
def main():
    p=argparse.ArgumentParser();p.add_argument("--out",type=Path,required=True);p.add_argument("--inventory-only",action="store_true");a=p.parse_args()
    now=datetime.now(timezone.utc);repo=os.environ["GITHUB_REPOSITORY"];branch=os.environ.get("DEFAULT_BRANCH","main")
    rows={}
    for key,spec in SOURCES.items():
        if a.inventory_only:
            rows[key]={"workflow":spec[0],"artifactName":spec[1],"status":"fixture: no API requested"};continue
        try:rows[key]=load_source(repo,branch,now,spec)
        except (ValueError,KeyError,TypeError,subprocess.SubprocessError,zipfile.BadZipFile):
            rows[key]={"workflow":spec[0],"artifactName":spec[1],"status":"retrieval or validation failed"}
    out=dict(policy="research-digest-v1",asOf=now.isoformat(),sources=rows,productionActivation=False,
        note="Default-branch scheduled/manual reports only. Freshness is run age, not proof of current underlying source data. Missing and failed sources stay explicit; never pool unlike metrics. Read-only research inventory.")
    a.out.parent.mkdir(parents=True,exist_ok=True);a.out.write_text(json.dumps(out,indent=2,allow_nan=False)+"\n")
    for k,v in rows.items():print(k,v["status"],v.get("runId",""))
if __name__=="__main__":main()
