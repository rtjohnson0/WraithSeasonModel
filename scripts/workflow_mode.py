"""Select DST-correct Eastern run slots, using cron rather than queue start hour."""
# Maintainers can explicitly request full Daily on a push using the
# [refresh-models] commit marker, or a tested pretip path with [refresh-fast].
# Otherwise pushes remain site-only.
import os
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



if __name__ == '__main__':
    mode, active = select(os.environ['EVENT_NAME'], os.environ.get('REQUESTED_MODE', ''),
                          os.environ.get('EVENT_SCHEDULE', ''), os.environ['RUN_BRANCH'],
                          os.environ['DEFAULT_BRANCH'])
    # Bootstrap downloads inputs; it intentionally does not deploy an untrained site.
    publish = active and mode != 'bootstrap'
    with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf-8') as out:
        out.write(f'mode={mode}\nactive={str(active).lower()}\npublish={str(publish).lower()}\n')
