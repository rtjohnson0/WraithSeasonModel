"""Reuse only a complete, recently fetched NBA active-player directory.

The cache receipt stores the original capture time and the complete roster in
one atomic file. A restored file's mtime is never freshness evidence.
"""
import argparse
import hashlib
import json
import os
import tempfile
from collections import Counter
from datetime import datetime, timedelta, timezone
from pathlib import Path

MAX_AGE = timedelta(minutes=30)
CACHE = "roster_cache.json"
ROSTER = "players_active.jsonl"


def checked_roster(raw):
    players, teams = {}, Counter()
    for line in raw.splitlines():
        row = json.loads(line)
        pid = row.get("id")
        nested = (row.get("team") or {}).get("id") or 0
        flat = row.get("team_id") or 0
        if nested and flat and nested != flat:
            raise ValueError("conflicting team identity")
        team = nested or flat
        if type(pid) is not int or pid <= 0 or type(team) is not int or team < 0:
            raise ValueError("invalid player/team identity")
        if pid in players:
            raise ValueError("duplicate player")
        players[pid] = team
        if team:
            teams[team] += 1
    if len(teams) != 30 or min(teams.values()) < 8:
        raise ValueError("incomplete league roster")
    return len(players)


def atomic_write(path, content):
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, temp = tempfile.mkstemp(prefix=".roster-", dir=path.parent)
    try:
        with os.fdopen(fd, "wb") as out:
            out.write(content)
            out.flush()
            os.fsync(out.fileno())
        os.replace(temp, path)
    finally:
        if os.path.exists(temp):
            os.unlink(temp)


def record(directory, now):
    raw = (directory / ROSTER).read_bytes()
    count = checked_roster(raw)
    receipt = {"version": 1, "captured_at": now.isoformat(),
               "sha256": hashlib.sha256(raw).hexdigest(), "roster": raw.decode("utf-8")}
    atomic_write(directory / CACHE, json.dumps(receipt, separators=(",", ":")).encode())
    print(f"Recorded complete active roster ({count} players) at {now.isoformat()}")


def reuse(directory, now):
    try:
        receipt = json.loads((directory / CACHE).read_bytes())
        if receipt["version"] != 1:
            raise ValueError("unknown receipt version")
        captured = datetime.fromisoformat(receipt["captured_at"])
        if captured.tzinfo is None:
            raise ValueError("missing capture timezone")
        age = now - captured
        if not timedelta(0) <= age <= MAX_AGE:
            raise ValueError("capture outside 30-minute freshness window")
        raw = receipt["roster"].encode("utf-8")
        if hashlib.sha256(raw).hexdigest() != receipt["sha256"]:
            raise ValueError("roster hash mismatch")
        count = checked_roster(raw)
        atomic_write(directory / ROSTER, raw)
        print(f"Using verified active roster ({count} players, age {age.total_seconds()/60:.1f} min; no API requests)")
        return True
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as exc:
        print(f"Active roster cache miss: {exc}; fresh league capture required")
        return False


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("mode", choices=["record", "reuse"])
    parser.add_argument("--data", type=Path, default=Path("data"))
    args = parser.parse_args()
    now = datetime.now(timezone.utc)
    if args.mode == "record":
        record(args.data, now)
        return 0
    return 0 if reuse(args.data, now) else 1


if __name__ == "__main__":
    raise SystemExit(main())
