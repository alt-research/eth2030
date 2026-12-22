#!/usr/bin/env bash
# Run on the GPU host. The matrix and the independent verifier need no SSH tunnel.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
home=$(cd "${1:?expected T4 build directory}" && pwd)
out=${2:?expected a new results directory}
mode=${3:-all}
export RAYON_NUM_THREADS=3
exec 9>"$home/.t4-matrix.lock"
flock -n 9 || { echo "T4 calibration already active" >&2; exit 1; }
case "$mode" in
    all|calibrate|verify) ;;
    *) echo "expected all, calibrate or verify" >&2; exit 1 ;;
esac

run() {
    local key=$1
    shift
    echo "$(date -u +%FT%TZ) $key"
    timeout --kill-after=15 480 python3 -Bu "$here/t4_matrix.py" "$home" "$out/$key.json" "$@" \
        >"$out/$key.log" 2>&1 || { tail -20 "$out/$key.log" >&2; return 1; }
    tail -4 "$out/$key.log"
}

if [[ $mode != verify ]]; then
    mkdir "$out"
    for layout in mixed el; do
        for lanes in 1 2; do
            run "$layout-$lanes-auto-6-3" --layout "$layout" --lanes "$lanes"
        done
    done
    run el-2-auto-7-1 --layout el --lanes 2 --profile 7 --rounds 1
fi
if [[ $mode != calibrate ]]; then
    for layout in mixed el; do
        for size in 1024 4096; do
            rounds=3
            if [[ $size == 1024 ]]; then rounds=6; fi
            key=$layout-resident-$size
            [[ ! -e "$out/$key.json" && ! -e "$out/$key.log" ]] || { echo "$key already exists" >&2; exit 1; }
            run "$key" --layout "$layout" --resident --tune-from "$out" --sizes "$size" --rounds "$rounds"
        done
    done
    # Registered coordinators take shared access to this host and an
    # exclusive lock on their own device through the launcher.
    exec 9>&-
    [[ ! -e "$out/registered.json" && ! -e "$out/registered.log" ]] || exit 1
    run registered --layout mixed --resident --tune-from "$out" --registered --sizes 1024 --rounds 3
fi
echo complete
