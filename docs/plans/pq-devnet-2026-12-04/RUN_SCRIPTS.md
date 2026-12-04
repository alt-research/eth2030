# Executable tools and evidence boundaries

Run from the repository root with Python 3.9 or later. The CLI uses only the
standard library. It does not need wallet keys and never broadcasts a
transaction, deploys a contract, activates a fork or modifies consensus rules.

## Commands available now

| Command | Performs | Does not establish |
| --- | --- | --- |
| `validate` | Checks the 240-case baseline plus 126-case ecosystem extension, source/gate references, baseline relationships and generated Markdown | That any acceptance case ran |
| `catalog` | Exports all obligations or the selected profile, including blocked and unimplemented work | A passing denominator or a selected official fork |
| `plan` | Writes a new immutable planning directory with every selected obligation and its readiness/gates | An execution result |
| `preflight` | Captures two EL and two CL RPC endpoints; checks chain/genesis identity, nonoptimistic finality, common canonical EL roots, each CL execution block on both ELs, pinned runtime bytes and exact read-only calls | PQ signature/proof validity, validator duties, node independence, source/binary provenance or complete network qualification |
| `native` | Executes real, race-enabled Go integration tests from the explicitly supported historical PR #179 checkout and checks required test lifecycle events | Latest 8141/8288 activation, PQ CL/DC/DA or ecosystem contract compatibility |
| `admit` | Rechecks retained observations/logs, exact artifact inventory, digests, controller/catalog bindings and native source bindings | An independent implementation of cryptographic verification, remote attestation, or proof of execution on an untrusted host |

Every successful preflight/native summary contains `ecosystem_cases_passed: 0`
and `full_pq_qualified: false`. Exit zero means the **named limited command**
succeeded. There is deliberately no command that marks arbitrary uploaded
`success: true` data as a qualified ecosystem run. Errors, unsupported backends,
skipped native tests, missing required subtests, stale sources and incomplete
logs exit nonzero. There are no retry-until-green loops.

### Catalog, planning and regression tests

```bash
python3 tools/pqdevnet/suite.py validate
python3 tools/pqdevnet/suite.py catalog --profile combined > /tmp/pq-obligations.json
python3 tools/pqdevnet/suite.py plan --profile combined --out /tmp/pq-plan-001
python3 -m unittest discover -s tools/pqdevnet -p 'test_*.py' -v
python3 -O -m unittest discover -s tools/pqdevnet -p 'test_*.py' -v
```

Every output directory must be new. Reusing a path fails instead of overwriting
prior evidence. Regenerate the extension Markdown after editing its JSON:

```bash
python3 tools/pqdevnet/suite.py catalog --markdown > docs/plans/pq-devnet-2026-12-04/ECOSYSTEM_CATALOG.md
```

The baseline files remain the original research snapshot. Extension
`extends_baseline_cases` links related existing assertions; it is not a claim
that 366 unrelated experiments or protocols exist. One real transaction can
support several assertions only when each required oracle is evaluated. Named
versions and application recipes must not be treated as generic compatibility
with every deployment carrying the same brand.

### Read-only network preflight

Copy [network-manifest.example.json](network-manifest.example.json), then replace
all placeholders with the actual selected network's immutable values. The
example is intentionally invalid: dummy constants cannot manufacture readiness.
Declare exactly one consensus selection (`gasper` or `pq-dc`); this field records
the operator's selection and does not validate that consensus implementation.
An unresolved specification gate remains unresolved even if preflight succeeds.

```bash
export PQ_EL_ONE=http://127.0.0.1:8545
export PQ_EL_TWO=http://127.0.0.1:9545
export PQ_CL_ONE=http://127.0.0.1:5052
export PQ_CL_TWO=http://127.0.0.1:6052
python3 tools/pqdevnet/suite.py preflight --manifest /tmp/selected-network.json --out /tmp/pq-preflight-001
python3 tools/pqdevnet/suite.py admit --run /tmp/pq-preflight-001
```

Use independently operated nodes and record their deployment provenance
separately. Four URL strings cannot prove four independent backends. URLs are
loaded through environment variable names and are not saved in artifacts;
embedded user/password credentials and redirects are rejected. A transport
failure is a failed observation, not a network consensus-invalid verdict.

