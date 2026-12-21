# Official verification of retained GPU proofs

These tools audit the actual public SDK022 CUDA artifacts used in our private devnet work. They change no node, signing state, consensus rule, verifier or prover implementation. The committed `testdata` includes the original proofs and public signature witnesses. Generated projections and logs belong in a new external output directory.

Use the official `py-lean-pq==0.22.0` package, CPython 3.12, proof protocol 5. The proof API accepts exact `(public_key, message)` claims, not an arbitrary attached signature's bytes. Its verifier includes the deferred bytecode check. The Rust driver links only unmodified official SDK revision `9d84a9bf3f07f812c6ad7b7126787defa8db61f4`.

Run the structural/tamper regressions without installing the crypto package:

```sh
python3 -m unittest discover -s tools/pq8288-audit -p 'test_*.py' -v
python3 -O -m unittest discover -s tools/pq8288-audit -p 'test_*.py' -v
```

Inside an isolated environment with the official package installed, construct one actual proof chain:

```sh
python tools/pq8288-audit/official_proof_chain.py \
  --request tools/pq8288-audit/testdata/latest-gpu-request.json \
  --response tools/pq8288-audit/testdata/latest-gpu-response.json \
  --expected-source-proof-sha256 b78f48a6d940af4e4347eebc39640e9a77f074605768c700a69fdc353bddb182 \
  --output /tmp/eth2030-latest-gpu-proof-chain
```

This verifies all raw signatures, imports the original GPU proof, creates and checks 16 single-claim projections, merges them back to the full statement and checks the negative controls. It never replaces the source proof. Verify the saved proofs again without proving:

```sh
python tools/pq8288-audit/official_proof_chain.py \
  --verify-only /tmp/eth2030-latest-gpu-proof-chain \
  --expected-source-proof-sha256 b78f48a6d940af4e4347eebc39640e9a77f074605768c700a69fdc353bddb182
```

Repeat with `canonical-parent-request.json`/`canonical-parent-response.json` and source SHA-256 `2fa0a27aad6242ff0a7756de81cbea5dba9b90e97ad9757abc4bb165ed3542d1`. For `canonical-incremental-request.json`/`canonical-incremental-response.json`, also pass `--additional-signatures tools/pq8288-audit/testdata/canonical-all-original-witnesses.json` and source SHA-256 `fc27e723f6c4aeb20a50e0e463137af9b99cd8b0c48d6c7bc7719d2c787e37bf`. Use separate fresh output directories. The additional witnesses include an independently checked inline PROOF signature outside the aggregate's claim set.

For low-level guest refusal tests, build and run the independent Rust driver:

```sh
cargo build --locked --release --manifest-path tools/pq8288-audit/native/Cargo.toml
tools/pq8288-audit/native/target/release/eth2030-official-witness-audit \
  tools/pq8288-audit/testdata/latest-gpu-request.json \
  tools/pq8288-audit/testdata/latest-gpu-response.json \
  /tmp/eth2030-low-level-witness-audit
```

The driver verifies a healthy positive before and after 16 one-at-a-time signature corruptions. It passes the bad witnesses directly to the official low-level aggregation API and requires `ProvingFailed`, rather than treating a host shape check or process outage as a cryptographic negative. Run the parent dataset similarly. For the incremental proof use `canonical-output-witness-cover.json` as the raw input: it assembles its 16 real output witnesses from retained originals for this fault-injection test; it does not claim to be the original recursive service request.

`check_private_context.py` uses the existing independent private-Frame decoder, a retained block context and the Rust report to cross-check actual transactions, inline signature bytes, Keccak proof/header commitments and exact dependency digests. Its operator dependencies are the matching EL repository's existing devnet Python environment. Crypto verdicts remain the official SDK's. This is historical context verification, not a new live network run.

`gpu_input_controls.py` is an optional test against a separately owned loopback CUDA service and public fixtures only. It requires the pinned CUDA worker readiness, checks bad raw inputs before a cached proof can be returned, and verifies healthy outputs with the official package. HTTP refusal is producer-policy evidence; it is not itself a cryptographic invalidity theorem. Do not point this audit at production signers or reset any node history.

The complete executed evidence and limits are in the accompanying review report. A valid proof for a key/message does not authenticate a different attached signature byte string, prove which device executed the prover, or prove unique witness provenance. To authenticate particular signature bytes, verify those bytes directly; a proof-only commitment to them would require an additional constrained public statement and a corresponding protocol/VK decision.
