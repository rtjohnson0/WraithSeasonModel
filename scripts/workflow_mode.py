"""Select DST-correct Eastern run slots, using cron rather than queue start hour."""
# Maintainers can explicitly request full Daily on a push using the
# [refresh-models] commit marker, or a tested pretip path with [refresh-fast].
# During slate hours, V3 runtime changes request a cached refresh.
import json
import os
import re
import subprocess
from datetime import datetime
from zoneinfo import ZoneInfo


def select(event, requested, schedule, branch, default_branch, now=None):
    if branch != default_branch:
        raise ValueError('Publishing is restricted to the default branch.')
    if event == 'push':
        return (requested if requested in {'daily','pretip'} else 'site'), True
    if event == 'workflow_dispatch':
        if requested not in {'bootstrap', 'daily', 'pretip', 'site', 'fast', 'settle'}:
            raise ValueError('Unknown workflow mode')
        return requested, True
    now = now or datetime.now(ZoneInfo('America/New_York'))
    minute, hours = schedule.split()[:2]
    if minute == '7,37' and hours == '0-4,15-23':
        # One cron, no duplicate DST-offset runs. Use current Eastern time
        # for a queued refresh; there is no reason to replay missed quotes.
        return 'pretip', 11 <= now.hour <= 23
    hour = int(hours)
    offset = int(now.utcoffset().total_seconds() // 3600)
    if minute == '23' and hour in (10,11):
        return 'settle', (hour + offset) % 24 == 6
    if minute == '53' and hour in (14,15):
        return 'settle', (hour + offset) % 24 == 10
    target = {13:9,14:9,19:15,20:15,22:18,23:18,0:20,1:20}.get(hour)
    if target is None:
        raise ValueError('Unexpected schedule')
    # The cron expression identifies the intended slot even after a long queue delay.
    return ('daily' if target == 9 else 'pretip'), (hour + offset) % 24 == target



def push_refresh(paths, now):
    return 11 <= now.hour <= 23 and any(
        path.startswith(('internal/v3/', 'cmd/v3/', 'internal/rotation/', 'internal/predictor/'))
        and path.endswith('.go') and not path.endswith('_test.go')
        or path in ('scripts/fast_pregame.sh', 'scripts/pregame_scheduler.py')
        for path in paths)


def engine_push():
    try:
        with open(os.environ['GITHUB_EVENT_PATH'], encoding='utf-8') as stream:
            before = json.load(stream).get('before', '')
        if not re.fullmatch('[0-9a-f]{40}', before) or before == '0'*40:
            return False
        diff = subprocess.check_output(
            ['git', 'diff', '--name-only', '-z', before, 'HEAD', '--'],
            timeout=20).decode('utf-8', 'replace')
        return push_refresh(diff.split(chr(0)), datetime.now(ZoneInfo('America/New_York')))
    except (KeyError, ValueError, OSError, subprocess.SubprocessError):
        print('::warning::Cannot identify changed engine files; retaining site build')
        return False


if __name__ == '__main__':
    mode, active = select(os.environ['EVENT_NAME'], os.environ.get('REQUESTED_MODE', ''),
                          os.environ.get('EVENT_SCHEDULE', ''), os.environ['RUN_BRANCH'],
                          os.environ['DEFAULT_BRANCH'])
    if os.environ['EVENT_NAME']=='push' and mode=='site' and engine_push():
        mode='fast'
        print('V3 runtime changed during slate hours; refreshing cached forecasts')
    # Bootstrap downloads inputs; it intentionally does not deploy an untrained site.
    publish = active and mode != 'bootstrap'
    with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf-8') as out:
        out.write(f'mode={mode}\nactive={str(active).lower()}\npublish={str(publish).lower()}\n')
