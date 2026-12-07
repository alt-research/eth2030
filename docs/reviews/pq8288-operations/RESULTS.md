# Independent PQC/8288 process acceptance

Date: 2026-12-07. This campaign starts our own128-validator genesis and runs
three native ETH2030 ELs, three Lighthouse CLs, two VCs, a mandatory standalone
`pq-aggregator`, Dora and the collector. The public summary and evidence hashes
are in [RESULTS.json](RESULTS.json); keys, tokens and private database backups
are retained locally and are not published.

## Source and consensus identity

The explicit genesis profile remains `pq8288-87000095-sighash-v1`, with
`pq-fe2a31bd-xmss-v1` requests and SDK0.19.2 revision
`17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b`. The authorized shared signature-hash
ID for full/stripped transactions is unchanged. No existing chain is migrated.

EL/aggregator runtime image is built from `98ec972c65c54f8245afbd92ad01f800279d61cc`;
subsequent changes are operations Python, documentation and qualification
reports, with no Go changes. CL source remains
`d60a798a5754e45a44d680dc5b81576f36bf6a2b` (complete PR34 implementation). PR34 is now normally merged into `eth2030`
as `8b0baeb2973b24eed11e7ee5fcbe2a6ee19d302b`, with all38 applicable checks
passing and the original label-conditional checkpoint job unchanged.
Dora [PR4](https://github.com/jiayaoqijia/dora/pull/4) contains the genesis fix; its
exact-head pre-submission hosted code and Docker-version checks pass.
Dora runtime source is `2caf950ee7c6f725298f79fe574eb5603337d5e5`; follow-up
`cc14a11f` changes only tracking documents. The image digests, local worker SHA
and actual SDK readiness receipts are recorded in the JSON summary.

## Accepted behavior

| Check | Actual result |
|---|---|
| Frozen PQ workload | 144 identical successful receipts on each of three peers; all three wallets finish at nonce48 |
| On-chain aggregation | 57 nonempty block aggregates; each independently checked with genuine SDK positive, corrupt-proof and changed-claim controls |
| Complete-witness fallback | Two blocks preserve the exact full frozen transactions, empty aggregate commitments and correct IDs/roots; their original public witnesses independently prove and verify in an isolated real SDK |
| CL history | All59 workload envelopes per peer preserve matching canonical beacon roots, payload proof/wire, exact serialized preregistration/exit requests and requests hash |
| Historical execution | Independent25-field header hashes, actual typed-wire MPTs, exact dependency sets and historical application storage |
| Consensus | 128 active unslashed validators; all three CLs verify execution and share actual fresh finalized checkpoints |
| Three CL transports | Strict fresh-service proof generation passes for gossipsub, waggle and announce-pull |
| Standalone service outage | Clean service stop, historical native verification while offline, then generation after restarting only the service; no EL/CL/VC restart |
| Dora and telemetry | Transaction page HTTP200, full SQLite integrity, every one of144 frozen hashes indexed, nonempty collector output |
| Full cold backup | All11 services exit0 without OOM; complete host data and all three native EL volume archives verify, including guard symlinks, file modes/hashes and latest signer histories |
| Empty-target restore | All three EL archives restore on an independent daemon; a real repeat attempt refuses nonempty targets |
| Cold network resume | Original volumes and latest histories resume without initialization; fresh finality, all144 receipts and227 exact historical headers remain intact |

Strict `full_capture --require-service-proving` remains unchanged: it requires a
nonempty committed aggregate and binds its exact SHA256 to the actual service
instance's image, worker, timestamp and generation log. Four actual service
instances qualify across outage recovery and transport switches. Counters alone
are never accepted. The post-cold service has zero generation jobs because no
fresh workload remains; its readiness plus historical local verification are
accepted without relabeling old proofs as new generation.

The128-validator workload exercises request byte retention and unknown-key
exit handling. It does not establish successful eligible-validator exit;
that uses the separately preserved genesis129 campaign and its qualification.
Legacy EIP-8483 registration/PoP code and tests remain present; this post-PQ
request profile deliberately uses XMSS-owned0x07/0x08/0x09 requests instead of
legacy BLS-state registration0x05/0x06.

## Retained startup and recovery

| Measurement | Seconds | Meaning |
|---|---:|---|
| Old large retained observer | 18.473 | Whole actual EL readiness, same complete retained database,144 exact receipts,201 headers/wire roots and67 real historical proofs |
| Waggle coordinated retained restart | 25.230 | Whole helper restart, original readiness limits unchanged |
| Announce-pull coordinated retained restart | 22.355 | Whole helper restart, original readiness limits unchanged |
| Full cold network resume | 15.248 | Same original volumes/keys/history; collector and Dora also resume |
| EL restored from the new complete cold snapshot | 3.177 | Actual isolated node readiness;144 receipts,227 exact headers/wire roots and57 genuine aggregate proofs verified again |

Both isolated verification nodes stop normally and mount no signer keys. Old
producer/validator processes were never stopped for the old observer benchmark;
the original observer rejoined its unchanged network and all three nodes remain
nonoptimistic on a common finalized checkpoint. Importing the old complete
backup took591.616 seconds and is explicitly excluded from readiness. The raw
FileDB open comparison (175.526 seconds on shared storage versus1.532 seconds
on a native volume) is a separate measurement, not a whole-node timing.

Source recovery also compares every pre-cold leaf/root reservation and all128
genesis bindings. The pre-cold histories contain11,375/11,564 reservations;
after recovery they contain11,921/12,145, with every prior record preserved.
No key/history is rolled back, initialized again or replaced by an older copy.

## Reproduced defects and retained failures

- A canceled snap request could close a healthy shared peer transport. A gated
  regression reproduces the handoff race; write ownership and request
  cancellation are separated, with the original blocked-write budget retained.
- Shared-filesystem retained WAL comparisons were too expensive. Bounded
  comparisons and metadata read buffering preserve corruption checks. An
  initially unsafe shared-buffer experiment failed the race suite; that
  isolated copy and failure are retained, the buffer ownership is fixed, and
  complete normal/race checks pass. Native volumes address the measured I/O
  boundary without weakening database verification.
- Dora tried to fetch a nonexistent parent at genesis epoch0. The regression
  reproduces the exact error; the fix preserves already-loaded genesis
  statistics and the positive-epoch path without changing any expected root.
- A full cold `restart` queried live RPC before starting stopped services.
  Actual cold recovery reproduced connection refusal before mutation. The
  fixed path requires every owned service's clean exit/identity, rejects
  partial/unclean states, and resumes collector/Dora as well as nodes.
- Host inspection of an actively written VM SQLite database reported an
  integrity error. Complete latest files and open descriptors were preserved,
  both signers exited normally, and same-VM full integrity plus exact clone
  and prior-history subset checks passed. No database was restored or repaired.
  The CLI now refuses live signers before opening their database and checks
  their process identity again afterwards.
- The first all-aggregate workload audit correctly rejected a legitimate
  complete-inline block. Its failure remains recorded. The new whole-workload
  auditor explicitly verifies each representation; strict aggregate acceptance
  is not relaxed and no historical root or expected proof is changed.
- The first isolated retained-node run used an internal Docker network whose
  published host ports were unavailable. The unchanged300-second probe failed.
  The corrected isolated bridge run passes; that failed receipt is retained.

## Tests and review gates

Uncached full main-module normal and race runs each pass25,017 named test or
subtest events. Their124 pre-existing optional skips are unchanged exclusions,
not conformance passes; no new skips are introduced. All233 native SDK events
pass with zero skips, and the source-bound genuine bundle admission requires241
actual events. The178 Hegota controls and49 operations controls pass in normal
and optimized Python. Native builds, vet, SDK end-to-end admission, the unchanged
historical baseline and all pinned source/semantic gates pass. All30 Bash
blocks and their embedded Python parse. Dora full normal/race, vet, real UI
production build, native image, staticcheck and unchanged API docs pass.

Previous reports are archived byte-for-byte under
`evidence/hegota-a/history/pre-pq8288-service-5719153a/`; original vectors,
baselines and normative references are unchanged. Applicable hosted checks
must pass on the final published head before a PR is made ready. Exact current
CI state belongs to GitHub and is not inferred from these local logs.

## Remaining development

Live recursive mempool-wrapper admission, hash resolution, propagation,
retention/pruning and builder consumption remain absent. SDK recursion and this
real block/service campaign do not close that gap. Dependency-mode5 and its
new pricing require a separately versioned private genesis profile; generalized
LEANSTARK remains reserved. See [the gap audit and next implementation plan](GAPS.md).
