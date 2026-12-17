#!/usr/bin/env python3
"""Run V3's existing earlier-data fit and gate, and retain auditable evidence.
A rejected update does not interrupt V2, or count as a successful V3 refresh.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
from datetime import datetime, timezone
from zoneinfo import ZoneInfo


def load_json(path):
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return {}


def digest(path):
    try:
        return hashlib.sha256(path.read_bytes()).hexdigest()
    except OSError:
        return None


def invoke(args, timeout):
    try:
        p = subprocess.run(["go", "run", "./cmd/v3repair", *args],
                           capture_output=True, text=True, timeout=timeout)
        # Keep source data and subprocess logs out of public job summaries.
        return p.returncode == 0, "ok" if p.returncode == 0 else "exit_" + str(p.returncode)
    except subprocess.TimeoutExpired:
        return False, "timeout"
    except OSError:
        return False, "launch_error"


def atomic_write(path, obj):
    with tempfile.NamedTemporaryFile(mode="w", encoding="utf-8",
                                    dir=path.parent, delete=False) as out:
        tmp = Path(out.name)
        json.dump(obj, out, indent=2)
        out.write("\n")
    try:
        os.replace(tmp, path)
    finally:
        if tmp.exists():
            tmp.unlink()


def restore_bytes(path, content):
    """Restore exact verified bytes via a sibling temporary file."""
    tmp = None
    try:
        with tempfile.NamedTemporaryFile(mode="wb", dir=path.parent, delete=False) as out:
            tmp = Path(out.name)
            out.write(content)
            out.flush()
            os.fsync(out.fileno())
        os.replace(tmp, path)
    finally:
        if tmp is not None:
            tmp.unlink(missing_ok=True)


def train(data=Path("data"), evidence=Path("run_evidence/v3-training"),
          timeout=300, runner=invoke, now=None, reuse_verified=False):
    data, evidence = Path(data), Path(evidence)
    evidence.mkdir(parents=True, exist_ok=True)
    now = now or datetime.now(timezone.utc)
    day = now.astimezone(ZoneInfo("America/New_York")).date().isoformat()
    candidate = evidence / "candidate_model.json"
    # No stale candidate may masquerade as a fit from the current attempt.
    candidate.unlink(missing_ok=True)
    base = data / "model.json"
    calibration = data / "calibration.json"
    prior = load_json(data / "v3_production.json")
    before = {str(p): digest(p) for p in (base, calibration)}
    args = ["-data", str(data), "-date", day]
    # Snapshot only a previously verified same-day model/recipe pair. Never
    # restore yesterday's recipe or an unverified pair.
    pair = [data / "v3_production_model.json", data / "v3_production.json"]
    saved = None
    if prior.get("date") == day and all(p.is_file() for p in pair):
        snapshot = [p.read_bytes() for p in pair]
        prior_ok, _ = runner([*args, "-status"], min(timeout, 60))
        if prior_ok and all(p.read_bytes() == b for p,b in zip(pair,snapshot)):
            saved = snapshot
    if reuse_verified and saved is not None:
        success, reason = True, "verified_same_day_reuse"
        verified, verify_reason = True, "ok"
    else:
        success, reason = runner([*args, "-refresh", "-candidate-out", str(candidate)], timeout)
        verified, verify_reason = runner([*args, "-status"], min(timeout, 60))
    rollback = "not_needed" if verified else "no_verified_same_day_pair"
    if not verified and saved is not None:
        try:
            for path, content in zip(pair, saved):
                restore_bytes(path, content)
            verified, verify_reason = runner([*args, "-status"], min(timeout, 60))
            rollback = "restored_verified" if verified else "restore_unverified"
        except OSError:
            rollback = "restore_failed"
            verified = False
    plan = load_json(data / "v3_production.json") if verified else {}
    cand = load_json(candidate)
    unchanged = all(digest(Path(p)) == h for p, h in before.items())
    if not unchanged:
        raise RuntimeError("V2 model/calibration unexpectedly changed")
    if rollback == "restored_verified":
        state = "rollback_verified_same_day_recipe"
    elif verified and success:
        state = "reused" if prior.get("modelID") == plan.get("modelID") and prior.get("asOf") == plan.get("asOf") else "validated"
    elif verified:
        state = "refresh_failed_valid_same_day_recipe"
    else:
        state = "fallback_no_valid_recipe"
    receipt = {
        "date": day, "attemptedAt": now.isoformat(), "status": state,
        "refreshResult": reason, "verificationResult": verify_reason,
        "rollback": rollback,
        "baseTrainedBefore": load_json(base).get("trained_before"),
        "candidateTrainedBefore": cand.get("trained_before"),
        "candidateSHA256": digest(candidate),
        "activeV3TrainedBefore": plan.get("trainedBefore"),
        "activeV3ModelID": plan.get("modelID"),
        "activeV3AsOf": plan.get("asOf"),
        "validatedMethods": {k: v.get("method") for k, v in plan.get("choices", {}).items()},
        "v2Unchanged": unchanged,
    }
    atomic_write(evidence / "receipt.json", receipt)
    msg = (f"V3 training: {state}; base through {receipt['baseTrainedBefore']}; "
           f"candidate through {receipt['candidateTrainedBefore']}; "
           f"active V3 through {receipt['activeV3TrainedBefore']}")
    print(msg, flush=True)
    if state not in {"validated", "reused"}:
        print("::warning::" + msg)
    summary = os.environ.get("GITHUB_STEP_SUMMARY")
    if summary:
        with open(summary, "a", encoding="utf-8") as f:
            f.write("\n### V3 automatic training\n" + msg + "\n")
            f.write("\nValidated methods: " + json.dumps(receipt["validatedMethods"]) + "\n")
    return receipt


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--timeout", type=int, default=300)
    parser.add_argument("--reuse-verified", action="store_true", help="Reuse a verified same-day pair instead of refitting on quote-only refreshes")
    args = parser.parse_args()
    if args.timeout <= 0:
        parser.error("timeout must be positive")
    train(timeout=args.timeout, reuse_verified=args.reuse_verified)