The [Beacon API](https://github.com/ethereum/beacon-APIs) CL binding must explicitly select `execution_payload` or
`signed_execution_payload_bid`; the tool never guesses a new fork's response
shape. Unsupported Beacon API shapes fail and need a reviewed adapter update.
`/eth/v2/beacon/blocks/finalized` must report `finalized: true`,
`execution_optimistic: false`, a non-genesis slot and an EL block canonical and
covered by finality on **both** EL nodes. Both ELs must also agree on the common
finalized height, hash, parent, state root and receipts root. No retry masks a
short reorg or inconsistent capture: retain the failed run, investigate, then
make a separately identified run when appropriate.

Contracts are bound by `runtime_sha256`: SHA-256 of decoded runtime bytecode,
**not** Ethereum's Keccak `codeHash`. Every selected contract must have nonempty
code matching the pin. Optional `calls` contain exact ABI-encoded input and
expected output. Code and calls use an [EIP-1898](https://eips.ethereum.org/EIPS/eip-1898) block-hash reference with
`requireCanonical: true`, anchoring reads across a short reorg; lack of this RPC
support fails rather than falling back to `latest` or a moving height. These
checks cannot replace state-changing scenarios, mathematical oracles, proxy
implementation/role tracing or proof verification.

`source_pins` stores declared immutable source revisions or SHA-256 digests.
The preflight cannot attest which binary a remote node actually runs. Preserve
actual genesis/config files, container digests, binary provenance, libraries,
fixtures and authority graphs as required by G09 and the main plan. A matching
`clientVersion` or chain ID is insufficient. Retained RPC observations assume
honest endpoints and a trusted local capture host; headers are not independently
rehashed/imported by this Python tool.

### Real historical PQ native integration

The sole reviewed native adapter is locked to ETH2030 commit
`8acd44a22cf1a4cdc5aaaab87d8f77bfe5a5876a`, historical frame profile
`9c7074e01b8698e057aa46363761a902f4e3edd8`, and its checked-in module locks.
This is a component reuse path, not a selection of that profile for the latest
network. Do not port its protocol rules into a new fork to satisfy this runner.
A different source commit requires a new adapter review.

```bash
python3 tools/pqdevnet/suite.py native --repo /absolute/path/to/reviewed-pr179-checkout --out /tmp/pq-native-001 --timeout 600
python3 tools/pqdevnet/suite.py admit --run /tmp/pq-native-001 --repo /absolute/path/to/reviewed-pr179-checkout
```

The exact command, executed in `pkg/research/pq8288`, is:

```bash
go test -mod=readonly -p=1 -race -tags leanvm -json -count=1 ./integration
```

The adapter requires the reviewed commit, clean tracked files, no unreviewed
untracked sources in participating directories, cgo and the real leanVM SDK.
It clears inherited GOROOT/GOFLAGS/GOOS/GOARCH, disables go.work and GOENV,
records the actual Go toolchain and source fingerprints before and after the
run, and checks thirty required parent/subtest lifecycles with package success.
Compilation with no executed tests, a skipped backend or an incomplete package
cannot pass. Timeout terminates the subprocess group and retains logs.

It fingerprints tracked participating files and internal symlink targets when
available; absent historical precompile fixture targets are recorded as absent
and are not used by these integration tests. A source symlink escaping the
checkout is rejected. Evidence admission requires that the checkout still
matches the recorded source hashes. An absent module is unsupported, never a
fallback to the merged client's historical placeholder PQ tests.

The actual native suite covers fresh PQ primary-key execution, atomic
invalid-authorization rejection, body revert/fees/nonce, real HTTP build/import/
restart, aggregation exact sets/pruning/invalid coverage, and HTTP short-reorg
rollback/resubmission/exact reinclusion with invalid-witness rejection. It does
not exercise a CL, validator duties, PQ DC or the 126 ecosystem recipes.

### Evidence and trust

Preflight writes `manifest.json`, `observations.json`, `index.json` and a derived
`summary.json`. Native writes `native.json`, raw `stdout.jsonl`, `stderr.log`,
`index.json` and `summary.json`. The index binds artifact digests and the current
controller/catalog. Independent admission ignores the summary and recomputes
semantic checks. Inventory substitutions, artifact symlinks, missing artifacts,
unknown transcripts, digest changes and stale controls fail. Each index gets a
new random run ID; archive source/CI provenance with the whole directory.

The baseline catalog has been translated into English. Even a prose-only
translation changes its digest, so earlier run indexes remain bound to the
original controller/catalog revision. Readmit historical evidence with that
revision, or execute a new run with the current one. Do not rewrite old index
hashes to make historical evidence appear current.

Failure writes `failure.json` and retains already written artifacts. Interrupted
or unsupported runs may lack an index and are not admissible. A digest index is
an integrity check under a trusted runner; someone controlling the host,
executables and evidence can fabricate it. Public qualification requires
independently reproducible runs and the full main-plan evidence, not signed
claims about a JSON index. Offline admission does not prove current live health.

The unit tests use explicitly synthetic local HTTP fixtures to test orchestration
and rejection behavior. They do not run cryptography or a real network. CI runs
these offline controls only. Actual SDK/native testing is a separate command;
actual network/ecosystem testing is additional work.

## Application drivers still to build

All 126 extension cases have `driver_status: not_implemented`. The current CLI
organizes obligations, checks network readiness and reuses a real native suite;
it does not pretend to automate real Uniswap, Safe, Aave or bridge deployments.
Keep the following development order alongside the existing D0–D6 plan:

1. **Deployment and signer adapter:** resolve relevant G01–G04/G09 gates, lock
   selected EL/CL/Engine/prover releases, and bind wallet signing, exact intent,
   message/claim, raw bytes, submission, receipts and canonical state. Use a
   public test-key fixture; never put private keys or arbitrary shell commands
   in a network manifest. A missing canonical paymaster composition stays gated.
2. **First user journey:** deploy verified version-pinned ERC20, WETH and
   contract-signature fixtures; fund a PQ wallet; approve, transfer, revoke and
   retry a revoked spend. Add a pinned V2 router/pool and complete swap plus LP
   deposit/withdrawal. Check independent balance/reserve math, fees, failed
   execution, short reorg, restart and finalized inclusion.
3. **Wallet and DeFi packs:** exact Safe/EntryPoint/module versions; Permit2,
   V3/V4 hooks, ERC4626/7540, lending/liquidation/flash-loan, staking queue and
   issuer policies. Build a real deployment/ABI/state oracle per version.
   Aave V3.7 removed isolation-mode/debt-ceiling behavior; older-version recipes
   require their own release pin. Unsupported internal signature paths are
   expected incompatibilities, not reasons to alter the contracts or consensus.
4. **Commerce, governance and identity:** marketplace orders, royalty policy,
   ENS/CCIP-read, SIWE, timelock/proxy authorities, subscriptions and treasury.
   Record every old cryptographic or privileged control edge.
5. **Cross-chain and full network:** actual second chain and selected bridge
   contracts/fault proof/finality model; actual PQ CL duties, 8288 propagation,
   availability, DA and separately specified PQ DC. No bridge or DC fixture can
   close an unresolved protocol-composition gate.
6. **Public release:** run complete applicable base and extension obligations
   under one published capability scope; retain unsupported/blocked cases in
   the denominator, trace each outcome to real execution and reconcile shared
   baseline assertions without double-counting runs. Release per-path claims
   with the authority graph, performance envelope and unresolved limitations.

The legacy `pkg/devnet/kurtosis/scripts/features/verify-pq-crypto.sh` is excluded
from PQ qualification. It probes chain/RPC/precompile availability and includes
historical overbroad console claims; its wrapper already labels legacy checks
as smoke. Neither its final PASS, empty identity-point BLS calls, NTT-shaped
hex output nor `txpool_status` proves PQ signatures, STARK aggregation or PQ
consensus. Use its diagnostics only as smoke; none of its output is admitted
by this runner. No legacy consensus/precompile behavior was changed here.
