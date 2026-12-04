# ETH2030 user-visible PQ Ethereum devnet acceptance plan

Research snapshot: 4 December 2026 (Asia/Shanghai). This is a development and
acceptance plan, not a claim that a complete PQ network has been deployed or
qualified. It preserves upstream draft conflicts and missing specifications as
activation gates; it does not change consensus rules.

The goal is a verifiable user journey: create or migrate a PQ account, fund it,
transfer assets, interact with real applications, verify exact 8288 proof and
claim propagation, observe the selected consensus/finality path, then rotate,
recover, reorg and restart without authorization downgrade.

## Deliverables and reading order

| Document | Purpose |
| --- | --- |
| [RESEARCH_AND_GAPS.md](RESEARCH_AND_GAPS.md) | Frozen original research snapshot: EIPs, discussions, implementation gaps and twelve gates |
| [DEVELOPMENT_AND_DEMOS.md](DEVELOPMENT_AND_DEMOS.md) | Existing D0–D6 development sequence and eight public demonstration stories |
| [TEST_CATALOG.md](TEST_CATALOG.md), [test-catalog.json](test-catalog.json) | Frozen 240-obligation baseline covering accounts, migration, execution, aggregation, transport, registration, CL/DC/DA, operations and security |
| [ECOSYSTEM_CATALOG.md](ECOSYSTEM_CATALOG.md), [ecosystem-catalog.json](ecosystem-catalog.json) | 126 additional version-specific ecosystem obligations, each with user/contract action, state oracle, negative control, deployment pins and evidence |
| [RUN_SCRIPTS.md](RUN_SCRIPTS.md) | Runnable catalog, planning, preflight, scoped native integration and independent evidence-admission commands; exact limits and remaining driver work |
| [network-manifest.example.json](network-manifest.example.json) | Intentionally unready template for actual selected network/genesis/source/contract bindings |
| [sources.json](sources.json) | Original 65-source reading inventory and immutable upstream/implementation hashes; extension references are in its catalog |
| [CHECK.md](CHECK.md), [STATUS.md](STATUS.md) | Work tracking and validation status |

The original research, development/demo guide and baseline catalog are now
available in English. Translation preserves the original observations, source
pins, identifiers and result states; it does not refresh upstream status.

The extension covers fourteen families: assets, DEX/liquidity, credit/vaults,
staking, stablecoins, wallets/modules, bridges/rollups, NFT/games, governance,
identity, infrastructure, MEV/intents, payments and composability risks.
There are **366 acceptance obligations**, not 366 independent experiments.
`extends_baseline_cases` identifies shared work; an execution may support
multiple assertions only when each oracle is explicitly checked.

All catalog results remain `not_run`. All new ecosystem transaction drivers
remain `not_implemented`. The scripts make planning and evidence checks
executable; synthetic RPC regression tests and native historical component
tests cannot turn those catalogs green.

## Profiles and specification boundaries

`pq-el`, `pq-agg`, `pq-cl`, `pq-dc`, `pq-da`, `combined` and `algorithm-lab` are
project-defined acceptance groupings, not official fork names or existing CLI
activation switches. A combined network must select one exact consensus model;
PQ Gasper and PQ DC are distinct. Competing drafts must use separate profiles
and network identities. Each profile requires a complete immutable source,
codec, verifier/registry, parameters, fixtures, Engine/CL and genesis selection.

G01–G12 remain the original locked gate inventory. In particular, transaction
identity/stripping, HASCLAIM versus older proof opcodes, protocol-verifier
bindings, migration, XMSS leaf binding, complete PQ DC and PQ DA composition,
and the exact target devnet release cannot be inferred from partial components.
Passing a preflight does not close these gates. A compatible historical profile
is useful evidence for a component and cannot select new consensus rules.

## Security claims must follow every authorization path

A PQ transaction signer is one part of the trust graph. Permit contracts,
Safe modules, recovery guardians, proxy administrators, oracle reports, bridge
attestations and pairing-based ZK proofs may still depend on classical
cryptography. Record each algorithm, threshold, authority and compromise
consequence. Preserve version-specific incompatibility instead of bypassing it.

Claim only the paths actually verified under the published profile and threat
model. Chain growth, a client name, a registry record, an EL proof file, legacy
smoke PASS output or an RPC hex result cannot establish full PQ Ethereum.
Even complete acceptance coverage would not prove an algorithm unbreakable;
independent cryptanalysis, implementation review and deployment audits remain
separate work.

## Quick commands

```bash
python3 tools/pqdevnet/suite.py validate
python3 tools/pqdevnet/suite.py plan --profile combined --out /tmp/pq-plan-001
python3 -m unittest discover -s tools/pqdevnet -p 'test_*.py' -v
```

Read [RUN_SCRIPTS.md](RUN_SCRIPTS.md) before connecting endpoints or interpreting
native results. Scripts require new evidence directories and fail on missing,
malformed, skipped or stale evidence; none broadcasts a user transaction.
