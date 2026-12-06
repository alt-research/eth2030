# Full PQ devnet acceptance status

Started 6 December 2026 from merged EL master 5b2bac96f9d0bc7553576012a352b947a9300bb3
and CL eth2030 ff839e8472712dc2b2a6603a7d73423fbb06aac7.

The previously measured private pq8288-87000095-sighash-v1 network finalized a
real aggregate transaction and cleanly stopped with complete histories retained.
That historical acceptance does not substitute for this new full-service run.

Both requested ethpandaops documents were read directly. Devnet-2 targets the
66f143ec consensus profile and leanVM 0.19.2 across three transport experiments.
The devnet-3 note, edited 5 December, is explicitly a draft: single-layer XMSS,
bindings 0.21.0, WOOF/waggle and Heze lineage; several cryptographic, deployment
and network pins remain tentative or TBD. Our merged private profile currently
uses fe2a31bd and SDK 0.19.2; it must not be presented as unmodified devnet-3.

Environment inspection found the existing running colima-eth2030-pq VM, four
CPUs and approximately 10 GiB RAM. Use its explicit Docker endpoint per command;
do not change the user's default context. Host disk space is constrained.
Preserve chain/key/history directories; only proven task-owned disposable build
intermediates may be reclaimed after identity and active-use checks.

Execution and the detailed comparison are in progress. No new successful run,
large-scale interoperability, eligible live exit or devnet-3 SDK support is
claimed by this initial tracking entry.

The actual Docker network now has two independent EL/CL/VC pairs, an OTLP file
collector and Dora. Both producers reached common nonoptimistic finalized epoch
24. A real transaction's 149,592-byte retained aggregate was independently
verified with the actual isolated SDK; corrupted-proof and changed-claim controls
both rejected. Public proof capture is retained in the private campaign's
captures directory; private signing databases and secrets are not published.

A third fresh observer exposed a real CL range-sync bug at slot 20: current fork
enums were missing from Frame blob-hash parsing, so valid type-6 payloads were
rejected and the honest peer penalized. The isolated CL fix is committed on
codex/pq-range-sync-frame-tx (a3cf5f2f8); cargo check, targeted tests and native
image qualification are in progress. Do not claim observer acceptance yet.

Stock Dora fails the current PQ SSZ layout. The yq fork's existing Heze history
feature and all original implementations remain preserved. A trial upstream
merge was aborted cleanly before edits rather than committing unresolved
conflicts. No explorer indexing success is claimed. The comparison, including
newer EIP-8141/8288 wire changes beyond the frozen private profile, is recorded
in COMPARISON.md. A bounded live workload/monitor is running with public samples;
eligible exit and multi-mode recovery remain pending.

Native ARM64/glibc EL and CL images are now built from the merged source trees.
The dedicated EL image includes the actual pinned native SDK worker and genesis
tools; the ordinary Alpine image alone does not provide that deployment.
The CL tooling image is being completed with lcli. The default full-feature
Kurtosis YAML still selects upstream ordinary BLS images and is not this private
PQ launch configuration. Docker Compose will provide the separately frozen
private full-service topology without changing the user's Docker context.

Genuine SDK workload tests pass: consecutive stateless signatures execute with
their exact private IDs and nonces; a signature reused at another nonce rejects;
one-time request signatures are not repeated. The optional delayed exit workload
authenticates an additional exit-only genesis key and emits its actual exit record
only in the final transaction. Its real CL eligibility and exit remain untested
until the live network reaches the unchanged activation-duration requirement.

Host capacity was reclaimed only from inactive disposable Rust compilation
objects, with a path/inode receipt; all binaries, logs, source, keys and histories
were retained. After the user's interruption, available capacity is now ample.

Fresh current-source validation completed: default and race each pass 24,920
named test/subtest events across 252 completed packages, with zero failures and
the same 124 pre-existing optional skips. The unchanged 12-case native/upstream
baseline matches every original root, log hash and gas result. Native SDK tests,
full builds, vet and 178 Python regressions in normal and optimized modes pass.
All original A-E/M1/PROOF/adoption/wallet consumers were re-executed; exact prior
reports are archived before current source evidence is regenerated.

Campaign A has cleanly stopped with complete signer backups and chain data
retained: 128 transactions finalized on three peers, all three transports
measured, and the separately owned eligible validator reached finalized
exited_unslashed status after the unchanged activation-duration requirement.
Campaign B independently uses 128 validators and three wallets: 48 gossipsub
and 48 waggle transactions are accepted; the latter has a genuine 158,704-byte
three-claim proof independently verified on three fully synchronized peers.
Announce-pull and the final 48 transactions are running on the same keys/history.

A real multiwallet stall was traced to Lighthouse's two-second Engine HTTP
budget on the four-CPU native ARM64 VM. Its existing timeout multiplier 3
restored same-database production and finality, without changing slot timing or
validation. The runner now freezes that runtime budget and the qualified Dora
image. Current explorer payload decoding and final hosted checks remain open.
