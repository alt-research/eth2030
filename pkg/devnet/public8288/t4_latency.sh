#!/usr/bin/env bash
# Isolated v6 CPU tuning. Run beside the prepared candidate and a fresh results directory.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
home=$(cd "${1:?expected candidate build directory}" && pwd)
out=${2:?expected new results directory}
mkdir "$out"
export RAYON_NUM_THREADS=3
exec 9>"$home/.t4-matrix.lock"
flock -n 9 || { echo "T4 service or calibration already active" >&2; exit 1; }

run() {
    local key=$1
    shift
    echo "$(date -u +%FT%TZ) $key"
    timeout --kill-after=15 250 python3 -Bu "$here/t4_matrix.py" "$home" "$out/$key.json" \
        --layout el --resident --sizes 4096 "$@" > "$out/$key.log" 2>&1 || {
        tail -15 "$out/$key.log" >&2
        return 1
    }
    tail -4 "$out/$key.log"
}

grid=$(cd "$here" && python3 -B -c 'from t4_latency import TRIALS; print(*TRIALS)')
for key in $grid; do
    IFS=- read -r affinity checks threads lanes rounds <<< "$key"
    run "$key" --candidate "$affinity" --checks "$checks" --threads "$threads" --lanes "$lanes" --rounds "$rounds"
done
python3 -B "$here/t4_latency.py" "$out" > "$out/selected.json"
exec 9>&-
run verified --calibrated-4096 --registered --tune-from "$out" --rounds 6
echo complete
