# S4 Silver remote aggregation qualification

## Scope and build

The implementation lives in leanVM-gpu on `codex/silver-remote-s4` at `f6ddf37e27a7e1c235a0b3671c346d49cb401fad`. See `gpu/silver/README.md` in that checkout for the wire contract and deployment commands. The extension is experimental. This repository keeps the [P0 lock](../../pkg/research/public8288/profile.json), [S3 service pin](../../pkg/core/public8288/s3-service.txt), SDK022 and the old 8288 route unchanged.

The adapter targets [pq-silver 1fcd5ca37](https://github.com/gattaca-com/pq-silver/tree/1fcd5ca3720abe8e391fe225ebe7e0d35aea96d8), shimvm bc6b5ac4 and leanVM bf2fbc09. The installer checked the source hashes and upstream lock. Linux cross-compilation used the Silver lab's local dependency mirrors and replay fixtures. A Linux VM connected through an SSH-forwarded Unix socket to an mTLS sidecar on the Mac. The second certificate carried EL v6 work. The coordinator loaded v6, v7 and Silver v9 with one shared Metal slot and six threads per Silver worker.

| Artifact | SHA256 |
| --- | --- |
| Coordinator with standby | `3df17113580d3ba3d094a3f32ac33f37ed4649e684b5f63ed2723d6992136bba` |
| Sidecar | `de968110313623fb65734b74c51025480cfaed2d13732658f6edec96c7bfcf32` |
| Metal XMSS worker | `96886517d3d06920b9fda62ba9d8a72edfdc4f5d2bc25be33308108dbc00541f` |
| Adapted Silver | `e52e0ddba5d535812bdde23a7e9d1cb1f22abe7cd4cb69aad8745610672c6117` |
| Stock peer | `b19af0802ec1dcb61f4e5b64f80d15965d8260f77af5b17d6f9fca1bec890ca8` |
| Replay binary | `8aaa3254ca8c30311b7c4821397f073599bb22d43b9d6132e996eda1ddd1004c` |
| Second genesis SSZ | `a8e5506f33a1a8f51b7be86188163d501f66f7e207c487593829a0d12edcd440` |

## Review and fault tests

The local worker used per-operation timeouts. The revision 3 adapter captures Silver's merge deadline before decoding. A single monotonic budget covers connection, encoding, upload, a possible reconnect and local verification. The server takes the earlier relative or absolute cutoff. Clocks must be synchronized. Each connection keeps eight proofs. A referenced proof still has to verify against the submitted child claims. Silver independently verifies the exact sorted and distinct key-message pairs before accepting the result.

Release tests passed for the coordinator (26), sidecar (2) and standalone adapter (2). Clippy passed with warnings denied. The CPU and Metal recursive fixture proofs matched. The two-certificate Metal integration rejected wrong profiles, a wrong binary hash, cross-stream references and mismatched child claims. A stopped EL prover held the only GPU slot while a queued Silver request expired. Subsequent requests from both tenants succeeded. The EL FIN3 selection and cancellation regression suite passed.

## Live network

The second private genesis used 192 fresh validators with 0x02 credentials, three geth instances, one proving Silver node, two unmodified Silver peers and one stock VC. Signing directories are local and separate from previous networks. Slot 1 had no attestations. For every slot from 2 through 22, all three beacon APIs reported the same canonical root and matching proof bytes with optimistic execution disabled. Both peers logged a successful proof verdict and Gossip import. All 21 proof hashes matched service outputs. Eight corresponding calls used GPU trees. Small leaves can complete below the Metal threshold. The three nodes ended at head 22 with sync distance zero and EL online.

The first worker termination exposed three refused merges during cold replacement. The coordinator restarted with a warm standby between slots 12 and 13. The adapter reconnected without a node or VC restart. Slots 15 through 22 used proofs from the final service. Forty v6 aggregate calls completed with independent verification during the mixed workload. The two worker kills below occurred between requests. Server timings include queue and worker time, excluding client verification.

| Slot | Observation | Proof SHA256 |
| --- | --- | --- |
| 16 | First failover, 57 ms | `fe5d68921984f1fc891ae8652d538acdb9af228eef756f383c8a8cbda54653d2` |
| 20 | Second failover, 69 ms | `f95aeeb2a78b656427e72fa0042ff6f4cd0fe7f272535f97a196857bcb9d25b0` |
| 22 | Incremental merge, two GPU trees | `85a32c97c9c8330f3bc0a9973381b0cd06cd969f52c65b4af1de5d52f32504eb` |

The slot 22 root was `0xff491c6a4059ad513619e71e1d4a49f729f3981048edd4e9a4a267111d4da18e`. The local audit ledger SHA256 is `dec2a13341bb6cfd85c7e6ff820144a56d9568ebf6d57ddd3b554c65cfaaae01`.

## Coverage at the duty boundary

Each run used the early-tight distribution, two Silver cores and the unchanged 7200 ms read. Counts below come from all five ProofRead events. The replay console's last line describes only the final slot.

| Transport and Silver strategy | Votes per slot | Successful merges | Child references | GPU trees |
| --- | --- | ---: | ---: | ---: |
| Remote, predict-merge-time | 1497, 1500, 1500, 1500, 1500 | 58 | 53 | 126 |
| Remote, predict-distribution | 1500, 1500, 1500, 1500, 1500 | 77 | 72 | 183 |
| Local port, predict-merge-time | 1498, 1500, 1500, 1500, 1500 | 61 | n/a | 135 |

All three comparison runs completed without a rejected merge. In the default remote run, votes 1497 through 1499 arrived after Silver dispatched the first slot's final merge. The planner issued no later request for that target. The distribution strategy covered those votes at the cost of more merges. Keep the default unchanged pending longer trials across arrival patterns. The test does not establish sustained finality, a WAN latency bound, CUDA parity or production capacity.
