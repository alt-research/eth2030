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
