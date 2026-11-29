#!/usr/bin/env bash
# bench.sh — reproduce the reqmd benchmark from the Hugo /benchmarks/ page.
#
# Builds reqmd, reqmd-bench-gen, and reqmd-bench-run, then measures:
#   1. Baseline: the real bundled spec/ tree (a few thousand requirements).
#   2. Scaling:  synthetic corpora at 71k, 180k, 360k, 720k requirements.
#
# Each command at each scale runs 5 times by default (`--runs N` raises it);
# the median wall time is reported.
# Results (with CPU/OS/Go metadata) are saved to a timestamped JSON file.
#
# Usage:
#   ./bench.sh                      # full benchmark, runner defaults
#   ./bench.sh --runs 5             # more runs (slower, more stable)
#   ./bench.sh --baseline-only      # just the real spec, no scaling
#   ./bench.sh --scales 71000,360000   # custom scales (total requirement targets)
#   ./bench.sh --topology connected   # synthetic connected V-model instead of clones
#   ./bench.sh --out results.json   # custom output path
#   ./bench.sh --ab /old/reqmd --runs 5   # A/B: previous build vs the new one, same
#                                       # corpus, exact peak RSS + output parity
#   ./bench.sh --env "GOMAXPROCS=4,REQMD_GOGC=100"   # env for every measured run
#   ./bench.sh --topology connected --results        # also measure check --results
#   ./bench.sh --reuse              # keep/regenerate-less: reuse corpora in the work dir
#
# Output: bench-results-YYYYMMDD-HHMMSS.json in the project root (or --out).
set -euo pipefail

cd "$(dirname "$0")"

# --- defaults ---
# Only handled here: anything unset is left to reqmd-bench-run's own defaults,
# so the two never drift.
RUNS=""
SCALES=""
OUT=""
EXTRA_ARGS=""
TOPOLOGY=""
RESULTS_DIR="bench-results"
AB=""
BENCH_ENV=""
RESULTS=""
REUSE=""

# --- parse args ---
while [[ $# -gt 0 ]]; do
  case "$1" in
    --runs)         RUNS="$2"; shift 2 ;;
    --scales)       SCALES="$2"; shift 2 ;;
    --out)          OUT="$2"; shift 2 ;;
    --topology)     TOPOLOGY="$2"; shift 2 ;;
    --ab)           AB="$2"; shift 2 ;;
    --env)          BENCH_ENV="$2"; shift 2 ;;
    --results)      RESULTS="1"; shift ;;
    --reuse)        REUSE="1"; shift ;;
    --baseline-only) EXTRA_ARGS="$EXTRA_ARGS --skip-scaling"; shift ;;
    --scaling-only)  EXTRA_ARGS="$EXTRA_ARGS --skip-baseline"; shift ;;
    --verbose)       EXTRA_ARGS="$EXTRA_ARGS --verbose"; shift ;;
    -h|--help)
      grep '^#' "$0" | head -20
      exit 0 ;;
    *) echo "unknown flag: $1" >&2; exit 2 ;;
  esac
done

# --- timestamped output path ---
if [[ -z "$OUT" ]]; then
  mkdir -p "$RESULTS_DIR"
  OUT="$RESULTS_DIR/bench-results-$(date +%Y%m%d-%H%M%S).json"
fi

# A/B and env flags travel as separate argv words, never as a shell string, so a
# binary path with spaces still reaches the runner intact.
AB_ARGS=()
if [[ -n "$AB" ]]; then AB_ARGS+=(-ab "$AB"); fi
if [[ -n "$BENCH_ENV" ]]; then AB_ARGS+=(-env "$BENCH_ENV"); fi
if [[ -n "$RESULTS" ]]; then AB_ARGS+=(-results); fi
if [[ -n "$REUSE" ]]; then AB_ARGS+=(-reuse); fi

WORK="/tmp/reqmd-bench-$$"
BIN_DIR="/tmp/reqmd-bench-bins-$$"

# A parity failure (bench-run -ab -parity) exits non-zero; with `set -e` the
# normal cleanup at the end would be skipped, so always remove the scratch dirs.
cleanup() {
  rm -rf "$BIN_DIR"
  # -reuse corpora are kept so the next run can reuse them.
  if [[ -z "$REUSE" ]]; then rm -rf "$WORK"; fi
}
trap cleanup EXIT

echo ">>> Building reqmd, reqmd-bench-gen, reqmd-bench-run..." >&2
mkdir -p "$BIN_DIR"
go build -o "$BIN_DIR/reqmd"          ./cmd/reqmd          >&2
go build -o "$BIN_DIR/reqmd-bench-gen" ./cmd/reqmd-bench-gen >&2
go build -o "$BIN_DIR/reqmd-bench-run" ./cmd/reqmd-bench-run >&2

