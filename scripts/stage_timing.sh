#!/usr/bin/env bash
# Source only; never alter shell options or command arguments.
stage_timing_init() {
    STAGE_TIMING_FILE="${STAGE_TIMING_FILE:-run_evidence/runtime/daily.tsv}"
    mkdir -p "$(dirname "$STAGE_TIMING_FILE")" || return 1
    printf 'stage\telapsed_seconds\texit_status\n' > "$STAGE_TIMING_FILE"
}
timed_stage() {
    local label="$1" start=$SECONDS status=0
    if [[ "$1" == go && "${2:-}" == run ]]; then label="${3:-go}"; fi
    if [[ "$1" == python3 ]]; then label="${2:-python3}"; fi
    # Distinguish bounded Go stages without leaking arbitrary arguments.
    if [[ "$1" == timeout && "${3:-}" == go && "${4:-}" == run ]]; then label="${5:-go}"; fi
    if "$@"; then status=0; else status=$?; fi
    printf '%s\t%s\t%s\n' "$label" "$((SECONDS-start))" "$status" >> "$STAGE_TIMING_FILE" || echo "Stage timing write failed" >&2
    return "$status"
}
