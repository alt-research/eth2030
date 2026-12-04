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

EL full main suite: 24,785 named passes, 124 explicit existing skips, 250
packages (21 without tests). Unchanged packages may use Go test cache.
Affected and required A-E consumers under race: 10,934 passes, 120 explicit
existing skips, 44 packages. Real leanVM module: 166 passes in four packages,
no skips. Current-source A-E, M1, both native PROOF revisions, adoption and
wallet qualification records are regenerated from actual executions.
Build/vet and 12 independent baseline cases pass. Compiled PQ bundle re-admission
passes 174 selected events plus two real invalid-artifact probes; it retains
its isolated historical aggregate profile and activation_enabled=false.

CL local: 67 transport actor tests, 146 network units, two real XMSS/Reference
production admission paths, all four native PQ node tests, 21 validator-store
tests, nine ERC key/keystore tests and 12 PQ state/rotation/expiry tests pass.
Both PROOF bridge tests pass five official upstream vectors each. Workspace
checks and both optimized lint presets pass. The clean ec53e276a native release
and Linux image embed ec53e27; image ID is
sha256:7936d94fa76d6798e70c158bc3b8298edf9a0eeb01e568db0c2241935fa41d8d.
Hosted CI and actual process/network acceptance are separately observed.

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
- Three-profile deployed finality, independent-client interoperability,
  65,536-validator/182-node scale and public admission need their own receipts.
  Local build or unit passes do not close these gates.
