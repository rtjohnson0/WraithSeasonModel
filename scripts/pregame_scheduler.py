"""Choose two-hour and per-tip refreshes from the last verified slate."""
import json
import os
from datetime import datetime, timedelta, timezone
from pathlib import Path
from zoneinfo import ZoneInfo

EASTERN = ZoneInfo("America/New_York")
ROUTINE = "7 */2 * * *"
NEAR_TIP = "2,17,32,47 * * * *"
# Start early enough for data fetch, prediction and deployment. A late
# scheduler invocation can still refresh until the late window.
# A second best-effort window catches late lineup confirmations; Daily
# still owns the writer and existing prediction-time cutoffs.
EARLY = timedelta(minutes=90)
LATE = timedelta(minutes=40)
FINAL_EARLY = timedelta(minutes=40)
FINAL_LATE = timedelta(minutes=12)


def stamp(value):
    try:
        dt = datetime.fromisoformat(value.replace("Z", "+00:00"))
        return dt if dt.tzinfo else None
    except (AttributeError, ValueError, TypeError):
        return None


def decision(event, schedule, board, now):
    if event == "workflow_dispatch":
        return True, "manual scheduler request"
    if schedule == ROUTINE:
        return True, "two-hour routine refresh"
    if schedule != NEAR_TIP:
        raise ValueError("Unknown scheduler cron")
    # Never treat an old slate as today's schedule. The routine refresh
    # bootstraps missing schedules without repeatedly hammering the API.
    if board.get("date") != now.astimezone(EASTERN).date().isoformat():
        return False, "no verified current slate; routine refresh will recover"
    updated = stamp(board.get("at"))
    # A delayed cron should not miss the final refresh because it lands in
    # the gap between windows. The final pass takes precedence at 40 min.
    for game in board.get("games") or []:
        tip = stamp(game.get("tip"))
        if tip is None:
            continue
        lead = tip - now
        if FINAL_LATE <= lead <= FINAL_EARLY:
            window, label = FINAL_EARLY, "late-lineup pre-tip"
        elif LATE <= lead <= EARLY:
            window, label = EARLY, "pre-tip"
        else:
            continue
        if updated is not None and tip - window <= updated <= now:
            continue
        return True, label + " refresh due for " + str(game.get("matchup", game.get("id", "game")))
    return False, "no unrefreshed upcoming tip in window"


def main():
    try:
        board = json.loads(Path("data/board.json").read_text(encoding="utf-8"))
        if not isinstance(board, dict):
            board = {}
    except (OSError, ValueError):
        board = {}
    refresh, reason = decision(os.environ["EVENT_NAME"], os.environ.get("EVENT_SCHEDULE", ""),
                               board, datetime.now(timezone.utc))
    print(reason)
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as out:
        out.write("refresh=" + str(refresh).lower() + "\n")


if __name__ == "__main__":
    main()
