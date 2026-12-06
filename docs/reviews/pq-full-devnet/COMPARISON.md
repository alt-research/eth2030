# Private ETH2030 PQ/8288 versus ethpandaops PQ devnets

Evidence reviewed on 6 December 2026. The requested sources are the
[devnet-2 note](https://notes.ethereum.org/@ethpandaops/pq-devnet-2), edited
4 December, and the [devnet-3 note](https://notes.ethereum.org/@ethpandaops/pq-devnet-3),
edited 5 December. The latter is a draft, with launch timing and several
cryptographic and deployment decisions still unresolved. A date or tentative
commit in that draft is not a completed interoperability qualification.

## Profiles and launch requirements

| Item | ethpandaops devnet-2 | ethpandaops devnet-3 draft | This campaign |
| --- | --- | --- | --- |
| Launch | Target 8 December 2026 | TBD | Local private fresh genesis, 6 December |
| Consensus reference | 66f143ec87da07452e3059b0954584014043125e | Tentative 2f2bf7128c and subsequent single-layer changes | fe2a31bd5314a673b4fcb21ae8b6a353ca824f35 with explicit private Engine/EL composition |
| Native bindings | 0.19.2; 0.19.0 compatible | 0.21.0; tentative a40855fdad6122155d200b776e59119016c0d8a8 | 0.19.2, LeanVM revision 17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b |
| XMSS | Two layers, 2,404-byte signatures | One layer; no cached upper layer; signature choice unresolved | Actual two-layer signatures, encrypted account files and persistent leaf histories |
| Lifetime | Existing two-layer schedule | 2^32 leaves; generation ranges and tooling unresolved | Native signer range and current supported VRF horizon explicitly recorded; no claim of full-range devnet-3 tooling |
| Transport | Three otherwise identical experiments: gossipsub, WOOF/waggle, announce/pull | WOOF/waggle; protocol and timing details still tentative | All three exercised sequentially with retained signing histories; 48 finalized multiwallet transactions per transport |
| Validators/nodes | 65,536 validators, 182 nodes, eight CL implementations | New topology TBD | Campaign A: 129 validators including one exit-only account. Campaign B: 128 signers across two VCs and three CL/EL peers; one CL implementation |
| EL | Geth | EL configuration TBD | ETH2030 with genuine EIP-8288-inspired native dependency proofs, PROOF/HASCLAIM and private request predeploys |
| Committees | 16,8,4,2,1; rotate every eight epochs | Subject to the new draft configuration | Minimal 4,2,1; same eight-epoch rotation period; smaller 24-epoch complete cycle |
| Network identity | Public launch configuration, chain/network tooling pins | TBD | Private chain ID 1337, PQ fork version 0x82880001, profile pq8288-87000095-sighash-v1 |
| Key formats | ERC-8517/8519 pins, validator/builder role separation | Format/range tooling updates pending | Published derivation vectors and encrypted account recovery tested; no claim of draft single-layer file compatibility |
| Telemetry | Wire 0.5, registry 0.10.0 and pinned event schema | Additional waggle events/version TBD | Actual wire 0.5/registry 0.10 streams; corrected source-identifying capture validates; early invalid contexts retained and counted |
| Test infrastructure | Published client/image and generator pins; execution fixtures v21.0.3 | Updated pins TBD | Source-specific local builds and real SDK checks; cannot substitute this small network for the official scale or cross-client matrix |

The private profile uses the current Heze lineage, including removed ETH1/deposit
body fields and integrated registration request fields. Its independently
selectable historical EIP-8483 fork remains disabled in this fresh-genesis setup.
FOCIL implementation is retained in the repositories, but current Heze/PQ does
not reactivate a feature removed by the selected consensus reference.

Consensus accepts carried valid leaf indices according to the selected current
profile. Honest signer scheduling and persistent one-time use remain separate
requirements. Never enable an unbound-leaf compatibility exception to make this
campaign pass, and never reconstruct signing history from keystores alone.

## Execution-layer differences

The approved private transaction identity is its canonical signature hash in
both complete and stripped form. Transaction tries still commit to exact wire
bytes. This explicitly recorded combination is not a public devnet rule.
Native proof verification, sorted dependency reconstruction, full header hashes,
authenticated Engine bodies and canonical successful receipts are required.

The read-only local EIP references have advanced beyond this profile: EIP-8141
now describes a seven-field envelope and signature entries; EIP-8288 describes
mode 4 with 96-byte dependency triples, an absent target and scheme 0x10. Its
dependency digest is circuit-aligned and still has an unresolved concrete
DEPS_HASH constant. The running private profile uses the pinned six-field
PROOF mode-3 encoding and verifier precompile, with a documented private
dependency commitment. Do not advertise it as byte-compatible with the current
unresolved drafts or silently replace its consensus rules while resuming the
same genesis. A later normative-profile upgrade needs its own version, vectors,
SDK contract and fresh network acceptance.

The newer draft reserves leanSTARK scheme 0x11 pending a defined dependency
digest. Reserved or unsupported formats must reject; they must not be reported
as implemented merely because the project has a general-purpose STARK library.

## Bugs and practical differences found by the whole-service run

1. The ordinary EL Alpine deployment does not carry the glibc native worker.
   Dedicated source-pinned native images are needed for actual aggregation.
2. A bare positional CLI argument such as `version` was silently treated as a
   node launch. Rejecting positional arguments before startup prevents this.
3. Local Docker peer advertisements need a concrete reachable address. The
   tested explicit bridge-address NAT setting yields real native EL peers.
4. Public Frame transactions require the sender's current state nonce. One
   wallet cannot fill the pool with future nonces; independent wallets are
   necessary for genuine simultaneous multi-transaction aggregation.
5. A fresh CL observer fails on a legitimate stripped type-6 transaction during
   range sync: the blob-hash parser omitted current fork variants. The two
   original producers' gossip path did not expose this defect. CL31 fixes the parser and the same observer database recovers; original roots,
   blob checks and peer-scoring behavior remain unchanged.
6. Stock Dora's PQ schema still includes ETH1Data/deposits and omits the current
   integrated registration layout. It fails with an SSZ offset error on this
   private profile. Separate private schemas now index the actual chain while retaining the yq
   Frame/FOCIL/inclusion lineage and historical schema fixtures.
7. Cold signer expansion exceeded the initial preparation margin. A larger
   explicit genesis lead time is needed to avoid attributing startup misses to
   steady-state consensus performance.

8. Current payloads append a bounded dependency proof. Independent modern client
   views preserve historical payload roots and round-trip actual empty and
   proof-bearing envelopes, authenticated by original native XMSS signatures.
9. Header-only explorer upserts failed to fill execution columns after the
   envelope arrived. A bid alone also appeared as a false inclusion. Actual
   regression tests now cover delayed payloads and revealed-only indexing.
10. Private nested budgets and fees, JSON transaction allocation, genesis
    parent lookup and PROOF/HASCLAIM labels required fixes. Every one of 144
    indexed transactions now passes an RPC-to-database-to-page audit. Original
    SQL/Pebble stores remain retained alongside an independent complete reindex.
11. On this shared four-CPU VM the two-second getPayload HTTP budget cancelled
    real multiwallet builds. The supported multiplier 3 restores production
    with the same databases; the six-second consensus slot remains unchanged.
12. Complete explorer backfills require archive states. Source-archive CL builds
    also need verified real Git metadata for nonempty in-band telemetry revision.
    Original invalid context records are preserved and counted separately from
    the corrected schema-validated capture.

## Acceptance boundary

The two fresh-genesis campaigns finalized 272 successful transactions in total.
Campaign B finalized 144 transactions from three wallets on all three peers;
all 67 distinct aggregate proofs passed independent native SDK checks and both
corrupt-proof and changed-claim rejection controls. Independent Python tries
verified all 201 retained bodies against the original header roots, including
complete-wire and mutated-wire negative controls. All 144 explorer rows and
pages match actual node data. Campaign A reached an actually eligible,
unslashed terminal exit with finalized epoch 93. Nine complete stopped signer
backups passed hash and SQLite history integrity checks.

All three transports, cold observer sync and retained-history recovery passed
functional checks. These stages are not otherwise identical performance trials:
the observer joined during gossipsub, the local Engine budget was corrected after
an initial stall, and archive/provenance settings were corrected later. Measured
resource and telemetry windows have explicit scope; no 120-minute-per-transport
soak or full telemetry coverage claim is made. See [RESULTS.md](RESULTS.md) and
its attached manifests for exact source, negative controls and observations.

CL31, Dora1/2 and both independent beacon-client PRs are merged. EL189's final
head still requires normal hosted checks and independent review before mainline
merge. Official-scale multi-client operation, a pinned devnet-2 interoperability
matrix, and draft devnet-3 single-layer support remain separate unqualified
targets in [PLAN.md](PLAN.md). A working private genesis does not establish
compatibility with a changed consensus/SDK/wire profile.
