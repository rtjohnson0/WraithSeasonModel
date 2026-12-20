"""Lossless per-date storage of large historical JSONL ledgers.

Tracked shards are the durable source; the legacy filename is reconstructed
for existing model readers and writers. Never delete rows or trim history.
"""
import argparse
import json
import re
import tempfile
from pathlib import Path

NAMES = (
    "v2_guardedlog", "v2_guardedsettled",
    "v3_production_forecasts", "v3_production_settled",
)
ROOT = Path("data")
LIMIT = 90 * 1024 * 1024
DATE = re.compile(r"[0-9]{4}-[0-9]{2}-[0-9]{2}")


def canonical(name, root=ROOT):
    return root / (name + ".jsonl")


def folder(name, root=ROOT):
    return root / "ledger_shards" / name


def shard_paths(root=ROOT):
    return sorted(p for name in NAMES for p in folder(name, root).glob("*.jsonl"))


def is_shard(path):
    p = Path(path)
    return (len(p.parts) == 4 and p.parts[:2] == ("data", "ledger_shards")
            and p.parts[2] in NAMES and p.suffix == ".jsonl"
            and DATE.fullmatch(p.stem) is not None)


def hydrate(root=ROOT):
    for name in NAMES:
        source = folder(name, root)
        parts = sorted(source.glob("*.jsonl"))
        if not parts:
            continue  # pre-migration checkout
        target = canonical(name, root)
        if target.exists():
            raise RuntimeError("Refusing to overwrite existing ledger: " + str(target))
        with tempfile.NamedTemporaryFile(dir=root, delete=False) as out:
            tmp = Path(out.name)
            try:
                for part in parts:
                    if not DATE.fullmatch(part.stem):
                        raise ValueError("Invalid shard filename: " + str(part))
                    with part.open("rb") as src:
                        for line in src:
                            out.write(line)
                out.flush()
                tmp.replace(target)
            finally:
                tmp.unlink(missing_ok=True)


def pack(root=ROOT):
    for name in NAMES:
        target = canonical(name, root)
        if not target.exists():
            continue
        dest = folder(name, root)
        dest.mkdir(parents=True, exist_ok=True)
        with tempfile.TemporaryDirectory(dir=root) as tmp:
            tmp = Path(tmp)
            handles = {}
            try:
                with target.open("rb") as src:
                    for line in src:
                        if not line.strip():
                            continue
                        row = json.loads(line)
                        date = row.get("date")
                        if not isinstance(date, str) or not DATE.fullmatch(date):
                            raise ValueError("Invalid ledger date: " + str(date))
                        if date not in handles:
                            handles[date] = (tmp / (date + ".jsonl")).open("ab")
                        handles[date].write(line.rstrip(b"\r\n") + b"\n")
            finally:
                for handle in handles.values():
                    handle.close()
            parts = sorted(tmp.glob("*.jsonl"))
            if not parts and (target.stat().st_size or any(dest.glob("*.jsonl"))):
                raise RuntimeError("Refusing empty ledger migration: " + str(target))
            for part in parts:
                if part.stat().st_size >= LIMIT:
                    raise RuntimeError("Daily shard exceeds safety limit: " + str(part))
            new_names = {part.name for part in parts}
            for part in parts:
                part.replace(dest / part.name)
            for old in dest.glob("*.jsonl"):
                if old.name not in new_names:
                    old.unlink()
            target.unlink()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("hydrate", "pack"))
    parser.add_argument("--data", type=Path, default=ROOT)
    args = parser.parse_args()
    (hydrate if args.mode == "hydrate" else pack)(args.data)
