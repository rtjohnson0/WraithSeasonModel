"""Prevent delayed automatic historical downloads from contending with pregame.

Manual dispatch remains available for deliberate maintenance. All automatic
jobs must have enough time left to finish within the Eastern off-peak window.
"""
import argparse
import os
from datetime import datetime, timedelta
from zoneinfo import ZoneInfo

EASTERN = ZoneInfo("America/New_York")


def allowed(now, minutes, event):
    if minutes <= 0:
        raise ValueError("Positive bounded runtime required")
    if event == "workflow_dispatch":
        return True
    eastern = now.astimezone(EASTERN)
    end = eastern.replace(hour=10, minute=30, second=0, microsecond=0)
    return eastern + timedelta(minutes=minutes) <= end


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--minutes", type=int, required=True)
    args = parser.parse_args()
    now = datetime.now(EASTERN)
    if not allowed(now, args.minutes, os.environ.get("GITHUB_EVENT_NAME", "")):
        print("::notice::Delayed historical BDL download deferred to the next off-peak run; pregame API capacity reserved.")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
