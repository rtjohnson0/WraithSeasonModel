"""Detect missing final-game coverage. Only the Go graders may settle bets."""
import json
import sys
from datetime import datetime, timedelta
from pathlib import Path
from zoneinfo import ZoneInfo


def rows(path, day):
    needle = day.encode()
    with path.open('rb') as stream:
        for line in stream:
            if needle in line:
                yield json.loads(line)


def missing(forecasts, stats, day):
    expected = {r['game_id'] for r in forecasts if r.get('date') == day and r.get('game_id')}
    teams = {}
    for row in stats:
        game = row.get('game') or {}
        gid = game.get('id')
        team = (row.get('team') or {}).get('id')
        if gid not in expected or str(game.get('date'))[:10] != day:
            continue
        if str(game.get('status')).strip().lower() != 'final' or row.get('period') not in (None, 0):
            continue
        if not team or team not in (game.get('home_team_id'), game.get('visitor_team_id')):
            continue
        if any(game.get(k) is None for k in ('home_team_score', 'visitor_team_score')):
            continue
        if any(row.get(k) is None for k in ('pts','reb','ast','fg3m','blk')):
            continue
        teams.setdefault(gid, set()).add(team)
    return sorted(gid for gid in expected if len(teams.get(gid, ())) < 2)


if __name__ == '__main__':
    day = (datetime.now(ZoneInfo('America/New_York')).date()-timedelta(days=1)).isoformat()
    ledger = Path('data/v3_production_forecasts.jsonl')
    if not ledger.is_file():
        print('::warning::No production forecast ledger for coverage check')
        sys.exit(2)
    gaps = missing(rows(ledger, day), rows(Path(sys.argv[1]), day), day)
    print(f'{day} missing two-team final coverage for game IDs {gaps}')
    if gaps:
        sys.exit(3)
