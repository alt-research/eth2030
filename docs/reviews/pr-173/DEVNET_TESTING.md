# Hegota A–E native and devnet E2E campaign

Scope confirmed November 30, 2026: every Hegota A–E deliverable, plus false-positive
review of the 40 legacy feature profiles. Historical research profiles are not
silently activated together. This campaign changes test stimulus, harnesses and
documentation, not production consensus rules.

Version-2 admission and the latest-source compatibility review are documented
in [SECOND_DEVNET_AUDIT.md](SECOND_DEVNET_AUDIT.md). Earlier ZIPs retain their
original qualification scope; missing version-2 captures cannot be synthesized
and counted as new network evidence.

## Qualification layers

- Run the complete native Go suite and require every A62/B79/C106/D55/E53
  registered consumer. This includes independent encoding/signature goldens,
  all sixteen public prefixes, gas/fee limits, caches/reorgs, opcode boundaries
  and optional direct proof vectors. A network smoke check cannot replace them.
- Run actual two-pair native EL / independently pinned Heze CL devnets. Require
  signed stimulus, both ELs' Engine verdicts, canonical receipt/block binding,
  matching state roots, actual state/log changes, payer-charge reconciliation,
  non-optimistic finality on both CLs and retained historical data after restart.
- Keep unresolved composition/artifact gates explicit. A native test of an
  unavailable gate is not successful live public activation.

The local host has no Docker/Kurtosis. Local native/harness tests and hosted
real-network outcomes are recorded separately. Complete harness tests require
Python **3.14**, matching CI; the host's default 3.9 lacks existing
`hashlib.file_digest` and `compression.zstd` dependencies.

## Real-network matrix

