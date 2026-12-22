# RC3 persistent transaction sender qualification

## Scope and pins

The [client guide](../../operations/public8288-rc3-sender.en.md) covers a standalone add-on. The existing release tags and default client paths are unchanged.

| Input | Identity |
| --- | --- |
| EL runtime | `public8288-v6-20261222-rc3` at `cfdf6b87b02db566d089439c00c1a5733a4f7101` |
| Deployment tag | `public8288-v6-20261222-rc3-ops` at `dadc1c5353d49553ab763a08cb68bfe6a357dc70` |
| Upstream master checked on 2026-12-22 UTC | `f739798f3840704a56b9e2f5f1e7c72454c522a3` |
| Shared pkg tree before adding Sender | `1df1d0bd2caf88b10f28385a577923ff87a436ca` |
| Sender source | `d961a407db79579e3fc88b5e7945e5dfa85a1a6f` |
| Tested Linux amd64 sender SHA-256 | `44ede5cbadef9e2284afd2cf0eaaa127e4442ddb451a6b615eaae10c4bbabcff` |
| Lighthouse | `61e72a585211ebd75ed4d1596380ffa41f8412e9` |
| Revision 3 coordinator | `020d0412c51e32bd374d0659f29e8b89d0728979` |
| GPU worker | `2554692b7a5804e6b3c32a7a69dcd0b0398972b9`, two Tesla P40 cards |

The test used an isolated operator allocation, the operator helper from `2d183e2e` with separate unit names and a loopback BN listener, two ELs, two BNs, two VCs with disjoint validator sets, four paired Sidecars and two mTLS coordinator lanes. A fresh Sender vault supplied sixteen funded wallets to the ceremony. No previously commissioned chain, old transaction keys or VC databases were reused. The P40 worker uses a different approved build from the RC3 T4 deployment. This validates functional interoperability. It does not qualify the T4 hashes, public reachability, latency targets or sustained load.

## Live results

The [sanitized chain record](chain.json) contains the manifest and binary digests, each wrapper and proof digest, transaction IDs, matching Builder, receipt block hashes, nonces and finalized checkpoints. All 144 transaction IDs were unique. Every transaction had status 1 and equal receipts, canonical block hashes and membership on both ELs at the post-run recheck. All nine proofs matched Builder log digests at the inclusion heights. Both worker CUDA counters advanced. Each remote job uploaded 16 inputs with four trees and reported `small_cpu=false`.

| Build | Nonces per wallet | EL blocks | Alpha PIP3 signing and proving | Beta LIV3 signing and proving |
| --- | --- | --- | --- | --- |
| Initial integration | 0–2 | 9, 12, 28 | 10422, 3547 ms | 7176 ms |
| Explicit block membership | 3–5 | 54, 57, 62 | 7100, 3541 ms | 7129 ms |
| Delivered build with read backoff | 6–8 | 81, 84, 89 | 7166, 3619 ms | 6993 ms |

Each round killed only the beta sender after RPC acknowledgement. A new send was refused. Receipt-only resume used the persisted IDs and succeeded without re-signing or rebroadcast. The final preflight reported nonce 9 for all 16 wallets. The three builds opened the same vault. The first two builds account for 96 transactions and the final binary accounts for 48.

A separate burst of historical RPC queries hit HTTP 429. Pacing the independent audit completed the comparison. The shipped sender backs off on throttled reads only. Ambiguous submissions stay pending. Cold signing and proof verification are included in the table. Eight seconds is a minimum interval, with no fixed throughput guarantee.

Both BNs agreed on every sampled finalized root from epoch 4 through 12. They returned the same finalized beacon block at slot 96. Its signed bid referenced EL parent 95. Following the execution parent hashes from that block reached all nine transaction blocks, including block 89. The isolated operator stop produced a history checkpoint. The temporary nodes, Sidecars, coordinators and test tunnels were stopped. The chain, wallet and validator records remain on the client host.

## Local checks

Go 1.26.8 builds passed on Darwin and for Linux amd64. Overlaying just the new sender package onto a clean tagged RC3 source archive reproduced the exact Linux executable. The guide's Bash blocks passed a syntax check. The existing public devnet Python suite passed 183 tests.

Run from `pkg` with the pinned native package supplied. The native tests require that variable and skip when it is absent.

```bash
export P0_SENDER_NUPKG="$BUILD/n.nupkg"
go vet -mod=readonly ./devnet/public8288/sender
go test -race -count=1 -mod=readonly ./devnet/public8288/sender
go test -count=1 -mod=readonly ./devnet/public8288/... ./core/public8288 ./core/dependency8288 ./research/public8288
(cd devnet/public8288 && python3 -B -m unittest discover)
```

All eight sender tests passed under the race detector, including real native import, signatures, small aggregate verification and proof tampering. Other cases cover lock exclusion, encrypted state integrity, fee and nonce checks, foreign manifests, wrong wallet code, partial and inconsistent receipts, orphan and missing transactions, exact-byte rebroadcast and rate limiting.

## Sender 1 distribution

Use the [standalone prerelease](https://github.com/alt-research/eth2030/releases/tag/public8288-v6-20261222-rc3-sender.1) and the [GCP T4 quick start](../../operations/public8288-rc3-sender.en.md#gcp-t4-quick-start). The archive is `public8288-v6-20261222-rc3-sender.1-linux-amd64.tar.gz` with SHA-256 `3d1d3b6d90f6b4ab0e71af92af189b375c1dab2f927915522f2b71466ae9e239`. It includes the qualified executable, sender sources, license files, a guide link and an internal checksum inventory. The native package, GPU runtime and operator data stay outside this archive.

The release build reproduced the exact executable above. All eight race-enabled tests passed with the pinned native package. The staged archive passed the guide's checksum, installation, help and fresh 16-wallet provisioning steps under a separate Linux amd64 home. This installation check did not restart either node or modify an existing allocation. The independent operator procedure is pinned to `2d183e2e78c79a04a8e5e53a127b57b47592df4b` from [PR 221](https://github.com/alt-research/eth2030/pull/221).
