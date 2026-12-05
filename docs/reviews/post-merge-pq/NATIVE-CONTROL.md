# Reproduce the additional native EL/PQ CL control

This control uses the selected PQ consensus schedule and ordinary Engine
payloads. It does not activate PROOF, aggregation, keyed nonce or ASSERT.
Two native ETH2030 ELs are paired with two Lighthouse BN/VC pairs and 128
public fixture validators. This is cross-layer acceptance, not independent-EL
or official scale qualification. The stock geth three-transport comparison
remains separately recorded in the CL repository.

Build a clean committed native EL for the Docker daemon's architecture:

```sh
source_revision=$(git rev-parse HEAD)
stage=$(mktemp -d)
env -u GOROOT GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go -C pkg build   -tags goethkzg -ldflags "-X main.commit=$source_revision"   -o "$stage/eth2030" ./cmd/eth2030
cp pkg/devnet/kurtosis/qualification/Dockerfile.pq-native-control "$stage/Dockerfile"
docker build --build-arg SOURCE_REVISION="$source_revision"   -t eth2030:pq-pair-control "$stage"
docker run --rm eth2030:pq-pair-control --version
kurtosis run --resource-check=false --enclave pq-native-el-control   github.com/ethpandaops/ethereum-package@85627e652359da1fb019c4a71861c4b5eb2a3bb6   --args-file pkg/devnet/kurtosis/qualification/pq-devnet-2-native-control.yaml
```

Use GOARCH=amd64 for an x86 Docker daemon. The CL image must contain the
consolidated transport selector and startup scheduler fix. The recorded control
uses clean CL source 836134f7d2ab52f5cc952cbb0ad83a3436983569 and image
sha256:7924342295dd69aab2b5ad190e0065ca804f51f6db788d342d102dfa6632526e.

The private container fixture explicitly passes the existing
--rpc.allow-insecure flag because the package requests admin/debug RPC on its
isolated network. Production RPC defaults are unchanged. Discovery flags are
accepted and connected to authenticated UDP listeners; they are not filtered
by a compatibility wrapper. The package's generated genesis is consumed
unchanged. The receipt retains the actual consensus schedule, validator root,
node images and arguments. The raw generated EL genesis file was not archived
before enclave cleanup; no raw-file digest is claimed.

The local VM has four CPUs and 10 GiB; orchestration's aggregate resource
reservation check is disabled for this bounded control. No performance or
65,536-validator/182-node claim is inferred. Success requires two nonoptimistic
heads at or beyond slot 32 and the same finalized checkpoint at epoch 2 or later.
