import json
import tempfile
import unittest
from datetime import datetime, timedelta, timezone
from pathlib import Path

from active_roster_cache import CACHE, ROSTER, record, reuse


def league():
    return "".join(json.dumps({"id": t * 100 + n, "team": {"id": t}}) + "\n"
                   for t in range(1, 31) for n in range(1, 9)).encode()


class ActiveRosterCacheTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.directory = Path(self.temp.name)
        self.now = datetime(2026, 12, 23, 19, tzinfo=timezone.utc)
        self.raw = league()
        (self.directory / ROSTER).write_bytes(self.raw)

    def test_complete_capture_reuse_preserves_original_time(self):
        record(self.directory, self.now)
        before = (self.directory / CACHE).read_bytes()
        (self.directory / ROSTER).unlink()
        self.assertTrue(reuse(self.directory, self.now + timedelta(minutes=29)))
        self.assertEqual((self.directory / ROSTER).read_bytes(), self.raw)
        self.assertEqual((self.directory / CACHE).read_bytes(), before)

    def test_stale_future_and_unstamped_data_fail_closed(self):
        self.assertFalse(reuse(self.directory, self.now))
        record(self.directory, self.now)
        for offset in (-1, 31, 1440):
            self.assertFalse(reuse(self.directory, self.now + timedelta(minutes=offset)))
        self.assertEqual((self.directory / ROSTER).read_bytes(), self.raw)

    def test_tampered_cache_and_partial_fetch_fail_closed(self):
        record(self.directory, self.now)
        receipt = json.loads((self.directory / CACHE).read_bytes())
        receipt["roster"] = receipt["roster"][:-3]
        (self.directory / CACHE).write_text(json.dumps(receipt))
        self.assertFalse(reuse(self.directory, self.now))
        (self.directory / ROSTER).write_text('{"id":1,"team_id":1}\n')
        with self.assertRaises(ValueError):
            record(self.directory, self.now)
        self.assertFalse(reuse(self.directory, self.now))


if __name__ == "__main__":
    unittest.main()
