# Integrating the forked consensus client

The historical repository reference is `jiayaoqijia/lighthouse:eth2030`, pinned
to `e021d1bb`. This is not yet confirmed as the requested organization fork.
The December 4 inventory of 92 repositories visible to the current account in
`alt-research` contains no CL repository. Direct API/HTTPS access to
`alt-research/lighthouse` returns 404; SSH access also failed. These results
cannot distinguish a different repository name from unavailable permissions.
The exact organization CL URL and branch are pending user clarification.
All merge findings below apply only to the historical reference. Its isolated
trial remains uncommitted and has not changed a default branch.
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

The 22 conflict sections are resolved and Rust formatting parses the workspace.
The workspace check still fails on eight legacy fixture-runner type adapters;
it is not a successful CL build. Reference PQ vectors, current Frame/blob fixtures,
paired-client operation, independent finality and release artifact pins remain
to be executed. None is inferred from the merge.

The December 8 official target is specified in the
[pq-devnet-2 notes](https://notes.ethereum.org/@ethpandaops/pq-devnet-2);
[TARGET_SOURCES.json](TARGET_SOURCES.json) records the retrieved note hash and
exact consensus/key/telemetry pins. The notes describe all ELs as geth; they do
not qualify our additional native PROOF wallet or an EL aggregation profile.
leanVM #787 and consensus-specs #5829 remain open about aggregate leaf binding.
An SDK version match does not close that statement-level gate. PQ DC and PQ DA
require separate selected specifications and implementations.