All lanes use chain 3151908, public fixture keys 1/2, ethereum-package
`c4a8e15d40f0965f3728f776d72f1954440ad96b` and the existing digest-pinned genesis
generator. Six lanes use independent Lighthouse
`bc56927fdb0c31f908286ec39013e4452864dc18`. History alone uses the previously
qualified descendant `a4ceb86ebcb8925a195ad575605ae3748e302af5`, including the
[trusted-checkpoint envelope fix](https://github.com/jiayaoqijia/lighthouse/commit/d8a064bfbae8c32e1bb44c787b5c3cbe0ff9abff).
The earlier reference fails by looking up an unavailable pre-anchor parent.
The selected Heze `get_forkchoice_store` initializes the trusted anchor as
IL-satisfied; live-parent, signature, bid, data and EL checks remain required.
This changes an external reference selection, not local consensus rules.
History rejects either a wrong CL label or an EL label from another source.
Images bind the actual source and profile. Both EL pools are isolated.
Frame feature/history lanes explicitly select the existing private Glamsterdam
gas schedule no later than Hegota: EIP-8141 requires 2780/7778/7976/8037, and
EIP-8151 also requires 8038. The package's Amsterdam/Bogota timestamps alone do
not select that client schedule. Missing prerequisites must fail native validation.
Feature fixtures are explicitly submitted to both ELs; the CLI submits to one.
Only the separate Heze lane proves committee-to-proposer delivery without pool
propagation.

| Lane | Actual scenarios | Activation boundary |
| --- | --- | --- |
| `heze` | Signed IL gossip, compulsory inclusion/finality, actual VALID/false omission, FULL-parent exclusion, CL restart retention, malformed/future-nonce and actual gas-capacity exemptions, bidirectional PQ-byte measurements | Existing Heze/Bogota rules; PQ-byte measurement is not full PQ validity or omitted-witness transport |
| `base` | Self-paid/sponsored storage and events, paid body revert, atomic rollback/skips, expiry, actual recent-root publication/verification, default recovery, inactive adoption, CLI success/failure and authorization/cap controls | Seven-field EIP-8141; optional forks off; unselected coded paymaster rejected by local policy |
| `extensions` | Base cases plus TXTRACE/EVENTDATACOPY, successful/failing ASSERT suffix, whole-body state/log rollback, immediate SETCODEFROM and account-code-restricted recovery | Explicit private EIP-7906/8151/8298 timestamps; deferred adoption unselected |
| `keyed` | Scalar/keyed EIP-8250, two replay domains, first use, successor, single-use, replay rejection, account-nonce isolation and old-schema rejection | Explicit EIP-8250 only; other optional extensions off |
| `local-v1` | Exact local runtime sponsorship and actual CLI, success/paid failure, base cases and gate controls | Explicit local recognition; not a canonical standard |
| `pr12041` | Pinned runtime, empty-data PAY, actual CLI, sponsorship/paid failure, base cases and gate controls | Explicit proposal recognition; not finalized mainnet paymaster |
| `history` | Sponsored Frame via FOCIL, blob sidecar/commitment/fee/state checks, finality, a third CL backfilling original envelopes, EL restart and historical receipt/storage/balance recovery | Explicit local v1 recognition; digest-pinned Foundry v1.5.1 |

Negative controls require explicit RPC errors from **both** ELs, absence from
pool/chain and unchanged nonce. They cover bad signature, wrong chain, missing
payment, insufficient fee, expired/wrong recent root, incompatible nonce schema,
stale/single-use nonce, inactive ASSERT and unselected paymaster where applicable.
CLI grant/cap rejection precedes signing. Paid execution failure instead keeps
the actual receipt, charges the payer and exits nonzero without resubmission.

Private ordinary contract allocations are fixtures, not new protocol predeploys.
The qualification-image wrapper passes an owned temporary genesis copy to native
startup (`--override.genesis`, in joined or split form), selects only existing
timestamp fields, rejects public/ambiguous/already
composed inputs, and never enables EIP-8504, SSZ composition or Profile 2.

## Reproduction

The complete seven-lane matrix is in
[hegota-e-interop.yml](../../../.github/workflows/hegota-e-interop.yml). PR pushes
trigger it; workflow dispatch is also supported. Each job builds the actual EL,
restores/builds the exact independent CL, executes a network, independently admits
artifacts, verifies owned cleanup and retains success/failure diagnostics.

From the repository root, run native/harness checks:

```bash
env -u GOROOT GOFLAGS=-p=4 go -C pkg test -json ./... -timeout=15m -count=1 > /tmp/hegota-native.jsonl
env -u GOROOT GOFLAGS=-p=4 go -C pkg test -race ./cmd/hegota-feature-fixture -count=1
python3.14 -m unittest discover -s pkg/devnet/kurtosis/scripts -p 'test_*.py'
python3.14 -O -m unittest discover -s pkg/devnet/kurtosis/scripts -p 'test_*.py'
python3.14 -m unittest discover -s tools/hegota -p 'test_*.py'
python3.14 -O -m unittest discover -s tools/hegota -p 'test_*.py'
python3 tools/hegota/check.py
python3 tools/hegota/check_b.py
python3 tools/hegota/check_c.py
python3 tools/hegota/check_d.py
python3 tools/hegota/check_e.py
```

Source checks require the initialized read-only EIPs/consensus-specs at selected
revisions. Never move pins or change expected oracles merely to make checks pass.
Harness unit tests are not real-devnet evidence.

With Docker/Kurtosis and the pinned CL already built, run a feature profile.
`PACKAGE_DIR` must be a clean checkout of the exact package revision above:

```bash
PROFILE=base
SOURCE_REVISION=$(git rev-parse HEAD)
docker build -f tools/hegota/Dockerfile.interop --build-arg SOURCE_REVISION="$SOURCE_REVISION" -t eth2030:frame-control .
docker build -f pkg/devnet/kurtosis/qualification/Dockerfile.hegota-features --build-arg FEATURE_PROFILE="$PROFILE" -t "eth2030:feature-$PROFILE" .
env -u GOROOT go -C pkg build -o /tmp/hegota-feature-fixture ./cmd/hegota-feature-fixture
env -u GOROOT go -C pkg build -tags goethkzg -o /tmp/send-frame ./cmd/send-frame
python3 pkg/devnet/kurtosis/scripts/run-hegota-features.py --profile "$PROFILE" --package "$PACKAGE_DIR" --fixture-tool /tmp/hegota-feature-fixture --frame-tool /tmp/send-frame --output "/tmp/hegota-$PROFILE-$SOURCE_REVISION"
```

Repeat for the five feature profiles; the workflow separately runs `heze` and
`history`. Output directories must be new. Other active devnets cause preflight
refusal. Only unique owned enclaves are removed. Restart pauses both validators
and preserves matching verified heads; live-chain catchup remains unqualified.

## Evidence and blockers

Feature outputs include `evidence.json`, `features.json`, per-case records, both
actual Engine journals, finality checkpoints, restart results and independent
`admission.json`. Feature schema 2 saves both peer readbacks, exact fixture/CLI
roles, rejection observations and per-case restart data. Independent `admit`
requires a freshly compiled fixture manifest as its final argument. It rechecks
fees, balances, state, nonce domains and rollback/adoption/recovery, including
the reverting contract's own preseeded slot. Admission rejects missing/duplicate cases, wrong source/profile,
missing peer verdicts/negative controls, stale or optimistic finality, lost CLI
receipts and incomplete cleanup. Raw launch logs may contain ephemeral devnet
authentication material; never copy credentials into review prose or print them.
Finality binds each exact tested payload hash to finalized, non-optimistic beacon
bids from both CLs and to both EL finalized heights. A later finalized slot alone
is insufficient. Recent-root consumers wait until the publication slot is strictly
older than both canonical heads, as the selected public-admission predicate requires.

Heze and history schema-2 admission also re-evaluate their retained raw controls;
workflow summary assertions are insufficient. The history runner additionally
requires `--fixture-tool` pointing to the compiled `hegota-feature-fixture` to
extract canonical bytes from pooled blob submissions with the native codec.
The history lane preserves original signed bytes, commitments, envelopes and
actual historical state. A trusted checkpoint alone is not envelope backfill.
Current results and run identities are recorded after execution, including
failed attempts; old hosted evidence is not relabeled for new source.

Heze PQ-byte sampling retains an eight-slot minimum and a 32-slot maximum to
wait for actual post-restart callbacks and signed peer events. At least eight
samples per producer direction and 32 total are still required. Readiness
polling can wait for pending peer messages; final admission always rejects a
missing authenticated source message, altered bytes or invalid clock binding.
Raw SSE observations and Engine journals are saved before final admission,
including on collection/admission failure. An empty or one-sided source is not
qualified, and a missing source callback is not proof of peer packet loss.

C01/C02, C03 lifecycle, C04 omitted witnesses, enforcing Profile 2, aggregate
proof composition and canonical-paymaster standardization remain as documented
in [NORMATIVE_SCOPE.md](NORMATIVE_SCOPE.md). Optional direct PQ vectors and
RPC/gossip/import gates retain native coverage until a compatible independent
CL/transport profile is selected. This is not all-feature public-release approval.

## Legacy smoke audit

The old 40-profile runner could report PASS despite missing RPC/verifiers or
absent feature stimulus. It now rejects unknown/missing inputs, labels success
`SMOKE_PASS` and uses unique owned enclaves. Its README's unsourced PASS table
is reclassified as unqualified smoke descriptions. An empty or skipped assertion
cannot qualify a feature.

Frame smoke now fails with no included Frame, unsupported type, missing malformed
submission error or wrong/missing receipt type/payer. IL smoke delegates to actual
signed-list/two-pair verification. Absence of an obsolete error log is not an
omission test: VALID/false is a legitimate negative result. Other historical
research-profile scripts remain smoke-only and do not establish Hegota conformance.
The historical assertion-based FCR reference now refuses optimized Python;
parent/cycle validation also survives `-O`. Disabling Python assertions must
never turn an independent reference check into an unchecked success.
