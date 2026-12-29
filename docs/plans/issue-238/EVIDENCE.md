# Publication review for ETH2030 Rattle

Checked on 28 December 2026 for the [site plan](README.md). This is a source review with a public chain spot check. The test suites, proofs and devnets were not rerun. Claims remain attributed to the projects. Use a pinned report for every number, even when the project links below move forward.

## Project destinations

All four repositories were public with `main` as the default branch. Each of the 16 destinations resolved to a repository README, rendered heading or document through GitHub. Keep the exact case in names and external URLs. The leanVM fragment is lowercase.

| Project and internal target | Build | Proof scope | Tests | Revision inspected |
| --- | --- | --- | --- | --- |
| [eth-rattle](https://github.com/alt-research/eth-rattle) at `#eth-rattle` | [Quickstart](https://github.com/alt-research/eth-rattle#quickstart) | [Executable properties](https://github.com/alt-research/eth-rattle#formal-verification) | [Tests](https://github.com/alt-research/eth-rattle/blob/main/docs/TESTS.md) | `6d761d8d` |
| [eth-cl-rattle](https://github.com/alt-research/eth-cl-rattle) at `#eth-cl-rattle` | [Quickstart](https://github.com/alt-research/eth-cl-rattle#quickstart) | [Executable properties](https://github.com/alt-research/eth-cl-rattle#formal-verification) | [Tests](https://github.com/alt-research/eth-cl-rattle/blob/main/docs/TESTS.md) | `73c0591e` |
| [leanVM-rattle](https://github.com/alt-research/leanVM-rattle) at `#leanvm-rattle` | [Quickstart](https://github.com/alt-research/leanVM-rattle#quickstart) | [Assumptions](https://github.com/alt-research/leanVM-rattle/blob/main/docs/SOUNDNESS.md) | [Tests](https://github.com/alt-research/leanVM-rattle/blob/main/docs/TESTING.md) | `e4d9b97d` |
| [evm-rattle](https://github.com/alt-research/evm-rattle) at `#evm-rattle` | [Quick start](https://github.com/alt-research/evm-rattle#quick-start) | [Precompiles](https://github.com/alt-research/evm-rattle#precompiled-contracts) | [Testing](https://github.com/alt-research/evm-rattle#testing) | `944cb5be` |

## Decisions on the candidate results

### eth-rattle, tested

**Publish a comparison with named judges.** On 22 December 2026, under the first hegota-devnet-1 release rules, Reth `4649ca0`, ethrex `406c84b` and Nethermind `822e1a8` each accepted the same 200,000 generated blocks. These were input cases run without a consensus client. Do not sum the three judges, combine the 20 and 22 December cohorts or call them public proposals.

The [run table](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/TESTS.md#judged-by-other-clients) and [generator procedure](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/NETWORKS.md#random-blocks-for-other-clients) describe the inputs. The [report preamble](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/TESTS.md#tests) assigns random blocks to earlier builds. Leave the generator binary unspecified. The report SHA identifies the document.

**Separate proof.** The [Bazel build](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/README.md#formal-verification) covers absence of undefined behavior in named executables under the checker, build and platform assumptions. It leaves result correctness, panics and resource exhaustion open. A Cargo build has a different scope.

### eth-cl-rattle, observed on a public devnet

**Use a dated example. Hold the precise cumulative claim.** Suggested text for the site follows.

> On 24 December 2026 the project reported proposals on public hegota-devnet-0 using patched eth-cl-rattle with eth-rattle. The chain includes the block proposed by validator 4221 at slot 74838. This example shows inclusion. It does not establish when the block became final.

The [pinned validator report](https://github.com/alt-research/eth-cl-rattle/blob/a7f6f1d4e8159473aedf0be1b13d54f4222db1f8/docs/TESTS.md#validators-on-a-public-devnet) names 4219–4229 and describes v0.1.0, then PR 51 from 16:13 UTC and PR 53 from 20:31 UTC on 24 December. [Network instructions](https://github.com/alt-research/eth-cl-rattle/blob/a7f6f1d4e8159473aedf0be1b13d54f4222db1f8/docs/NETWORKS.md#public-networks) require compatibility patches for v1.7.0-beta.6 and a Cargo build. Do not attach the [unpatched build proof](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/README.md#formal-verification) to the network. The [main README warning](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/README.md#L45-L48) describes proposals only on private networks. Attribute the public observation to the patched setup.

The five cited headers matched their full beacon blocks on slot and proposer. All five headers were canonical and marked finalized **when queried on 28 December**. The API cannot establish the earlier moment of finalization from those flags. The last two blocks have Rattle graffiti. Graffiti is self-declared and cannot attest to binary identity.

| Slot and header | Proposer index | Slot start, 24 Dec UTC | Block root |
| --- | ---: | --- | --- |
| [68970](https://beacon.hegota-devnet-0.ethpandaops.io/eth/v1/beacon/headers/68970) | 4220 | 01:14:00 | `0xed086c30869a78922b239acbf4446dc460acb85f9286c80496dd8c0588a3aebe` |
| [68981](https://beacon.hegota-devnet-0.ethpandaops.io/eth/v1/beacon/headers/68981) | 4219 | 01:16:12 | `0xace1f094828ecad1982fb78ef6d5c5b046e14821a58a18ee2f67dc251f02c14d` |
| [69099](https://beacon.hegota-devnet-0.ethpandaops.io/eth/v1/beacon/headers/69099) | 4219 | 01:39:48 | `0x8e4671032a8dbc0cab46a615fe4141c69857ae1ec0b7493850cc7e6b98547ec2` |
| [74838](https://beacon.hegota-devnet-0.ethpandaops.io/eth/v1/beacon/headers/74838) | 4221 | 20:47:36 | `0xba0093355291746a3313badfe9dacdfbf9543739e4d396ff5ee43065844740c0` |
| [75066](https://beacon.hegota-devnet-0.ethpandaops.io/eth/v1/beacon/headers/75066) | 4219 | 21:33:12 | `0x8bfd8d075f4f8fa0c186bc107903ad22503dbbfdcd6f03c4422c0a78447e45a7` |

The [genesis endpoint](https://beacon.hegota-devnet-0.ethpandaops.io/eth/v1/beacon/genesis) gives Unix time 1797247200. Its validators root matches the [network identity](https://github.com/ethpandaops/hegota-devnets/blob/8fab0d22a2ed59cbc63f9832245e2304d7d720e9/network-configs/devnet-0/metadata/genesis_validators_root.txt). The [configuration](https://github.com/ethpandaops/hegota-devnets/blob/8fab0d22a2ed59cbc63f9832245e2304d7d720e9/network-configs/devnet-0/metadata/config.yaml#L28-L68) and [node](https://beacon.hegota-devnet-0.ethpandaops.io/eth/v1/config/spec) give 12 seconds per slot. Compute `1797247200 + slot * 12`. The report's 21:30:00 UTC cutoff is slot 75050. Its [last cited example](https://beacon.hegota-devnet-0.ethpandaops.io/eth/v2/beacon/blocks/75066) starts 192 seconds later. This discrepancy leaves the exact total at that instant unresolved. Do not silently move the cutoff or infer a replacement total. Before publishing the aggregate, obtain the 15 slot/root pairs and a reconciled time window from the run owner. Preserve the public evidence even if the aggregate stays unpublished.

### leanVM-rattle, tested and planned

**Prefer a single, versioned port snapshot.** The [issue pin](https://github.com/alt-research/leanVM-rattle/blob/c934c6161da7fda69aa1c3a0b52e8e31a436db78/docs/TESTING.md) is valid for protocol v17 and reports 1,903 known-answer checks. The [28 December v18 report](https://github.com/alt-research/leanVM-rattle/blob/e4d9b97da10d9114e7ccefc1eaee770137503a1b/docs/TESTING.md#known-answers) adds 364 opening checks for 2,267 total. Use v18 for a new launch, with v17 available as a historical reference. Each revision separately reports agreement on 68 accepted and 13,532 rejected cases against the executable Lean specification. The [13,600 comparisons](https://github.com/alt-research/leanVM-rattle/blob/e4d9b97da10d9114e7ccefc1eaee770137503a1b/docs/TESTING.md#the-lean-specification) used a rustc build. The zkDSL compiler uses an older upstream reference. Avoid combining versions or suites into one total.

The [proof scope](https://github.com/alt-research/leanVM-rattle/blob/e4d9b97da10d9114e7ccefc1eaee770137503a1b/docs/SOUNDNESS.md#the-claim) concerns executables with a verdict under the modeled Linux and CPU conditions. The [patched safe build](https://github.com/alt-research/leanVM-rattle/blob/e4d9b97da10d9114e7ccefc1eaee770137503a1b/README.md#leanvms-own-source) is a separate experiment on upstream Rust. Adoption upstream is proposed. Neither the default upstream build nor consensus deployment follows from these tests.

### evm-rattle, proved and tested

**Show two different properties.** At [revision 944cb5be](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#precompiled-contracts), pricing and accepted input sizes are proved against the project's specification for 18 precompiles. The output proof covers 13. The other five outputs are tested. The [comparison suite](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#testing) reports no differences in 30,762 precompile cases across the suite. Do not assign that total to an individual precompile. Agreement between the [model and Ethereum](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#is-it-proved-against-the-eips) remains an empirical question.

## First records for shared pages

| Target | What to show | Boundary |
| --- | --- | --- |
| [EIP-2537](https://github.com/ethereum/EIPs/blob/ade9e9cab7e148bba4cd293f916a4a189cd7a8aa/EIPS/eip-2537.md#constants) | [eth-rattle](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L33) reports 1,986 state and 1,986 blockchain cases passed in execution-spec-tests v5.4.0 develop. [evm-rattle](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#L203-L207) proves pricing and sizes for the seven addresses. Output proofs cover 0x0b–0x0e. Outputs at 0x0f–0x11 are tested. | Retain two owners. The 18 precompiles span more than this EIP. The CL has no EVM precompile execution obligation here. |
| [EIP-7928](https://eips.ethereum.org/EIPS/eip-7928) | [EL matrix](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L96) reports 182 state and 2,607 blockchain cases. [EVM](https://github.com/alt-research/evm-rattle/blob/944cb5be7ca492756cb4186a9cbb49e23db8e100/README.md#what-is-proved-and-what-is-tested) separately covers access list encoding against its own model. | Counts use the named devnet-0 fixture release. A VM proof never transfers to the EL. |
| Hegotá and [EIP-8141](https://eips.ethereum.org/EIPS/eip-8141) | [EL fixtures](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L74-L109) give 1,794 state and 1,856 blockchain cases under tests-hegota-devnet v0.1.0. Show the devnet-1 comparison at fork level. | Keep the [changed rules and relay limitations](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#hegota-devnet-1) visible. The public proposal sample cannot qualify Frame support. |
| [EIP-8483](https://eips.ethereum.org/EIPS/eip-8483) | Link the [EL request collection](https://github.com/alt-research/eth-rattle/blob/6d761d8d4531172ae90766532836ab499b0446ff/docs/EIPS.md#L109) and [CL registration processing](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#L36) separately. | 138 devnet-0 blockchain cases belong to EL. A CL source link by itself supplies no test count. |
| Izar and [EIP-8558](https://github.com/ethereum/EIPs/blob/92808c5065daa5690cd46c1e6973bd30e8ae6be2/EIPS/eip-8558.md) | Link [CL code](https://github.com/alt-research/eth-cl-rattle/blob/73c0591eb4f3be4b65a7d4bb8b6004fd266d7560/docs/EIPS.md#izar) and separately the [9,320 Izar cases](https://github.com/alt-research/eth-cl-rattle/blob/a7f6f1d4e8159473aedf0be1b13d54f4222db1f8/docs/TESTS.md#izar) for [v1.7.3](https://github.com/ethereum/consensus-specs/blob/v1.7.3/specs/izar/fork.md). | The suite covers the fork. [23 December rehearsal](https://github.com/alt-research/eth-cl-rattle/blob/a7f6f1d4e8159473aedf0be1b13d54f4222db1f8/docs/TESTS.md#a-network-with-izar) used one CL implementation across four private nodes, small keys and three EL implementations. Keep the network build marked unspecified. Orbit carries signatures directly. No leanVM dependency. |
| PQ notes and `feature-leanvm-pq-proofs` | Versioned port tests, memory-safety assumptions and the upstream proposal in separate rows. | Do not infer EIP-8288 support or mainnet integration. |
| EIP-7495 and `feature-wormholes` | Use the former for a Go qualification with no selected Rattle result and the latter for an empty evidence state. | Keep protocol content, per-view wording and links. Missing evidence cannot determine support. |

Use the [full worksheet](INVENTORY.md) for the next round. Preserve the site's [reviewed EIP-7773 scope](https://github.com/ethereum/EIPs/blob/255a0b123e449404e1fa8c732cd14a5afda3ca2b/EIPS/eip-7773.md) even when an external matrix groups rules differently.
