#!/usr/bin/env bash
# Run on native Linux arm64 Docker or an arm64 Docker VM. No signing data required.
set -euo pipefail
umask 077
out=${1:?supply a new output directory}
mkdir "$out"
out=$(cd "$out" && pwd)
source_rev=cdc57cb556ea12251971d2a222376ba993d84c96
image=golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa
git init -q "$out/source"
(
  cd "$out/source"
  git remote add origin https://github.com/ethereum/go-ethereum.git
  git fetch --depth=1 --no-tags origin "$source_rev"
  git checkout --detach "$source_rev"
  git fetch --deepen=300 --no-tags origin "$source_rev" refs/tags/v1.17.11:refs/tags/v1.17.11
  test "$(git rev-parse 'v1.17.11^{}')" = 8f1cb1550562e2066276b9b815af025758e03926
  test "$(git describe --tags --long --abbrev=7)" = v1.17.11-88-gcdc57cb
  test -z "$(git status --porcelain)"
)
if [[ -n ${GETH_CPUSET:-} ]]; then
  set -- --cpuset-cpus "$GETH_CPUSET"
else
  set --
fi
cid=$(docker run --platform linux/arm64 "$@" -d "$image" sleep 7200)
trap 'docker stop "$cid" >/dev/null && docker rm "$cid" >/dev/null' EXIT
docker cp "$out/source/." "$cid:/go-ethereum"
docker exec -i -w /go-ethereum "$cid" sh -es >"$out/build.log" 2>&1 <<'BUILD'
apk add --no-cache gcc=15.2.0-r9 musl-dev=1.2.6-r7 linux-headers=7.2.1-r0 git=2.56.1-r0
apk list --installed | sort
git config --global --add safe.directory /go-ethereum
git config --global --add safe.directory /context
test -z "$(git status --porcelain)"
go version
go mod download
go mod verify
echo 'c0d7e1e8dfc3eddf3c744a8db8293ce678456e2bbfa0ca493737a7111c2cc0fe  .dockerignore' | sha256sum -c -
# Mirror this revision's Docker context while retaining Git metadata.
mkdir /context
tar cf - --exclude='*_test.go' --exclude=build/_workspace --exclude=build/_bin --exclude=tests/testdata . | tar xf - -C /context
git ls-files '*_test.go' tests/testdata | sort >/expected
test "$(wc -l </expected)" -eq 496
git -C /context ls-files -d | sort >/excluded
cmp /expected /excluded
for tree in /go-ethereum /context; do
  cd "$tree"
  git rev-parse HEAD
  go run build/ci.go install -static ./cmd/geth
  go version -m build/bin/geth
  build/bin/geth version
done
test -z "$(git -C /go-ethereum status --porcelain)"
go version -m /go-ethereum/build/bin/geth | grep -Fx "$(printf '\tbuild\tvcs.modified=false')"
go version -m /context/build/bin/geth | grep -Fx "$(printf '\tbuild\tvcs.modified=true')"
BUILD
docker cp "$cid:/go-ethereum/build/bin/geth" "$out/geth-clean"
docker cp "$cid:/context/build/bin/geth" "$out/geth-rc2"
cd "$out"
cat >SHA256SUMS <<'HASHES'
d4524a5460fc09252488137a9e67a57b17c18c1f6a23795a3b3d62a5bf969c6f  geth-clean
e6f43956d87bcb867542acb9f14b46537bd8a9656b73adac0f3663b93b60e89c  geth-rc2
HASHES
sha256sum -c SHA256SUMS
