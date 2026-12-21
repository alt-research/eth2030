#!/usr/bin/env bash
set -euo pipefail
repo="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)"
artifact_dir="${1:?usage: qualify.sh EVIDENCE_DIRECTORY}"
mkdir -p "$artifact_dir"
artifact_dir="$(cd -- "$artifact_dir" && pwd)"
crate="$repo/pkg/research/dependency8288"
target_dir="${CARGO_TARGET_DIR:-$crate/target}"
mkdir -p "$target_dir"
target_dir="$(cd -- "$target_dir" && pwd)"
export CARGO_TARGET_DIR="$target_dir"
export CARGO_BUILD_JOBS="${CARGO_BUILD_JOBS:-2}"

cargo fmt --manifest-path "$crate/Cargo.toml" --all -- --check
cargo test --release --locked --manifest-path "$crate/Cargo.toml"
cargo build --release --locked --manifest-path "$crate/Cargo.toml"
worker="$target_dir/release/eth2030-dependency8288-worker"
"$worker" --qualify "$artifact_dir"
export DEPENDENCY8288_WORKER="$worker"
export DEPENDENCY8288_FIXTURES="$artifact_dir"
export DEPENDENCY8288_OFFLINE_SIGNER="$target_dir/release/dependency8288-offline-signer"
test -x "$DEPENDENCY8288_OFFLINE_SIGNER"
go -C "$repo/pkg" test -v -p=1 -count=1 -tags dependency8288_native ./core/dependency8288 ./core/execution ./core/block ./core/framewallet ./node/backend ./node ./txpool ./cmd/dependency8288-aggregator ./cmd/dependency8288-devnet ./cmd/eth2030
go -C "$repo/pkg" test -race -count=1 ./core/dependency8288 ./core/framewallet ./txpool ./cmd/dependency8288-devnet
