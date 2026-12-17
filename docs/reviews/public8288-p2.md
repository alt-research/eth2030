# Public 8288 P2 execution qualification · 17 December 2026

Implementation `20d77dc5b6ba5350c45a4b04a72686d2804b8d4c` on
`codex/8288-public-p0` uses the [P0 protocol](../designs/eip8288-public-p0.md),
[unchanged pin](../../pkg/research/public8288/profile.json) and
[P1 prover route](public8288-p1.md). P0 describes an experimental eth2030
lineage. Its 90-byte format and extended HASCLAIM remain project choices.
The original offline vector lock and fixture bytes are unchanged.

## Local startup

The [example genesis](../../pkg/research/public8288/genesis.json) has no
funded test wallets. Chain and network ID 8288002 are local test choices.
The genesis block hash is
`0x129efa49ce85590b5f37906b3e60c95167fff760c084123e79ac09b1758d5158`.
The genesis file SHA-256 is
`a63d915d60343c2cb41727e176436414660ea7cc572dfcef46171af5a75ca998`.
Its extraData is the ASCII profile name. The cross-client corpus uses
chain ID 8288001 and a separate disposable allocation. Rebuild and sign
for the chosen chain. Keep all fixture keys away from funds.

From pkg, set LEANPQ_PACKAGE to the pinned Ethereum.LeanPq 0.23.0-beta.3
archive, SIDECAR_SOCKET to the local Revision 3 socket and REGION_HEX to
the 32-byte region in the Sidecar configuration. The example assumes
Metal and generation 1. Use a fresh persistent P0_DATA directory.

```sh
go build -mod=readonly -o /tmp/eth2030-p2 ./cmd/eth2030
/tmp/eth2030-p2 --datadir "$P0_DATA" --networkid 8288002 \
  --override.genesis research/public8288/genesis.json \
  --experimental.public8288 --public8288.package "$LEANPQ_PACKAGE" \
  --public8288.socket "$SIDECAR_SOCKET" --public8288.backend metal \
  --public8288.region "$REGION_HEX" --public8288.generation 1 \
  --maxpeers 0 --discovery.v4=false --discovery.v5=false
```

The binary built locally on Darwin arm64 had SHA-256
`bb7ca24f8a1ae2eead646645316dddcc42a8c911442888e412c660978b4e2319`.
The example failed startup without the experiment flag. With it, a fresh
node started and shut down cleanly even with an offline socket. Startup
requires the pinned local verifier. Proving needs a reachable Sidecar for
GPU work and recursive selection. Small direct jobs use the P1 CPU route.
The node rejects mixed SDK022 worker flags and incompatible genesis rules.
The shared genesis schema retains the historical P256 slot. Under P0 only
0x81a1 and 0x81a3 are protocol verifiers. 0x81a2 follows contract rules.

## Submission and import

- Use `types.NewPublic8288Transaction` for complete seven-field transactions.
  Set proof lengths before hashing. Replace only inline proof bytes after
  signing. Encode the final transactions with their full witnesses.
- `dependency8288.EncodePublicWrapper` orders transactions by ID and derives
  the sorted union. Provide signatures in resolved entry order for mode 0
  or a single proof for mode 1. Submit the hex-encoded RLP as the sole
  DATA argument to `eth_sendDependencyWrapper8288`. The result lists
  transaction IDs. Raw submission of detached Mode 5 frames fails.
- The P0 RPC budget is 2 MiB per decoded wrapper. The pool accepts full
  non-blob bodies, at most 16 distinct dependencies and up to 256
  transactions per wrapper. Normal nonce, payer, balance and prefix rules
  still apply. A valid cryptographic fixture containing consecutive nonces
  from one sender is not automatically eligible for simultaneous admission.
- The pool journals original wires and active IDs in `public8288-v6.json`.
  Startup verifies them again. Background preparation coalesces admissions
  and runs outside the pool mutex. Builder selection uses verified origins
  and rechecks the final proof. Import reconstructs both header fields and
  verifies the exact statement locally. Full inline proofs execute in the
  EVM. Claim visibility is transaction-local and does not grant approval.
- No SDK022 journal migration, signer invocation or key-history rewrite is
  part of startup. Private dep5/1 and historical block-proof transport stay
  disabled for this genesis. No public P2P capability is assigned here.

## Reproduction and observed results

Use the pinned leanVM-gpu checkout at
`b4af241c23980a750c070fe83d82e52008378442` as LEANVM_GPU. The replay
starts temporary Metal workers, a loopback mTLS coordinator and Sidecar.
Run from pkg.

```sh
python3 research/public8288/replay_p2.py "$LEANPQ_PACKAGE" "$LEANVM_GPU"
python3 core/public8288/replay.py "$LEANPQ_PACKAGE" "$LEANVM_GPU"
cargo test --locked --offline --manifest-path research/public8288/Cargo.toml
go test -mod=readonly -count=1 ./core/{types,dependency8288,public8288,config,chain,execution,vm,block,proof12714,pq8288} \
  ./txpool ./txpool/journal ./node ./node/backend ./cmd/eth2030 \
  ./rpc/ethapi ./eth ./engine/... ./research/public8288
```

| Check | Observed |
| --- | --- |
| Transaction reader | All 7 positive cases reproduced H40, H32, IDs, complete trie bytes, resolved dependencies and charges. All 19 malformed inputs rejected. Both wrapper hashes matched P0 |
| EVM | Length-aware HASCLAIM, invalid-length gas, expansion, upper word, literal zero, isolation, generic 40-byte message, secp default authorization, ECDSA-disabled delegation and next-frame execution passed |
| Pool and Metal | Prepared 16 records and reused the snapshot without re-upload. The 17th account restored 16 prior records and the exact 3-transaction selection verified. Detached raw admissions failed |
| Mixed execution | A test account required both the inline and declaration claims before APPROVE. The builder pruned a 16-claim aggregate from a reloaded journal to the two selected claims without direct material. Mode 5 consumed 6000 execution gas. Replay matched the state root. A modified inline witness failed |
| Payload | All 12 P0 classifications passed at the local proof boundary including v7, superset, changed proof with updated hash, both header mismatches, offline verifier, empty, missing and oversized cases |
| Node | The real HTTP JSON-RPC handler admitted a mixed direct wrapper. Restart recovered it, local building and chain insertion succeeded, fork choice advanced, and a second restart recovered the exact head, transaction ID and proof availability |
| Regression | Both race-enabled P2 tests and all five P1 Metal tests passed. Both independent Rust tests passed. Go build and tagged go vet passed |

The untagged Go run passed 5128 top-level tests with 53 skips and no
failures. The empty go-ethereum submodule accounted for 47 skips. Running
the compiled VM test binary from a temporary directory with testdata
linked to the module-pinned go-ethereum v1.17.10 passed all 49 TestJson
cases, including those 47. Six environment-dependent cases remain skipped
(three Kurtosis genesis tests, two native diagnostics and Track4LiveDevnet).

## Remaining launch gates

This is a local EL qualification. It does not establish multi-client
EL/CL agreement, public gossip and history sync, reorg recovery across
peers, WAN latency, CUDA performance, sustainable proposer deadlines or
finality. The SDK022 native-tag service suite was not rerun. Existing
untagged legacy tests passed. Keep default network selection unchanged.
