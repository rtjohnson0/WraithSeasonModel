#!/usr/bin/env python3
"""Publish only the existing public halftime report to a dedicated branch.
No whole-site deployment, no main state mutation, no protected-board data.
"""
import base64
import json
import os
from datetime import datetime, timezone
from pathlib import Path
from urllib.request import Request, urlopen
from urllib.error import HTTPError

BRANCH = "live-feed"
FILE = "live-feed/halftime.json"

def stamp(value):
    t = datetime.fromisoformat(value.replace("Z", "+00:00"))
    if t.tzinfo is None:
        raise ValueError("missing timezone")
    return t

def combine(previous, current, now):
    if current.get("schema") != 1 or not isinstance(current.get("plays"), list):
        raise ValueError("invalid live snapshot")
    at = stamp(current["capturedAt"])
    if not -60 <= (now-at).total_seconds() <= 480:
        raise ValueError("stale or future live capture")
    if previous and stamp(previous["capturedAt"]) >= at:
        return None
    # Skip idle writes once no games are in progress. Publish an empty snapshot
    # once after games end so a still-fresh earlier report cannot show as live.
    if not current["plays"] and (not previous or not previous.get("plays")):
        return None
    if previous and previous.get("date") == current.get("date"):
        from publish_in_game import accept
        current = accept({"board":{"date":current["date"]},"halftime":previous}, current, now=now)["halftime"]
    return current

def main():
    repo = os.environ["GITHUB_REPOSITORY"]
    token = os.environ["GITHUB_TOKEN"]
    api = "https://api.github.com/repos/" + repo
    def request(method, path, body=None):
        req = Request(api+path, method=method,
            data=None if body is None else json.dumps(body).encode(),
            headers={"Authorization":"Bearer "+token, "Accept":"application/vnd.github+json",
                     "Content-Type":"application/json","X-GitHub-Api-Version":"2022-11-28"})
        with urlopen(req,timeout=20) as r:
            return json.load(r)
    current = json.loads(Path("data/halftime.json").read_text(encoding="utf-8"))
    try:
        result = request("GET", "/contents/"+FILE+"?ref="+BRANCH)
        previous = json.loads(base64.b64decode(result["content"]))
        sha = result["sha"]
    except HTTPError as exc:
        if exc.code != 404:
            raise
        previous, sha = None, None
    payload = combine(previous,current,datetime.now(timezone.utc))
    if payload is None:
        print("No new in-game feed needed.")
        return
    # Create the branch only when actual live coverage first exists.
    try:
        request("GET","/git/ref/heads/"+BRANCH)
    except HTTPError as exc:
        if exc.code != 404:
            raise
        request("POST","/git/refs",{"ref":"refs/heads/"+BRANCH,"sha":os.environ["GITHUB_SHA"]})
    body = {"message":"Refresh public in-game tracker [skip ci]","branch":BRANCH,
            "content":base64.b64encode(json.dumps(payload,separators=(",",":")).encode()).decode()}
    if sha:
        body["sha"] = sha
    request("PUT","/contents/"+FILE,body)
    print(f"Published {len(payload['plays'])} tracked live rows; main and Pages unchanged.")

if __name__ == "__main__":
    main()
