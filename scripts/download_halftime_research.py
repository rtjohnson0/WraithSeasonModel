"""Download bounded recent public halftime research receipts via authenticated gh."""
import argparse
from datetime import datetime,timezone,timedelta
import io,json,os,re,subprocess,zipfile
from pathlib import Path

def gh(*args):
    return subprocess.check_output(["gh","api",*args],timeout=90)
def select(items,cut):
    return [a for a in items if re.fullmatch(r"halftime-research-[0-9]+",a["name"]) and not a["expired"] and datetime.fromisoformat(a["created_at"].replace("Z","+00:00"))>=cut]
def ordered_receipts(items,limit=200):
    # Preserve the earliest available polls in the inspected inventory.
    unique={int(a["id"]):a for a in items}
    rows=sorted(unique.values(),key=lambda a:(datetime.fromisoformat(a["created_at"].replace("Z","+00:00")),int(a["id"])))
    return rows[:limit],len(rows)>limit

def main():
    p=argparse.ArgumentParser();p.add_argument("--out",type=Path,required=True);a=p.parse_args()
    repo=os.environ["GITHUB_REPOSITORY"];cut=datetime.now(timezone.utc)-timedelta(days=14)
    a.out.mkdir(parents=True,exist_ok=True)
    chosen=[]
    for page in range(1,11):
        items=json.loads(gh(f"repos/{repo}/actions/artifacts?per_page=100&page={page}"))["artifacts"]
        chosen.extend(select(items,cut))
        if len(items)<100 or (items and datetime.fromisoformat(items[-1]["created_at"].replace("Z","+00:00"))<cut):break
    else:print("WARNING: reached inventory page bound; older captures may be missing")
    chosen,truncated=ordered_receipts(chosen)
    if truncated:print("WARNING: download bound reached; newest receipts omitted to retain earlier polls in inspected inventory")
    for item in chosen:
        if item["size_in_bytes"]>2_000_000:raise ValueError("oversized halftime receipt")
        raw=gh(f"repos/{repo}/actions/artifacts/{int(item['id'])}/zip")
        with zipfile.ZipFile(io.BytesIO(raw)) as z:
            matches=[n for n in z.namelist() if n.rsplit("/",1)[-1]=="halftime-research.json"]
            if len(matches)!=1 or z.getinfo(matches[0]).file_size>5_000_000:raise ValueError("unexpected artifact format")
            data=z.read(matches[0]);json.loads(data)
        (a.out/f"{int(item['id'])}.json").write_bytes(data)
    print(f"Downloaded {len(chosen)} recent research receipts")
if __name__=="__main__":main()
