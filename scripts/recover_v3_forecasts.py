"""Recover earlier frozen questions from an explicitly selected failed daily run.

Never restore old live boards, model weights, or prices for today's predictions.
Existing canonical history wins exact timestamp ties and retains all new keys.
"""
import argparse
from pathlib import Path
from sync_state import merge_jsonl

def recover(source, target):
    if not source.is_file() or not target.is_file():
        raise RuntimeError("Recovery requires both original and retained forecast ledgers")
    current = target.read_text(encoding="utf-8")
    retained = source.read_text(encoding="utf-8")
    if not retained.strip():
        raise RuntimeError("Refusing empty recovery input")
    merged = merge_jsonl(str(target), "", current, retained)
    tmp = target.with_suffix(".recovery.tmp")
    try:
        tmp.write_text(merged, encoding="utf-8")
        tmp.replace(target)
    finally:
        tmp.unlink(missing_ok=True)
    print("Recovered immutable V3 questions; live board was not restored.")

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    args = parser.parse_args()
    recover(args.source, Path("data/v3_production_forecasts.jsonl"))
