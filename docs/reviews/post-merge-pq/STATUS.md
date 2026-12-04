# CL and EL consolidation audit, 2026-12-05

## Actual targets and retained implementation

CL jiayaoqijia/lighthouse:eth2030 was at 2c5c93039. Merged PR26 targeted
codex/pq-devnet-2-integration; PR27 targeted codex/pq-waggle-integration.
The user authorized consolidation. Merge commits a5dbbc769 and 5c286c6f8,
announce/pull b77aefede and PROOF fbec81f09 are all ancestors of the published
consolidation ec53e276a. The remote then advanced to b2ec66a73 for both PROOF
wire revisions, CLI help and audit records. No functional branch was squashed
or discarded. EL master remains 181dfcfe; this EL work branches from that merge.

## Selected functionality

One CL binary selects gossipsub, Waggle 250/100ms or announce/pull 0/0ms on
both BN and VC. Full aggregate signing and header signing are kept distinct.
Startup rejects chain/network mismatch. Topic subscription, publication,
telemetry, actor timing, encrypted admission, framing and peer guards follow
the selection. The new workflow also runs on actual eth2030 pushes.

EL adds explicit EIP-8141 75fa26cc mode-3 PROOF. Historical mode-4 revisions
remain selectable and active database revisions cannot be changed silently.
Chain-selected structure validation precedes cryptography and sender reads.
There is no public preset or unspecified latest companion composition.

## Executed verification

EL full main suite: 24,791 named passes, 124 explicit existing skips, 250
packages (21 without tests). The fresh full and race runs use -count=1.
Affected and required A-E consumers under race: 11,127 passes, 120 explicit
existing skips, 45 packages. Real leanVM module: 166 passes in four packages,
no skips. Current-source A-E, M1, both native PROOF revisions, adoption and
wallet qualification records are regenerated from actual executions.
Build/vet and 12 independent baseline cases pass. Compiled PQ bundle re-admission
passes 174 selected events plus two real invalid-artifact probes; it retains
its isolated historical aggregate profile and activation_enabled=false.

CL local: 67 transport actor tests, 146 network units, two real XMSS/Reference
production admission paths, all four native PQ node tests, 21 validator-store
tests, nine ERC key/keystore tests and 12 PQ state/rotation/expiry tests pass.
Both PROOF bridge tests pass five official upstream vectors each. Workspace
checks and both optimized lint presets pass. The post-fix source is 836134f7d2ab52f5cc952cbb0ad83a3436983569, with native
release SHA-256 f6e93fec34b42e874e3c33968e6d93eb24ef68d1c07d046595c378b52eaf2945
and Linux ARM64 image ID
sha256:7924342295dd69aab2b5ad190e0065ca804f51f6db788d342d102dfa6632526e.
All three fixed-source CL/geth profiles finalize at common epoch 2 on both
nonoptimistic heads (slot 33), with zero pre-genesis clock errors. The exact
source's hosted WOOF component run 47377600912 succeeds. Full legacy CI has
separate inherited state/fixture, Lockbud MSRV and portable+fake_crypto link
failures; the normal x86 real-crypto component run passes.

## Remaining gates

- leanVM 0.19.2 aggregate claims omit the scheduled leaf required by selected
  consensus-specs; leanVM #787 and consensus-specs #5829 remain upstream gates.
- ERC-8519 restored/copied keystores require complete signing history. Local
  durable leaf reservations and same-file locks do not prove that history was
  transferred; BLS interchange does not carry it.
- Existing pre-PQ CL state/database upgrade failures remain visible. Fresh PQ
  genesis/datadirs do not qualify migration; captures/roots are unchanged.
- Official three-network comparison uses geth ELs. Native PROOF, EIP-8288,
  keyed nonce and ASSERT composition are not inferred from it. Two ETH2030
  nodes are not an independent EL qualification.
- Independent-client interoperability, 65,536-validator/182-node scale and
  public admission need their own receipts.
  Local build or unit passes do not close these gates.

## Native EL discovery and process acceptance

The package initially rejected unsupported native discovery flags. Explicit
--discovery.v4/--discovery.v5 now start real authenticated UDP services using
the already-pinned geth library, persisted RLPx identity and EIP-778 ENR DB.
Wire/identity, shared-socket shutdown, bounded monotonic candidates, CLI and
startup resource rollback tests pass under race; see DISCOVERY.md and
DISCOVERY-QUALIFICATION.json. Default discovery remains opt-in.

Two native ELs at e60563b2e54c7f65e297c02a264a802b151dfba2 paired with
the fixed CL runtime above reach matching nonoptimistic slot-32 heads and
the same finalized epoch-2 checkpoint. NATIVE-PROCESS-ACCEPTANCE.json retains
actual arguments/images/observations/log digests. NATIVE-CONTROL.md and the
committed Kurtosis YAML/runtime Dockerfile reproduce the ordinary control.
The raw generated EL genesis was not archived; no raw genesis digest is claimed.
This is one native-EL gossipsub execution, additional to three CL/geth runs.
No PROOF, EIP-8288 or unspecified companion activation was added to its genesis.

All 38 observed CL fork branch heads are retained in eth2030 ancestry. Older
pre-PQ AA formats are explicitly archived, not reinstated as an executable
compatibility claim. EL PR184 targets actual master; required GitHub review
is distinct from local and hosted test results.

Final publication: CL eth2030 (remote and local) is
7023244ecb5753292111f569978ebca8825b921c, with the qualified 836134f runtime
unchanged by subsequent history/document commits. EL PR184 includes the latest
runtime qualification at bbf848be; its previous 86731a65 head passed all
17 hosted checks. New-head hosted results must be observed separately.
Normal and optimized Python each pass all 177 controls. All owned enclaves
were removed and the dedicated eth2030-pq VM was stopped; retained images and
receipts are preserved. Original workspace spec modifications are untouched.

## Current-head CI configuration scope correction

The new ordinary external-package control YAML was added after the original
full-suite run. Hosted full/race correctly rejected it in the configs/ glob:
that directory's native Gloas profiles require explicit owned EIP-8282 genesis
allocations. The ordinary package control intentionally uses a different,
unchanged generated genesis. Move this fixture to qualification/ alongside its
runtime Dockerfile; keep its bytes and the native Gloas test unchanged. Re-run
the affected suite before claiming complete current-checkout qualification.
