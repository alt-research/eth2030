# Integrating the forked consensus client

The user corrected the organization reference and confirmed
`jiayaoqijia/lighthouse:eth2030`, pinned to
`e021d1bb17c16579432aa402441c82ed375a93ef`, as the integration target.
The earlier visible-organization audit remains historical evidence; its missing
CL URL is no longer a task blocker. The isolated candidate is committed and
published as [Lighthouse draft PR #24](https://github.com/jiayaoqijia/lighthouse/pull/24).
The original fork target branch is unchanged.
The selected upstream PQ devnet-2 branch is `sigp/lighthouse:4c2f2166`.
They share `3777cfd7`, with 255 fork-only and 67 PQ-only commits. The fork
changes 425 paths, PQ changes 506, and 93 overlap. A trial merge reports 22
content conflicts. The integration worktree is the independent sibling repo;
its source changes and commits cannot be represented by an EL commit.

## Compatibility boundary

The upstream branch globally replaces Validator and Builder registry keys with
32-byte XMSS keys and adds validator VRF state. This changes pre-PQ Gloas SSZ
and database layouts as well as PQ data. A successful textual merge or cargo
check cannot establish compatibility with existing ETH2030 beacon databases.

Use a dedicated genesis-only PQ integration branch, fresh datadirs and explicit
network/source identities. Keep the ordinary ETH2030 fork as the legacy-network
target. A later merge into that target requires fork-specific registry/state
containers, unchanged pre-PQ SSZ vectors and a genuine database/transition
qualification. Do not rewrite old expected roots to make them pass.

## Resolution decisions

- Keep branch-relative proposal-state authority, the fork's invalid execution
  payload checks, trusted-anchor Heze handling and standard Engine verdicts.
- Preserve Seen/gossip observation semantics separately from durable imported
  payload availability; add PQ timing completion without inventing a gossip event.
- Retain PTC provider fallback and coherent negative availability tuples; add
  PQ duty freshness checks inside each provider attempt.
- Preserve self-build envelope recovery, original signed block identity, strict
  fixture snapshots, equal-length aggregate deduplication and Heze list RPCs.
- Adopt the upstream PQ concrete/sum types and pure signature verification
  paths. Translate retained legacy deposit identities with the selected mapping;
  retain independent builder registration behavior and its assertions.
- Keep the existing remote-signer JSON names while adapting concrete Rust types.
- Merge libp2p `12b1ee82` and `aa594140`: the existing partial-peer repair and
  three PQ accounting changes are both required. The merge is `bbae45d6` in
  `fyInALT/rust-libp2p`; formatted integration head `3bf763f9` passes 195
  gossipsub and four metrics tests with all features. Nightly formatting passes.

## Acceptance still required

The 22 conflict sections are resolved. Workspace/all-targets checks pass.
Selected official PQ gossip records 250 passes and 19 known skips without a
failure. Static SSZ records 7,011 passes and 369 unsupported helper cases.
The complete real-crypto state/network run records 1,082 passes, 15 legacy
pre-state load errors, 176 crypto-mode skips and 20 known skips. No case assertion
failures remain, but the legacy upgrade target is not green.

Four native node regressions pass. An independent Python build at the selected
consensus pin replays all 40 exported signed blocks with real XMSS, reference
aggregate signatures and exact per-slot post-state comparisons; finalized epoch
is 3. This is a block-only reference replay, not independent network finality.
Execution-layer/network/validator/measurement regression passes 48/140/101/41
tests, with three explicit measurement ignores. ERC-8517/8519 keystore and real
leanVM component tests pass. Five current/historical Frame blob/trie tests pass.
The dependency merge is [libp2p PR #1](https://github.com/fyInALT/rust-libp2p/pull/1).

CL release and hosted integration checks are tracked in PR #24. Existing legacy
state/database compatibility, a paired-process network and independent finality
remain required. They are not inferred from these component and reference tests.

The December 8 official target is specified in the
[pq-devnet-2 notes](https://notes.ethereum.org/@ethpandaops/pq-devnet-2);
[TARGET_SOURCES.json](TARGET_SOURCES.json) records the retrieved note hash and
exact consensus/key/telemetry pins. The notes describe all ELs as geth; they do
not qualify our additional native PROOF wallet or an EL aggregation profile.
leanVM #787 and consensus-specs #5829 remain open about aggregate leaf binding.
An SDK version match does not close that statement-level gate. PQ DC and PQ DA
require separate selected specifications and implementations.

## Final transport comparison and merge plan

The confirmed yq target remains e021d1bb. The original legacy-compatible wire
bridge is separately reviewable in #25; the three fresh-genesis PQ candidates
are #24, #26 and #27. The latest EIP-8529 d8b7046d sender rule and complete
framing bound are implemented and tested in both WOOF variants. Each PQ
variant now has a clean fixed-revision native release.
[The current development and merge plan](CL_TRANSPORT_PLAN.md) records the
official note change, all source/artifact identities, executed coverage and
remaining legacy/SDK/independent-network gates.