RUN_ARGS=()
[[ -n "$RUNS" ]]     && RUN_ARGS+=(-runs "$RUNS")
[[ -n "$SCALES" ]]   && RUN_ARGS+=(-scales "$SCALES")
[[ -n "$TOPOLOGY" ]] && RUN_ARGS+=(-topology "$TOPOLOGY")

echo ">>> Starting benchmark (runs=${RUNS:-default}, scales=${SCALES:-default})" >&2
echo ">>> Output: $OUT" >&2

"$BIN_DIR/reqmd-bench-run" \
  -src spec/ \
  -gen "$BIN_DIR/reqmd-bench-gen" \
  -reqmd "$BIN_DIR/reqmd" \
  -out "$OUT" \
  -work "$WORK" \
  ${RUN_ARGS[@]+"${RUN_ARGS[@]}"} \
  ${AB_ARGS[@]+"${AB_ARGS[@]}"} \
  $EXTRA_ARGS \
  > /dev/null   # bench-run also prints JSON to stdout; we have it in $OUT


echo "" >&2
echo "========================================" >&2
echo " Benchmark complete." >&2
echo " Results saved to: $OUT" >&2
echo "========================================" >&2
echo "" >&2

# --- print a human-readable summary from the JSON ---
if command -v jq &>/dev/null; then
  echo ">>> Summary (from jq):" >&2
  echo "" >&2

  # Hardware
  echo "Hardware:" >&2
  jq -r '.hardware | "  CPU: \(.cpu_model // "unknown")", "  Cores: \(.num_cpu)", "  OS: \(.os)/\(.arch)", "  Go: \(.go_version)", "  Kernel: \(.kernel // "n/a")"' "$OUT" >&2
  echo "" >&2

  # Baseline
  if jq -e '.baseline[0]' "$OUT" >/dev/null 2>&1; then
    echo "Baseline (real spec tree):" >&2
    printf "  %-36s %10s %10s %6s\n" "Command" "Wall(ms)" "Peak(MB)" "Exit" >&2
    jq -r '.baseline[] | "  \(.command)\(if .binary then " ["+.binary+"]" else "" end)\t\(.wall_ms)\t\(.peak_rss_kb/1024|floor)\t\(.exit_code)"' "$OUT" | \
      awk -F'\t' '{printf "  %-36s %10s %10s %6s\n", $1, $2, $3, $4}' >&2
    echo "" >&2
  fi

  # Scaling
  if jq -e '.scaling[0]' "$OUT" >/dev/null 2>&1; then
    echo "Scaling (synthetic corpora, median of $RUNS runs):" >&2
    printf "  %-14s %-36s %10s %10s %12s %6s\n" "Scale" "Command" "Wall(ms)" "Peak(MB)" "Reqs/sec" "Exit" >&2
    jq -r '.scaling[] | "  \(.scale)\t\(.command)\(if .binary then " ["+.binary+"]" else "" end)\t\(.wall_ms)\t\(.peak_rss_kb/1024|floor)\t\((.total_reqs/(.wall_ms/1000))|floor)\t\(.exit_code)"' "$OUT" | \
      awk -F'\t' '{printf "  %-14s %-36s %10s %10s %12s %6s\n", $1, $2, $3, $4, $5, $6}' >&2
    echo "" >&2
  fi

  # A/B deltas: negative wall/RSS delta means the new binary is better.
  if jq -e '.summary[0]' "$OUT" >/dev/null 2>&1; then
    echo "A/B deltas (old vs new, negative = new is better):" >&2
    printf "  %-14s %-22s %12s %9s %12s %9s %11s %11s\n" "Scale" "Command" "Wall old(ms)" "dWall%" "RSS old(MB)" "dRSS%" "Req/s old" "Req/s new" >&2
    jq -r '.summary[] | "  \(.scale)\t\(.command)\t\(.wall_old_ms)\t\(.wall_delta_pct)\t\(.rss_old_kb/1024|floor)\t\(.rss_delta_pct)\t\(.reqs_per_sec_old)\t\(.reqs_per_sec_new)"' "$OUT" | \
      awk -F'\t' '{printf "  %-14s %-22s %12s %9s %12s %9s %11s %11s\n", $1, $2, $3, $4, $5, $6, $7, $8}' >&2
    echo "" >&2
  fi

  if jq -e '.parity[0]' "$OUT" >/dev/null 2>&1; then
    echo "Output parity (old vs new):" >&2
    jq -r '.parity[] | "  \(.command)\t\(if (.exit_old == .exit_new and .stdout_equal and (.files_equal != false)) then "PASS" else "FAIL " + (.diff_hint // "") end)"' "$OUT" | \
      awk -F'\t' '{printf "  %-16s %s\n", $1, $2}' >&2
    echo "" >&2
  fi

  dur=$(jq -r '(.duration_s*10|floor)/10' "$OUT")
  echo "Total benchmark duration: ${dur}s" >&2
else
  echo "(Install jq for a formatted summary. Raw JSON is in $OUT)" >&2
fi