"""Report degraded V3 capture separately; keep successful V2 publication usable."""
import json
import os
import sys
from datetime import datetime, timezone, timedelta
from pathlib import Path
from pregame_scheduler import stamp, EASTERN

def inspect(board, live, started, now):
    date = now.astimezone(EASTERN).date().isoformat()
    upcoming = {str(g.get("id")) for g in board.get("games", []) if stamp(g.get("tip")) and stamp(g["tip"]) > now}
    if board.get("date") != date:
        return "DEGRADED: current schedule board missing"
    if not upcoming:
        return "OK: no remaining pregame games"
    at = stamp(live.get("at"))
    if live.get("date") != date or not at or not started <= at <= now:
        return "DEGRADED: V3 did not write a current capture; previous forecasts remain research only after expiry"
    covered = set()
    for row in live.get("rows") or []:
        q, u = stamp(row.get("quote_at")), stamp(row.get("source_updated_at"))
        if q and u and timedelta(0) <= now-q <= timedelta(minutes=30) and timedelta(0) <= now-u <= timedelta(hours=6):
            covered.add(str(row.get("game_id")))
    missing = upcoming-covered
    if missing:
        return "DEGRADED: fresh V3 market coverage missing for game IDs " + ", ".join(sorted(missing))
    return f"OK: V3 fresh capture covers {len(upcoming)} upcoming games (qualification is separate)"

def read(path):
    try:
        obj=json.loads(Path(path).read_text())
        return obj if isinstance(obj,dict) else {}
    except (OSError, ValueError):
        return {}

if __name__ == "__main__":
    msg=inspect(read("data/board.json"),read("data/v3_live_board.json"),stamp(sys.argv[1]),datetime.now(timezone.utc))
    print(("::warning::" if msg.startswith("DEGRADED") else "::notice::")+msg)
    if summary:=os.getenv("GITHUB_STEP_SUMMARY"):
        with open(summary,"a") as out: out.write("### Fast V3 capture\n"+msg+"\n")
