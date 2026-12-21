# P0 paired capacity and GPU service parity

## Builder scope

Regenerate both tenants' plans with the current checkout and unset `S3_PAIR_LOW_CAPACITY`. Do not reuse a live RC1 plan with the new runner. Historical RC1 evidence still requires both original caps and an exact plan digest. The explicit low-capacity flag remains available for isolated controls. No activation, transaction format, guest, SDK, signer or chain database changed.

The normal ceiling is five **work units**. Gas, economics, deadline and verified subtree coverage still constrain each selection. A near miss (at least 1.7 s and five sixths of the available budget), a timeout or a primary route failure reduces only that Builder to two units for up to 90 s. A worker recovery probe still permits only exact local hits. Three timely primary GPU pair completions can end the reduction after 12 s. Each must take less than 1.7 s and at most two thirds of its budget. Cache, secondary handoff and CPU hits cannot establish recovery. Unconfirmed work never authorizes a retry.

The synthetic replay used four due groups, 3,444,747 gas and 2,789 ms remaining. The actual RC1 block 44 included 32 transactions. The planner test selected 64 at normal capacity, 32 under pressure and 64 after recovery. No production delay or finality result is inferred from that replay.

## Measured service path

The [matrix](p0-gpu-compare.json) records three rounds on the same signed input prefixes. Each route used the pinned `020d0412c` leanVM-gpu coordinator, a Linux Revision 3 sidecar with disposable mTLS identities, and the registered CUDA profile worker. Live process hashes matched the bundle. The fixture was generated from the service's public test seeds in an isolated directory. No existing signer material was opened.

One coordinator per GPU ran both profiles, two resident workers per profile and two GPU slots. The two Tesla P40s were on 10.1.1.16. The RTX 2080 Ti on 10.1.1.80 also produced the root. The driver ran on the latter host with SSH forwards to the P40 services via the control host. Three distinct coordinator instances acknowledged each batch. This is an isolated service comparison. The paired devnet retains its two EL lanes and separate Silver device.

The driver used LIV3 sessions with direct AGG3 requests, 256 raw signatures per leaf and up to 16 inline children per root. Two leaves went to the two P40s at 512. Larger batches used a 1:1:2 split. The driver assigned leaves explicitly. Every leaf and root reported nonzero CUDA trees. Each returned root was checked in a separate process against the complete expected claims. The same size and profile gave identical proof bytes across all three runs. The test does not exercise PIP3 or cached preaggregation.

| Signatures | v6 return, s | v7 return, s | v6 bytes | v7 bytes |
|---:|---:|---:|---:|---:|
| 512 | 4.825 | 1.970 | 186240 | 185032 |
| 1024 | 4.720 | 1.777 | 189568 | 192368 |
| 2048 | 8.895 | 3.407 | 199920 | 199928 |
| 4096 | 18.617 | 6.325 | 207416 | 208008 |

Return times are medians from leaf submission through the final reply including transport and worker checks. Input generation, session opening and an additional verifier process (1.72–1.77 s typical including startup) are outside the timer. Profile order alternated by round. Three trials do not establish a tail latency bound.

At 4096 the median leaf stage took 15.474 s for v6 and 5.268 s for v7. Median root times were 2.036 s and 1.061 s. Stage medians need not add to total medians. In each round the longest leaf lane was on a P40. Lane elapsed time includes queueing and network transfer. These measurements cannot attribute the difference to a particular kernel.

## Implementation audit

In the service checkout, inspect `gpu/protocols/profiles.json`, `scripts/gpu-prover`, `gpu/protocols/prover.rs`, and `services/profiles/src/session.rs` at `020d0412c`.

| Component | v6 | v7 |
|---|---|---|
| Guest source | upstream `c61a17c43` | `130fb3541` |
| CUDA PCS source | `2b33677f5` | `2c5a2af0d` |
| CUDA subtree | `6016f3faf` | `62b1fb532` |
| Constraint path | upstream | matched CUDA constraint override |
| Nonce search | upstream CPU hook retained, device hook excluded | matching CUDA hook |
| Worker SHA-256 prefix | `5a90e13a` | `d9497707` |

The two CUDA directories differ in 29 files. The v6 overlay predates the later shared-memory NTT sweeps, additional dense and transfer modules and the matching batched constraint changes. The v6 worker hash also matches the earlier `9bcb4e2cc` deployment. A coordinator upgrade alone leaves these worker differences intact. The separately registered 6-port guest has a different identifier and is ineligible for P0.

The prior 2.959 s benchmark used protocol 7, eight 512-signature leaves, log inverse rate 1 and a separate fleet scheduler. The pinned native service uses log inverse rate 2 and a 256-record wire ceiling. No benchmark parameter, worker or proof identity was substituted. A future performance port requires separate worker qualification against the unchanged v6 guest and fixtures.

## Reproduction

Use the exact Linux bundle from the [RC1 inventory](../../operations/public8288-v6-20261221-rc1.json), with both registered profiles. The matrix includes coordinator flags and worker hashes. Set CUDA_VISIBLE_DEVICES per service, with three Rayon threads per P40 worker and six on the 2080 Ti. Use separate temporary test identities and private forwards. Connect three sidecar sockets in P40, P40, RTX order. Run in a fresh directory with `BUNDLE` and `DEV` set to absolute paths.

```sh
export PYTHONPATH="$BUNDLE/services/profiles"
RAYON_NUM_THREADS=2 python3 -B - <<'PY'
from pathlib import Path
from records import ROOT, LEAF, sign
lib = str(ROOT / "target/protocols/6/cuda/liblean_pq_native.so")
with Path("batch").open("xb") as output:
    for first in range(0, 4096, LEAF):
        output.write(sign((lib, 36, 4096, first)))
PY
sha256sum batch
RAYON_NUM_THREADS=6 python3 -B "$DEV/gpu_compare.py" "$BUNDLE" batch \
  "$(python3 -c 'print("01"*32)')" s0 s1 s2 --rounds 3 >measure.jsonl
```

The complete batch SHA-256 was `9ab49093923d4b22760a873a8161f527748831277f53161de00cc6bfdbed3bdc`. The service sessions, tunnels and temporary test keys were retired after collection. The signed public fixture and logs remain in the isolated benchmark directory.
