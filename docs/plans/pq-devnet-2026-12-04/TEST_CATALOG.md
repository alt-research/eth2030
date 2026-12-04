# PQ devnet user-behavior and integration test catalog

4 December 2026. This baseline contains **240** designed cases, all currently **not_run**. It is not a pass record. The authoritative data is [test-catalog.json](test-catalog.json).

P0: mandatory correctness/security acceptance for the claimed feature. P1: measurements, also mandatory when publishing the associated performance or scale claims. Profiles define applicability, not proposals to stack onto one network; select the subset of roles/schemes actually exercised. Keep unresolved upstream gates blocked_by_spec rather than using skip to turn a combined network green.

Every case inherits the [shared evidence and trust requirements](RUN_SCRIPTS.md#evidence-and-trust). JSON lists complete evidence requirements, owner, phase, source IDs, profiles and gates. New harnesses should emit independent evidence under these IDs. Sources are reading references, not permission to compose all candidates simultaneously.

Common parameterization: correct/wrong keys, messages, domains, chains/forks and nonces; zero/boundary amounts; N-1/N/N+1 lengths and gas; valid/invalid/unknown/missing proofs; cold/warm state and native/cgo/no backend; and both sides of relevant fork boundaries. Run only dimensions applicable to the case; invalid controls must not hit the wrong rejection layer.

Common network evidence: raw bytes/hashes, explicit profile, actual Engine/CL processing, canonical blocks/receipts/state and independent finality. Recovery/reorg claims require a deterministic fault schedule proving the event actually occurred.

## BASE: Versions, trust boundaries and acceptance entry points (12 cases)

Owner: `integration/security`. Profiles: `pq-el`, `pq-agg`, `pq-cl`, `pq-dc`, `pq-da`, `combined`, `algorithm-lab`. Phase: `D0`.

Sources: `PROJECT`, `EIP-8141`, `PR-12787`, `EIP-8530`, `PR-12566`, `PR-12604`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-BASE-001 · Reproducible network manifest | P0 Positive · Node operator | Build and launch from a clean directory using the manifest | All source, image, genesis, chain ID, fork and verifier-parameter hashes agree |
| PQ-BASE-002 · Cross-profile rejection | P0 Negative · Node operator | Connect another network's transaction, proof or database to the current node | Reject at an explicit version boundary; do not try multiple decoders and accept whichever succeeds |
| PQ-BASE-003 · Empty chains cannot qualify | P0 Negative · Test maintainer | Run a workload containing only empty blocks or zero PQ frames | Fail acceptance for the relevant feature; chain growth cannot substitute for it |
| PQ-BASE-004 · Fake-prover control | P0 Negative · Reviewer | Substitute an always-true provider, a nonzero hash or a provider returning only success | Deep invalid-proof controls must fail; the network cannot report the target feature passed |
| PQ-BASE-005 · Missing backend | P0 Negative · Node operator | Remove a required verifier, dynamic library or sidecar | Report unavailable/unsupported and block the affected release; do not fabricate validity or use classic fallback |
| PQ-BASE-006 · Unique and complete evidence | P0 Invariant · Reviewer | Delete, replay, truncate or mix test events from an old head | Admission rejects missing entries and duplicate lifecycles and retains the first failure |
| PQ-BASE-007 · Independent client identities | P0 Invariant · Reviewer | Audit the source and implementation origins of both EL/CL clients | Two instances of the same implementation establish replica consistency only, not independent-client interoperability |
| PQ-BASE-008 · Correct rejection layer | P0 Negative · Test maintainer | Recompute outer hashes for an invalid proof and compare against a valid control | The invalid sample reaches and is rejected by the target verifier; connection failures and crashes are not valid rejection evidence |
| PQ-BASE-009 · Cryptographic dependency inventory | P0 Invariant · Security reviewer | Enumerate actual algorithms for accounts, admins, CL, DA, bridges, provers and TLS | Every trust edge records algorithm, parameters, implementation, version and remaining classical dependencies |
| PQ-BASE-010 · User-facing state labels | P0 Invariant · Wallet user | Observe pending/included/available/confirmed/finalized states | Labels derive from real node evidence; confirmed must not be presented as finalized |
| PQ-BASE-011 · Independent public evidence readmission | P0 Invariant · Third party | Recheck hashes, claims, proofs and receipts using only published nonsecret materials | Readmission binds the same source and network without trusting a success boolean |
| PQ-BASE-012 · Blocked work cannot be skipped | P0 Negative · Test maintainer | Disable a claimed core profile or remove fixtures | Show blocked/unsupported/not_run; do not count it as complete or in the passing denominator |

## KEY: Key generation, signers and backups (16 cases)

Owner: `wallet/CL-key-tools`. Profiles: `pq-el`, `pq-cl`, `pq-dc`, `combined`, `algorithm-lab`. Phase: `D1`.

Sources: `ERC-8517`, `ERC-8519`, `EIP-8310`, `EIP-8530`, `PROJECT`. Gates: `G09`, `G11`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-KEY-001 · Fresh PQ user account | P0 Positive · Wallet user | Generate a real key for the selected PQ scheme, create an account and check its address/public-key commitment | Address matches verifier policy and no demonstration seed is reused |
| PQ-KEY-002 · Independent deterministic derivation | P0 Positive · Custody-tool developer | Derive using two independent tools and fixed ERC-8517 vectors | Account/XMSS/VRF seeds and public roots agree byte for byte |
| PQ-KEY-003 · Network and role separation | P0 Negative · validator/builder keygen | Change network, account index or role for the same master seed | Derivations separate as specified and cross-role signatures cannot authorize |
| PQ-KEY-004 · Keystore interchange | P0 Positive · Validator operator | Import/export between two tools using the selected 8519 or 8310 format | Public keys, parameters, versions and encryption checks agree; distinct formats are not mixed |
| PQ-KEY-005 · Corruption and wrong passwords | P0 Negative · Wallet user | Modify ciphertext, checksum or version, or supply a wrong password | Reject explicitly without creating another usable identity or silently resetting state |
| PQ-KEY-006 · Signing-history recovery | P0 Failure/recovery · Validator operator | Restore seed, keystore and signing history, then resume duties | Available leaves never move backward; safely refuse signing under the selected specification if authoritative state is missing |
| PQ-KEY-007 · Duplicate signing across machines | P0 Negative · Staking pool | Ask two instances to sign different messages with the same key/leaf | Signer rejects conflicts and persists a record rather than relying only on eventual slashing |
| PQ-KEY-008 · Commit-before-sign crashes | P0 Failure/recovery · Remote-signer operator | Kill the process around state persistence and signature return | Restart does not reuse consumed leaves; idempotent retries follow the selected scheme |
| PQ-KEY-009 · Remote signer permissions | P0 Invariant · Custodian | Request an unauthorized network, role, key, domain or duty | Signer rejects unauthorized requests and logs reveal no seed/secret key |
| PQ-KEY-010 · Offline signing round trip | P0 Positive · Wallet user | Display and sign on an offline device; broadcast only from an online device | Displayed content matches signed bytes and broadcasting requires no online private key |
| PQ-KEY-011 · Unsupported hardware algorithms | P0 Negative · Hardware-wallet user | Request a PQ signature the hardware does not implement | Report unsupported explicitly; never silently substitute P256/ECDSA |
| PQ-KEY-012 · Lost device | P0 Failure/recovery · Wallet user | Replace the device and key through an explicit recovery policy | Assets and authority survive; the old device cannot satisfy the new policy |
| PQ-KEY-013 · No secret-material disclosure | P0 Invariant · Security reviewer | Inspect CLI arguments, logs, metrics, bundles and explorer | Publish only public keys/signatures/proofs; seeds and keystore passwords never enter artifacts |
| PQ-KEY-014 · Wrong parameters and encodings | P0 Negative · Signature-library developer | Cross-feed historical Dilithium/Falcon, FIPS formats and leanSPHINCS data | Accept only manifest-selected parameters and wire formats; never guess from names |
| PQ-KEY-015 · Distinct algorithm families | P0 Invariant · Wallet developer | Display SLH-DSA, leanSPHINCS, leanXMSS and ML-DSA/FN-DSA capabilities | Each capability lists exact parameters and verifier; a KEM is not presented as a signature scheme |
| PQ-KEY-016 · Keygen and cache budgets | P1 Measurement · Node operator | Measure cold/warm keygen, XMSS tree/cache construction and memory | Record real costs, failure recovery and minimum resources without hiding precomputation outside latency figures |

## MIG: Account migration, key retirement and recovery (17 cases)

Owner: `wallet/native-EL/contracts`. Profiles: `pq-el`, `combined`. Phase: `D1`.

Sources: `EIP-8141`, `PR-12714`, `PR-12803`, `EIP-8298`, `EIP-8151`, `EIP-8425`, `PROJECT`. Gates: `G03`, `G04`, `G10`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-MIG-001 · Same-address migration of an empty-code EOA | P0 Positive · Existing user | Convert an empty-code EOA into a PQ-controlled account under the selected migration profile | Same-address assets remain usable; code, nonce and storage match the reference |
| PQ-MIG-002 · Same-address migration with existing assets | P0 Positive · Existing user | Migrate an account holding ETH, tokens, NFTs and allowances | Balances, ownership and the authorization graph remain complete; reassess each old authority |
| PQ-MIG-003 · Migration of a 7702-delegated account | P0 Positive · Wallet user | Migrate an existing delegation to the selected PQ wallet | Change code only as the selected proposal permits; account identity and domain bindings are correct |
| PQ-MIG-004 · Permanent-delegation candidate | P0 Negative · Wallet developer | Test set-key target, length and authority in an isolated #12803 profile | Retirement requires properly deployed regular code; do not assume combination with PROOF/deferred adoption |
| PQ-MIG-005 · Direct spending with the old key | P0 Negative · Simulated holder of a compromised old key | Send a legacy transaction signed with a valid old ECDSA key after migration | Selected retirement rules reject it without changing balances or control |
| PQ-MIG-006 · Redelegation with the old key | P0 Negative · Simulated holder of a compromised old key | Use an old 7702 authorization or replay an old migration tuple | Cannot restore ECDSA control or redirect to attacker code |
| PQ-MIG-007 · Legacy ecrecover bypass | P0 Negative · DApp and attacker | Request authorization through 8151 raw-code/code-class paths after migration | Behavior follows the locked fork's state/charging rules and cannot bypass PQ policy |
| PQ-MIG-008 · Distinct protocol-verifier semantics | P0 Negative · EL developer | Compare the pure protocol secp verifier and stateful ecRecover on the same input | Do not apply one path's state rules to the other |
| PQ-MIG-009 · PQ key rotation | P0 Positive · Wallet user | Rotate PQ key A to B using the current authorization policy | B works; new authorizations from A and expired sessions fail; nonce/history stay consistent |
| PQ-MIG-010 · Recovery-authority backdoors | P0 Negative · Security reviewer | Enumerate guardian, owner, module, proxy-admin and upgrade powers | A PQ-only claim permits no single old ECC key to reset control |
| PQ-MIG-011 · Recovery to a new PQ policy | P0 Positive · User who lost the primary key | Recover under an explicit guardian/threshold/timelock policy | Migration requires the original rules; recovery cannot reopen retired ECDSA paths |
| PQ-MIG-012 · Failed migration rollback | P0 Negative · Wallet user | Trigger revert/OOG or a deferred-adoption conflict during migration | Code, pending code, keys, fees and nonces settle at selected boundaries without partial migration |
| PQ-MIG-013 · Reorg across migration | P0 Failure/recovery · Node and user | Force the migration block out, then legally reinclude it | Authority, code, nonce, BAL and indexers roll back and recover together |
| PQ-MIG-014 · Restart and sync after migration | P0 Failure/recovery · Node operator | Restart a node and sync migrated state from another implementation | Missing adopted code is fetched correctly; state root and PQ control agree |
| PQ-MIG-015 · Algorithm-compromise drill | P0 Invariant · Security team | Assume the old signer private key is known and execute predefined emergency PQ rotation | Attacker cannot use retired paths; record the recovery window without claiming an actual ECDSA break |
| PQ-MIG-016 · Unspecified Q-day freeze rules | P0 Negative · Protocol researcher | Check completeness of 8425 cutoff/ownership/recovery algorithms | Keep undefined recovery rules blocked_by_spec; a local proof stub cannot unlock accounts |
| PQ-MIG-017 · Independent recovery trust | P0 Invariant · Security reviewer | Compromise one signature scheme or primary key in a simulation and inspect every recovery authority | Recovery uses only independent paths still trusted under original rules; do not promise unconditional lossless recovery if all authority is compromised |

## TX: Transactions, fees, nonces and native execution (20 cases)

Owner: `native-EL/wallet/txpool`. Profiles: `pq-el`, `pq-agg`, `combined`. Phase: `D1`.

Sources: `PR-12714`, `EIP-8250`, `EIP-8272`, `EIP-8141`, `PROJECT`. Gates: `G01`, `G02`, `G03`, `G04`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-TX-001 · PQ ETH transfers | P0 Positive · Wallet user | Transfer to EOA and contract accounts using real PQ signatures | Received amounts, sender/payer, nonce, gas and receipts match the reference |
| PQ-TX-002 · Deployment and first operation | P0 Positive · New wallet user | Deploy an account and perform its first action in the same transaction where permitted | Deployment exceptions, authorization and charging follow prefix rules; no front-running account takeover |
| PQ-TX-003 · Complete signature binding | P0 Negative · Security tester | Mutate chain, nonce, fees, gas, target, value and calldata separately | Every control rejects at its specified layer without unauthorized state/balance changes |
| PQ-TX-004 · Missing authorization and wrong claims | P0 Negative · Attacker | Supply a valid PQ signature with a wrong key/message/verifier, or withhold wallet APPROVE | Authorized body must not execute; successful aggregation cannot supply missing account authority |
| PQ-TX-005 · Canonical and explicit messages | P0 Positive · Wallet developer | Sign canonical/default and permitted explicit claims separately under the selected profile | HASCLAIM matches verifier/key/message completely with no implicit authorization |
| PQ-TX-006 · Unauthorized pure context | P0 Negative · Malicious contract verifier | Read forbidden context/state or call prohibited targets | Pure verifier halts correctly; a successful ordinary STATICCALL does not establish pure-context validity |
| PQ-TX-007 · Dual gas pools and full proof charging | P0 Invariant · Wallet and EL | Exhaust execution/state budgets separately and compare inline/aggregated proofs | No cross-budget overspending; proofs are charged as specified and aggregation invents no fee discount |
| PQ-TX-008 · Failed-body settlement | P0 Failure/recovery · DApp user | After valid verification, write state/emit logs and then revert the body | Failed-body storage/logs roll back while permitted nonce/fee settlement remains |
| PQ-TX-009 · Atomic batch rollback | P0 Failure/recovery · DApp user | Fail a later step in a multi-frame approve/swap/transfer | All effects inside the atomic boundary roll back without leftover allowance or partial transfers |
| PQ-TX-010 · Sponsored fees | P0 Positive · User without ETH | Complete a PQ operation through the selected paymaster flow | Correct payer actually pays; sender funds and reservations match recorded outcomes |
| PQ-TX-011 · Sponsorship oversubscription and replacement | P0 Negative · Paymaster operator | Submit concurrently, replace, evict or withdraw until total reservations would exceed balance | Reservations/releases are atomic without overspending; invalidation/reorg cannot leak reservations |
| PQ-TX-012 · Intersecting and disjoint keyed nonces | P0 Positive · Wallet user | Submit legal sequences using intersecting/disjoint key sets | Independent domains and shared sequences are consumed under selected 8250 rules; do not automatically relax one-public-pending-transaction-per-sender policy |
| PQ-TX-013 · Single-use keys and replay | P0 Negative · Attacker | Repeat a used key, old sequence or complete confirmed transaction | Reject accurately; a different aggregate wrapper cannot consume it again |
| PQ-TX-014 · Pool/block rule separation | P0 Invariant · builder | Construct a private transaction valid under consensus but outside public-pool policy | Pool may reject it; importer must not automatically treat policy failure as consensus invalidity |
| PQ-TX-015 · Expiry and recent roots | P0 Positive · Wallet user | Use a valid expiry and a published root at a specified slot | Prefix order, end-to-end slot handling, windows and root reads match composition fixtures |
| PQ-TX-016 · Expired and orphaned roots | P0 Negative · Wallet user | Submit expired, future or reorged-out root references | Rejection reaches the intended prefix check; do not infer slot from timestamp |
| PQ-TX-017 · Simulation and estimation | P0 Positive · Wallet and DApp | Call eth_call/estimateGas/trace for successful, failing and sponsored transactions | Estimates cover real PQ verification and dual gas; simulation consumes no real nonce/leaf state |
| PQ-TX-018 · Receipts and historical RPC | P0 Invariant · Explorer user | Compare transaction/receipt/raw/trace queries across two nodes and after restart | Full bytes, indexes, payer, logs, fees, roots and canonical state agree |
| PQ-TX-019 · User-authorized fee replacement | P0 Positive · Wallet user | Explicitly authorize fee changes, re-sign a pending PQ transaction and observe replacement | New hash and authorization are visible; reservations/nonces follow selected policy and are not presented as original-byte reorg recovery |
| PQ-TX-020 · Cancellation of unconfirmed transactions | P0 Positive · Wallet user | Cancel a pending intent with an explicitly authorized replacement using the same nonce under selected rules | Show actual competition/canonical inclusion; cannot cancel finalized operations or treat local pool removal as onchain success |

## APP: Contract and DApp user behavior (30 cases)

Owner: `contracts/wallet/application-QA`. Profiles: `pq-el`, `combined`. Phase: `D1`.

Sources: `ERC-1271`, `EIP-712`, `ERC-2612`, `ERC-4337`, `ERC-6492`, `PR-12714`, `PROJECT`. Gates: `G04`, `G10`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-APP-001 · ERC20 transfers and approvals | P0 Positive · Token user | Use a PQ wallet for transfer/approve/transferFrom and revoke allowance | Sender identity, events, balances and allowances are correct |
| PQ-APP-002 · Legacy permit incompatibility | P0 Negative · Token user | Use a PQ smart account on an ERC2612 path with hard-coded ecrecover | Report unsupported or use a validated adapter; never report fabricated success |
| PQ-APP-003 · 1271-aware permits | P0 Positive · DApp user | Submit a PQ permit to a version explicitly supporting contract signatures | Bind magic value, domain, nonce, deadline, amount and spender |
| PQ-APP-004 · Onchain approval alternative | P0 Positive · DEX user | Use ordinary approval then swap in a DApp without PQ permits | Assets remain usable; UI explains both transaction fees and authority scope |
| PQ-APP-005 · NFT receiver callbacks | P0 Positive · NFT user | Mint/transfer/safeTransfer ERC721 assets to a PQ wallet | Receiver authorization and callbacks work without incorrect EOA assumptions |
| PQ-APP-006 · Multi-asset batch transfers | P0 Positive · Game user | Execute ERC1155 batches and callbacks through a PQ wallet | Every token/amount matches; failure loses no partial assets |
| PQ-APP-007 · Contract and factory deployment | P0 Positive · Developer | Deploy through CREATE/CREATE2/factory from a PQ wallet | Deployer/owner, address, initcode and events are correct |
| PQ-APP-008 · Multisig accounts | P0 Positive · Team wallet | Configure m-of-n independent PQ signers and execute an operation | Count independent authorized keys; duplicate signers or repeated aggregate claims do not count as extra votes |
| PQ-APP-009 · Hybrid AND policy | P0 Negative · High-value account | Supply only the classical or only the PQ signature to a policy claiming AND | Neither signature alone authorizes; UI does not present OR policy as equally secure |
| PQ-APP-010 · Session keys and limits | P0 Positive · Automation user | Create a scoped PQ session limiting target/amount/expiry, then revoke it | Unauthorized, over-budget, expired and post-revocation actions fail |
| PQ-APP-011 · Typed-data messages | P0 Positive · Wallet user | Sign and inspect EIP712 domain, chain, contract and message | Displayed content matches signed digest; typed data is not treated as an algorithm |
| PQ-APP-012 · Login-signature isolation | P0 Negative · Website user | Reuse a login challenge for a transaction, order or another website | Domain/purpose/nonce bindings prevent cross-purpose replay |
| PQ-APP-013 · Invalid ERC1271 returns | P0 Negative · Malicious signer | Return non-magic data, revert, short data or exhaust gas in a verifier | Relying contract rejects; nonzero return or call success is not signature validity |
| PQ-APP-014 · Complete DEX lifecycle | P0 Positive · DEX user | Approve, swap, add/remove LP liquidity and redeem assets | Balance conservation, slippage/price limits, receiver and events agree |
| PQ-APP-015 · Offline orders and Permit2 | P0 Negative · Transaction user | Test current ECDSA-only and PQ-aware deployed order paths separately | No bypass on legacy paths; adapter binds every order field and cancellation nonce |
| PQ-APP-016 · Lending and liquidation | P0 Positive · Lending user | Deposit collateral, borrow, repay, withdraw and trigger controlled liquidation | Authority and solvency state are correct; list oracle-signature dependencies separately |
| PQ-APP-017 · ERC4626 vault | P0 Positive · Vault depositor | Deposit/mint/withdraw/redeem and check allowance | Shares/assets, receiver, rounding and events match the reference |
| PQ-APP-018 · Governance and timelocks | P0 Positive · DAO member | Vote with PQ authorization, delegate, queue and execute governance actions | Old signatures cannot forge voting power, nonce, expiry or timelock authorization |
| PQ-APP-019 · Overlooked proxy administrators | P0 Negative · Security reviewer | Use old admin/implementation-owner/guardian authority to upgrade a PQ wallet or DApp | A PQ-only claim permits no single old ECC admin to change control logic |
| PQ-APP-020 · Approve-and-swap batching | P0 Positive · Wallet user | Execute a multi-action batch normally and with an injected mid-batch failure | Complete events agree on success; failure rolls back at selected atomic boundaries |
| PQ-APP-021 · Reentrancy and code adoption | P0 Negative · Malicious contract | Observe migration and pending code through receivers/DELEGATECALL/reentrancy | Old/new code visibility follows selected migration rules without intermediate account takeover |
| PQ-APP-022 · Contract-sponsored gas | P0 Positive · Merchant user | Pay fees through a PQ sponsor/policy and execute business actions | Charging, refunds, business failures and authority limits are traceable |
| PQ-APP-023 · Legacy oracle signatures | P0 Negative · Oracle consumer | Have a tester knowing the old signer key update a price feed | A PQ-only oracle rejects; unmigrated oracles are labeled classical dependencies |
| PQ-APP-024 · Bridge finality dependencies | P0 Negative · Cross-chain user | Submit an old BLS light-client or unverified replacement checkpoint to a bridge | PQ L1 wallet status does not automatically authorize it; disclose whether the bridge is currently PQ |
| PQ-APP-025 · L2 deposits and withdrawals | P0 Positive · Rollup user | Execute deposit, message consumption and withdrawal/finality verification | Separate evidence for bridge admins, DA, L1/L2 proofs and account algorithms; no merged security label |
| PQ-APP-026 · Classical-curve ZK verifier | P0 Negative · Privacy-application user | Complete an operation through Groth16/curve-recursive proof paths | Functionality may regress normally, but disclose proof dependencies; do not claim the entire application is PQ |
| PQ-APP-027 · UI/explorer consistency | P0 Invariant · Demo user | Inspect submitted, failed, reorged, recovered and finalized operations | Amounts, authority, gas, algorithms/profiles and canonical receipts agree |
| PQ-APP-028 · Legacy gas/signature-size assumptions | P0 Negative · DApp developer | Send real long PQ signatures and cold verifiers through hard-coded gas paths | Identify OOG/unsupported lengths; do not truncate signatures or weaken verification for compatibility |
| PQ-APP-029 · Undeployed-account signature validation | P0 Positive · DApp and wallet | If ERC6492 is supported, validate real factory/initcode-wrapped counterfactual signatures | Deployment and 1271 authority bind correctly; wrong factory/owner/signature cannot authorize; otherwise mark capability unsupported |
| PQ-APP-030 · ERC4337 compatibility adapter | P0 Positive · Wallet and bundler | If supported, execute PQ UserOperations through actual EntryPoint, bundler and paymaster | Check version-specific signature/nonce/gas; ordinary FrameTx success is not UserOperation success; disclose lack of support |

## AGG: Real EIP-8288 aggregation paths (20 cases)

Owner: `aggregation/native-EL/CL`. Profiles: `pq-agg`, `combined`. Phase: `D2`.

Sources: `PR-12787`, `PR-12714`, `PR-12784`, `ENGINE-1028`, `CL-5858`, `PROJECT`. Gates: `G01`, `G02`, `G03`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-AGG-001 · Real signatures to exact sets | P0 Positive · Aggregator | Aggregate multiple freshly generated real leanSPHINCS claims | Independent verifier checks the exact deduplicated set of specified scheme/key/message claims |
| PQ-AGG-002 · Forged signatures and wrong keys | P0 Negative · Attacker | Mutate a valid signature or substitute another valid but unauthorized public key | Prover/verifier or account authority rejects accurately; no accept-all path |
| PQ-AGG-003 · Shared-claim deduplication | P0 Positive · builder | Share one real claim across multiple frames/transactions | Dependency set deduplicates correctly without dropping account/body obligations |
| PQ-AGG-004 · Superset/subset proofs | P0 Negative · Attacker | Supply a proof containing an extra claim, missing a claim or belonging to another block | Cannot satisfy the current block's exact statement |
| PQ-AGG-005 · Recursive merging | P0 Positive · Aggregator | Merge multiple child aggregates and new raw signatures | Result verifies the exact union; record recursion shape and actual proving |
| PQ-AGG-006 · Real pruning | P0 Positive · builder | Remove claims for unselected transactions and prove again | Remaining exact set is valid; changing metadata/digest alone is insufficient |
| PQ-AGG-007 · Incorrect shared-dependency removal | P0 Negative · builder | Prune a transaction while another stripped frame still needs its claim | Removing the shared dependency must cause rejection |
| PQ-AGG-008 · Full/stripped round trip | P0 Positive · Wallet and node | Encode, propagate and reconstruct fully/partially stripped transactions | Selected-spec signature hash, ID, gas, length and execution remain equivalent; unresolved ID gate cannot be skipped |
| PQ-AGG-009 · Proofs ineligible for stripping | P0 Negative · Attacker | Strip committed/readable proofs or proofs for an unselected protocol verifier | Selected composition rejects; similar key/message values cannot substitute different verifier semantics |
| PQ-AGG-010 · Inline obligations remain | P0 Invariant · Attacker | Supply a valid stripped aggregate while corrupting another inline proof | Entire transaction/block remains invalid; successful aggregate relation is not successful authorization |
| PQ-AGG-011 · Blocks without stripped proofs | P0 Positive · builder | Construct a block containing complete inline proofs | Handle empty dependency proofs under the selected specification without requiring useless proofs or accepting garbage |
| PQ-AGG-012 · Reserved schemes and unknown versions | P0 Negative · Node | Supply a disabled scheme, XMSS or wrong proof protocol | Reject or mark unsupported; CL XMSS cannot enter a SPHINCS-only EL set |
| PQ-AGG-013 · Proof resource boundaries | P0 Negative · Malicious peer | Supply lengths N-1/N/N+1, truncation, prefix garbage and excess claims | Reject within specified cost bounds before unbounded allocation or expensive verification |
| PQ-AGG-014 · Builder to importer | P0 Positive · Block builder | Place a real proof in block commitments/payload and import through another EL | Same bytes/claims produce identical transaction/receipt/state roots and header hash |
| PQ-AGG-015 · Engine to CL history | P0 Positive · CL operator | Round-trip proofs through selected get/newPayload and body/history APIs | Proofs and commitments survive; CL/EL perform required verification before returning VALID |
| PQ-AGG-016 · Commitment/proof mismatch | P0 Negative · Attacker | Mutate dependency hash, proof hash, proof bytes or body separately | Target checks reject; verify rejection ordering against selected fixtures |
| PQ-AGG-017 · Missing proofs and backend failure | P0 Negative · Node operator | Remove a required aggregate or interrupt verification | Never return unverified VALID; local unavailability is not a proved consensus INVALID verdict |
| PQ-AGG-018 · Prover misses its deadline | P0 Failure/recovery · builder | Exhaust prover queues and attempt complete inline transactions | Use inline only if rules permit and original witnesses are available; no successful block with missing required proofs |
| PQ-AGG-019 · Measured aggregation benefits | P1 Measurement · Performance tester | Compare inline and aggregated network paths for the same real workload | Report bandwidth, proof size, proving/verification time and fees separately; fewer bytes do not automatically mean less gas |
| PQ-AGG-020 · Reorg after aggregation | P0 Failure/recovery · Node and user | Reorg transactions out/reselect them, then rebuild the exact dependency proof | Shared claims, pool, proof commitments, fees and canonical receipts update consistently |

## NET: P2P, sync and proof availability (17 cases)

Owner: `EL-P2P/CL/engine`. Profiles: `pq-agg`, `pq-cl`, `pq-dc`, `pq-da`, `combined`. Phase: `D2`.

Sources: `PR-12784`, `EIP-8512`, `ENGINE-1028`, `CL-5858`, `EIP-8530`, `PROJECT`. Gates: `G01`, `G02`, `G08`, `G09`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-NET-001 · Two-implementation transaction propagation | P0 Positive · Wallet and peer | Propagate a complete PQ transaction across independent ELs through inclusion | Hash/bytes/signature/claim match the target profile; announcement alone is insufficient |
| PQ-NET-002 · Aggregate-only propagation | P0 Positive · Mempool node | Propagate aggregates and member transactions under selected 8437 | Receiver validates the actual statement before admission; required proofs are available |
| PQ-NET-003 · Wrong members or missing witnesses | P0 Negative · Malicious peer | Send mismatched member lists, unknown transactions or missing original proofs | Do not mark transactions verified/reconstructible; preserve explicit fetch/rejection status |
| PQ-NET-004 · Cross-network replay and downgrade | P0 Negative · Malicious peer | Forge fork ID/protocol version or fall back to an old wire format | Reject at handshake/decoding boundaries without implicit negotiation to an unsafe algorithm |
| PQ-NET-005 · Duplicates and flooding | P0 Negative · Malicious peer | Repeatedly announce identical transactions/proofs and send large invalid messages | Deduplication, rate limits and bounded queues work; legitimate-user service remains measurable |
| PQ-NET-006 · Late-joining node | P0 Positive · Node user | Join after historical PQ-aggregate transactions and perform full sync | Actually verify historical proofs/state to the same finalized chain instead of trusting remote height |
| PQ-NET-007 · Archive round trip | P0 Positive · Archive service | Request complete/stripped blocks, proofs, receipts and raw transactions across implementations | Returned objects match commitments and semantics; unreconstructible objects are not called complete transactions |
| PQ-NET-008 · Premature proof pruning | P0 Negative · Archive and CL | Delete proofs within selected retention/weak-subjectivity windows | Required verification remains serviceable; missing proofs block affected sync/release claims |
| PQ-NET-009 · EL/CL restart and catch-up | P0 Failure/recovery · Node operator | Restart EL and CL separately, then catch up after both lag | Configuration, validated markers, finality and proofs recover without silently restoring trust |
| PQ-NET-010 · Short reorg and pool reservations | P0 Failure/recovery · Node operator | Force rollback of an included transaction and propagate it again | Original bytes reenter pool/block; nonce and payer reservations roll back atomically |
| PQ-NET-011 · Finalized rewind | P0 Negative · Malicious upstream or faulty CL | Submit fork choice conflicting with finalized history | EL/CL reject at established boundaries; state cannot rewind |
| PQ-NET-012 · Header/body/requests/BAL binding | P0 Invariant · Interoperability tester | Compare cross-implementation build/import/sync results | Every root, slot, request and BAL matches selected-fork encoding |
| PQ-NET-013 · Asynchronous proof arrival | P0 Negative · Network operator | Send header/body before a delayed proof, then reverse arrival order | Enter the correct state only after verification/availability conditions hold; do not assume finality first |
| PQ-NET-014 · Packet-loss/latency budgets | P1 Measurement · Network operator | Apply bandwidth limits, delay and jitter to real signatures/proofs | Report propagation, retransmission, peer costs and finality lag rather than substituting localhost figures |
| PQ-NET-015 · Per-block dependency-proof requests | P0 Positive · Syncing node | Send selected-8512 GetDependencyProofs and reorder local task completion | Match by request ID and requested position; truncated responses cover a prefix only, with remaining entries unserved |
| PQ-NET-016 · Empty proof versus unavailable proof | P0 Negative · Syncing node | Compare an empty proof for a truly dependency-free block against an empty reply for a block with dependencies | Distinguish using header commitments; fetch from another peer on unavailability without labeling it verified or a malicious proof |
| PQ-NET-017 · Proof-response boundaries | P0 Negative · Malicious peer | Supply excess entries, wrong hashes, oversized individual proofs and varying batch sizes | Reject under selected bounds/wire rules; soft response limits are not individual-proof consensus limits |

## REG: Validator and builder PQ preregistration (12 cases)

Owner: `EL-requests/CL/key-tools`. Profiles: `pq-cl`, `pq-dc`, `combined`. Phase: `D3`.

Sources: `EIP-8483`, `EIP-8450`, `EIP-8205`, `EIP-7685`, `PQ-beacon-chain`, `PROJECT`. Gates: `G05`, `G06`, `G09`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-REG-001 · Validator-material registration | P0 Positive · Staking user | Submit real PoP and PQ/VRF material through selected 8483 | EL queue, request commitments, CL owner authority and registration record agree at every layer |
| PQ-REG-002 · Builder-material registration | P0 Positive · Builder operator | Submit the builder-specific format and consume requests | Builder authority, PoP and records remain distinct from validator format |
| PQ-REG-003 · Wrong PoP and chain | P0 Negative · Attacker | Mutate public key, PoP, BLS identity or chain binding | Reject at the specified layer; valid outer structure cannot register attacker material |
| PQ-REG-004 · Wrong withdrawal owner | P0 Negative · Attacker | Register from a non-withdrawal-authority address or a 0x00-credential path missing a required conversion | CL authority rules ignore/reject it; successful EL enqueue is not successful registration |
| PQ-REG-005 · Registration replacement | P0 Positive · Staking user | Replace registered material through an authorized address where permitted | Activation reads the last valid record determined by the selected transition |
| PQ-REG-006 · Registration is not activation | P0 Invariant · User and explorer | Inspect duties still using BLS after the preregistration fork | Show registered-but-inactive accurately; do not claim XMSS activation |
| PQ-REG-007 · Lengths, request types and formats | P0 Negative · EL operator | Supply short/long records, unknown tags, empty entries and misordered requests | Process strictly under fork-specific registry rules without widening MaxType to accept unknown types |
| PQ-REG-008 · Queue fees and capacity | P1 Measurement · Operator | Exercise preactivation backlog, fee queries, saturation and dequeue limits | Match selected bytecode/system-call costs, capacity and fees exactly |
| PQ-REG-009 · Absent/wrong deployment | P0 Negative · Node operator | Attempt registration at a wrong address, empty code or wrong bytecode | Failure is observable; ordinary call success is not PoP verification or completed registration |
| PQ-REG-010 · Registration-request reorg | P0 Failure/recovery · Staking user | Reorg blocks containing registration/replacement requests out and process again | EL queues, CL registry and authority roll back and replay together |
| PQ-REG-011 · Unregistered participants at the fork | P0 Positive · Staking pool | Mix registered/unregistered validators/builders in the selected 8530 transition | Exits, withdrawable delays, missed duties and safe stake follow that version |
| PQ-REG-012 · Competing registry isolation | P0 Invariant · Protocol developer | Select both 8450 and 8483 or present a genesis-only network as a migration test | Block startup/qualification claims; registration evidence cannot be mixed |

## CL: PQ Gasper and actual CL duties (20 cases)

Owner: `CL/validator/prover`. Profiles: `pq-cl`, `combined`. Phase: `D3`.

Sources: `EIP-8530`, `EIP-8292`, `PQ-beacon-chain`, `PQ-validator`, `PQ-builder`, `PQ-p2p-interface`, `PQ-fork-choice`, `PQ-fork`, `PROJECT`. Gates: `G05`, `G06`, `G09`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-CL-001 · PQ genesis launch | P0 Positive · Validator operator | Launch independent CL implementations with selected genesis PQ keys/VRF roots | Actual proposers and attesters use leanXMSS rather than old BLS duties |
| PQ-CL-002 · Upgrade from a BLS fork | P0 Positive · Validator operator | Perform a real PQ transition outside a genesis-only network | State, keys, duties, history and error handling match selected-fork fixtures |
| PQ-CL-003 · Complete duty inventory | P0 Invariant · CL reviewer | Enumerate proposal, attestation, RANDAO, exit, slashing, builder/PTC and every other enabled duty | Map each signed/unsigned operation to the specification with no undeclared BLS verification paths |
| PQ-CL-004 · Wrong key/domain/duty | P0 Negative · Malicious validator | Replay signatures across validators, slots, epochs, forks or message types | Real verifier rejects; checking a nonempty signature is insufficient |
| PQ-CL-005 · Scheduled-leaf binding | P0 Negative · Aggregator and reviewer | Aggregate the correct key/message with a wrong scheduled leaf | Acceptance requires actual circuit binding or an explicit specification change to the obligation; metadata labels are insufficient |
| PQ-CL-006 · 32/64-bit leaf boundaries | P0 Negative · CL developer | Cover maximum leaves, reserved ranges, conversions and overflow | No truncation, aliases or cross-duty reuse; reject according to selected library/spec ranges |
| PQ-CL-007 · VRF/RANDAO | P0 Positive · proposer | Use valid secrets/branches for registered roots and mutate slot/root as controls | Correct reveals pass; wrong branches/slots/roots reject |
| PQ-CL-008 · Aggregation committee | P0 Positive · aggregator | Verify committee assignments, participants and quorum/stake | Only actual authorized members count; duplicate public keys/indexes add no weight |
| PQ-CL-009 · Committee-stage rotation | P1 Measurement · Test operator | Run every enabled X_COMMITTEE_COUNTS stage from the manifest | Actual committee sizes match proving/merge data; experimental variables are not presented as mainnet constants |
| PQ-CL-010 · Real attestation STARK | P0 Positive · aggregator | Produce real attestations, aggregates and recursive merges from different CLs | Another implementation verifies the same public inputs; raw signature batches are not succinct proofs |
| PQ-CL-011 · Missing/extra votes and replayed proofs | P0 Negative · Malicious aggregator | Mutate signer set, weight, root or epoch, or reuse an old proof | Cannot establish a false quorum; slashing proofs must also match their obligations |
| PQ-CL-012 · Proof timeout and single-aggregate path | P0 Failure/recovery · proposer | Delay merges and exercise only specification-permitted bounded fallback | Build valid blocks solely under selected 8530 rules; no fabricated votes or verification bypass |
| PQ-CL-013 · Attacks on known aggregators | P0 Negative · Network operator | Isolate, delay or overload some aggregators | Forged proofs cannot break safety; record lost votes and finality/liveness degradation |
| PQ-CL-014 · Malicious proposals and bids | P0 Negative · builder/proposer | Mutate transactions, payload roots, bids, envelopes or associated signatures | Actual selected PQ-duty verification rejects; do not reuse unupgraded BLS checks |
| PQ-CL-015 · CL/sidecar failures | P0 Failure/recovery · Node operator | Stop prover, sidecar, VC and CL separately, then recover | Recover under the state machine without leaf reuse; missing proofs cannot retain a full-verification claim |
| PQ-CL-016 · Deposits/topups/withdrawals/exits | P0 Positive · Staking user | Verify new/old requests, pending deposits, topups, exits and withdrawals | Correct key encoding/migration rules prevent assignment to another validator |
| PQ-CL-017 · Pre/post-fork slashing | P0 Negative · Protocol tester | Submit pre-fork and post-fork offense evidence separately | Accept/reject under explicit profile rules without mixing DC and 8530 historical-evidence handling |
| PQ-CL-018 · Removed light client | P0 Invariant · Bridge and light-client user | Continue using the old sync-committee protocol across the PQ fork | Mark it invalid when no longer applicable; independently verify replacement-proof security assumptions |
| PQ-CL-019 · Reorg, catch-up and recovery | P0 Failure/recovery · CL user | Force short reorgs and resync after partitions under PQ duties | Honest nodes regain consistent state/finality without false finality or leaf rollback |
| PQ-CL-020 · Actual scale and hardware | P1 Measurement · Staking pool | Run sustained PQ duties at the claimed scale with independent keys and specified hardware | Record real active validators, weights, proof times, bandwidth and finality; a scale flag alone is insufficient |

## DC: PQ Decoupled Consensus (18 cases)

Owner: `CL/DC-research/validator`. Profiles: `pq-dc`, `combined`. Phase: `D4`.

Sources: `PR-12566`, `DC-beacon-chain`, `DC-fork-choice`, `DC-validator`, `DC-p2p-interface`, `PROJECT`. Gates: `G06`, `G07`, `G09`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-DC-001 · Complete PQ DC composition entry | P0 Invariant · Protocol developer | Check signatures, proofs and parameter mappings for both available-chain and finality paths | Without a complete composition remain blocked_by_spec; ordinary BLS DC is not PQ DC acceptance |
| PQ-DC-002 · Separate head/finality votes | P0 Positive · validator | Produce and propagate real PQ messages under two separate duties/schedules | Messages/domains are not interchangeable; only the corresponding path's handler consumes them |
| PQ-DC-003 · Received votes are not block inclusion | P0 Positive · Finality node | Receive a finality attestation, first omit it from blocks and then actually include it | Update chain state only on accepted-block inclusion as selected state transitions require |
| PQ-DC-004 · Confirmed versus finalized | P0 Invariant · Wallet user | Observe available confirmed tips and finality records | Display distinct states/assumptions; fast confirmation is not economic finality |
| PQ-DC-005 · Expired head votes | P0 Negative · Malicious peer | Withhold votes beyond the selected recent-vote/cutoff window, then release them | Expired weight cannot support a new valid head/confirmation |
| PQ-DC-006 · Cutoff/tick ordering | P0 Negative · Network tester | Send the same message around receipt-cutoff boundaries | Reference implementation and tested node agree on timely/late classification |
| PQ-DC-007 · View merge | P0 Positive · proposer | Carry specified proposer votes between two different network views | Parent/voting-head selection follows merge rules and frames |
| PQ-DC-008 · Fast/slow locks | P0 Positive · validator | Construct votes meeting/failing thresholds and advance time | Creation, expiry, unlocking and veto follow pinned parameters, not invented values |
| PQ-DC-009 · Equivocation and duplicate weight | P0 Negative · Malicious validator | Send conflicting same-slot head votes, duplicate identities or proofs | Handle conflicts under selected rules without duplicate weight or wrongly slashing honest signers |
| PQ-DC-010 · Finality quorum | P0 Positive · Validator set | Reach, fall short of or exceed selected target/timeout quorums | Logical height, justification and finalization update only under their respective conditions |
| PQ-DC-011 · Frame contests and viable trees | P0 Negative · Protocol tester | Construct two branches with competing justifications/frontiers | Fork-choice root, minimum height, viable heads and finality compatibility match fixtures |
| PQ-DC-012 · No legal voting source | P0 Negative · validator | Leave the available chain temporarily without a source satisfying fast-lock/frame conditions | Do not invent a finality attestation |
| PQ-DC-013 · Restart with locks | P0 Failure/recovery · Node operator | Restore finality, signing records, locks and confirmation after restart | Do not extend lock deadlines; respect the awake waiting period before resuming duties |
| PQ-DC-014 · Lock expiry does not remove finality restrictions | P0 Negative · validator | Attempt a conflicting finality signature after an available-chain lock expires | Persisted finality signing restrictions still apply |
| PQ-DC-015 · Partition and recovery | P0 Failure/recovery · Network operator | Inject faults under stated synchronous/asynchronous, awake and honest-stake assumptions | Test safety/liveness within applicable assumptions; outside them report degradation rather than invented guarantees |
| PQ-DC-016 · DC slashing and migration | P0 Invariant · Staking user | Exercise old FFG/new DC evidence and fork transitions | Unspecified parts remain blocked; do not copy another PQ Gasper version's rules |
| PQ-DC-017 · Aggregation off the critical path | P1 Measurement · Performance tester | Delay finality-proof and head-vote-proof paths and measure both | Measure actual decoupling, resources and finality; a research target is not a guaranteed fourfold speedup |
| PQ-DC-018 · PQ DC user lifecycle | P0 Positive · DApp user | Reach finality on DC after PQ signing, 8288, PQ DA and contract execution | Every layer actually executes with consistent hashes/claims/receipts/state; a missing layer fails the composition |

## DA: PQ data availability and rollup data (16 cases)

Owner: `DA/CL/rollup/EL`. Profiles: `pq-da`, `combined`. Phase: `D5`.

Sources: `PR-12604`, `PR-12720`, `PR-12787`, `PROJECT`. Gates: `G01`, `G02`, `G08`, `G09`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-DA-001 · Real PQ blob publication | P0 Positive · rollup sequencer | Publish actual data through selected frame/blob transactions | Transactions, blob IDs, commitments, encoding proofs and fee paths all follow one profile |
| PQ-DA-002 · Tampered data and commitments | P0 Negative · Malicious builder | Mutate blob, cell/column, Merkle branch or encoding proof separately | Real verifier rejects; comparing local digests alone is insufficient |
| PQ-DA-003 · Sampling and custody | P0 Positive · Sampling node | Actually request and verify columns required by selected custody/sampling | Record real samples, sources and thresholds; commitment existence is not availability |
| PQ-DA-004 · Encoding correctness | P0 Negative · Malicious encoder | Submit commitment-consistent data violating the encoding relation | LeanDA/selected encoding proof rejects; Merkle membership alone cannot authorize acceptance |
| PQ-DA-005 · Data reconstruction | P0 Positive · Rollup user | Reconstruct from the specified available columns and compare the original complete blob | Byte-for-byte equality; explicitly unavailable below requirements |
| PQ-DA-006 · Data withholding | P0 Negative · Malicious proposer | Broadcast only headers/proofs while withholding necessary data | Selected availability rules prevent false confirmation/import/availability claims |
| PQ-DA-007 · Variable-length blob branch | P0 Positive · Rollup developer | Test permitted sizes and byte-based charging only within a selected 8521 composition | Explicit minimum/maximum/boundary lengths and gas; do not extend fixed blobs without selection |
| PQ-DA-008 · Mixing in old KZG | P0 Negative · Network tester | Send old KZG blobs/versioned hashes/sidecars into a PQ DA profile | Do not mix decoders; hybrid profiles retaining KZG disclose classical dependencies |
| PQ-DA-009 · DA-proof/8288 binding | P0 Positive · builder | Place DA obligations in the correct proof/claim/commitment under selected mappings | EL leanSPHINCS aggregation cannot replace the separate DA relation |
| PQ-DA-010 · Cross-block/chain replay | P0 Negative · Malicious peer | Replay a complete DA artifact from another block or network | Commitments, domains and corresponding block/body bindings prevent acceptance |
| PQ-DA-011 · Blob reorg and republication | P0 Failure/recovery · Rollup user | Remove an orphaned blob, then publish the same workload on a legal branch | Blob indexes, fees, availability and consumer finality roll back/recover together |
| PQ-DA-012 · Archive/retention sync | P0 Failure/recovery · Late-joining node | Sync historical data/proofs within retention windows, then test expiry policy | Verify within the window; outside it disclose capability/trust requirements rather than silently accepting missing proofs |
| PQ-DA-013 · Local Merkle-module misuse | P0 Negative · Reviewer | Request official DA acceptance after calling only existing pqblob/placeholder wrappers | Acceptance rejects; missing encoding, networking or sampling paths remain visible |
| PQ-DA-014 · DA bandwidth and verification cost | P1 Measurement · Performance tester | Measure real blobs, columns, proofs, retransmissions and verification work | Include all network/proof overhead; hash-only benchmarks are not substitutes |
| PQ-DA-015 · Rollup consumes finalized data | P0 Positive · L2 user | Reconstruct and process a batch from PQ DA through an independent consumer | L2 inputs match actual finalized L1 data; list L2 SNARK/bridge dependencies separately |
| PQ-DA-016 · DA sidecar/prover failures | P0 Failure/recovery · Node operator | Restart services, lose caches or interrupt the encoding prover | Do not fabricate availability/VALID; restore data/proofs according to pinned policy |

## OPS: Failures, operations, reorgs and performance (18 cases)

Owner: `SRE/integration/security`. Profiles: `pq-el`, `pq-agg`, `pq-cl`, `pq-dc`, `pq-da`, `combined`. Phase: `D6`.

Sources: `PROJECT`, `PR-12714`, `PR-12787`, `EIP-8530`, `PR-12566`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-OPS-001 · Forced short reorg | P0 Failure/recovery · Test maintainer | Wait until both endpoints actually observe A, select empty B, then reinclude in C | Observe orphaning/rollback/reinclusion; do not reorg an empty path that never executed |
| PQ-OPS-002 · Original-byte recovery | P0 Invariant · Wallet and relayer | Reorg an unfinalized transaction out and broadcast it again | Raw bytes/hash remain unchanged; fail if rules no longer permit it, without automatic nonce changes, expiry extension or resigning |
| PQ-OPS-003 · Exactly-once settlement | P0 Invariant · User and reviewer | Compare A/B/C balances, nonces, logs, keyed words and pool reservations | A effects roll back; C consumes/charges once and the canonical receipt points to C |
| PQ-OPS-004 · Invalid proof after reorg | P0 Negative · Attacker | Submit a tampered-PQ-proof block after reorg with recomputed outer roots | Real proof verification rejects without changing canonical head/state |
| PQ-OPS-005 · Unexplained nonce conflict | P0 Negative · Test maintainer | Let another transaction consume the nonce, then resend the original | Fail explicitly; only an actually observed inclusion/pending race for the same transaction is an explanation |
| PQ-OPS-006 · Premature receipt qualification | P0 Negative · Test maintainer | Give both peers receipts before CL finality | Do not advance acceptance depending on stable state or claim finalized |
| PQ-OPS-007 · Forged finality artifact | P0 Negative · Reviewer | Substitute a wrong bid, optimistic/stale checkpoint or EL-only harness scope | Independent admission rejects; two endpoint receipts cannot replace CL finality |
| PQ-OPS-008 · Lagging-node admission | P0 Failure/recovery · Ordinary node user | Restart after several offline epochs and sync proofs/state | Recover to the same finalized chain and actually test every claimed history capability |
| PQ-OPS-009 · Database/cache clearing | P0 Failure/recovery · Node operator | Preserve necessary persistent data, clear caches, restart and query history | Restore correctly or explicitly reject missing data; in-process test caches cannot supply acceptance |
| PQ-OPS-010 · Disk failures and atomic writes | P0 Failure/recovery · Signer and node operator | Inject disk full, fsync failure, power loss and partial writes | Signing history/nonces/state show no dangerous rollback or partial commit |
| PQ-OPS-011 · Shutdown/restart under load | P0 Failure/recovery · Node operator | Stop services with full queues, during building and during proof import | No goroutine/worker leaks; transaction/reservation/proof state recovers consistently |
| PQ-OPS-012 · End-to-end latency quantiles | P1 Measurement · Performance tester | Record signing, verification, pool, proving, propagation, execution and finality times | Publish per-stage p50/p95/p99 and sample counts, not only means |
| PQ-OPS-013 · Resources and home-node tiers | P1 Measurement · Independent operator | Run real workloads on published CPU/RAM/disk/network tiers | Record peaks, steady state, failure rates and required specialist prover hardware |
| PQ-OPS-014 · Long-running soak | P1 Measurement · SRE | Run at least 24h of real mixed workload and injected faults under the project budget | No hidden skips, uncontrolled memory growth or leaf/history/finality inconsistency |
| PQ-OPS-015 · Genuine scale | P1 Measurement · SRE | Inspect active keys, actual duty/aggregate counts and onchain workload | Scale derives from real tasks/evidence; flags or copied identical signatures cannot represent 65,536 validators |
| PQ-OPS-016 · Upgrade/rollback drill | P0 Failure/recovery · Release operator | Change approved profile/release and rehearse database/network switching | No incompatible cross-version proof reuse, consumed-leaf rollback or restoration of compromised authority |
| PQ-OPS-017 · Source/binary provenance | P0 Invariant · Release operator | Rebuild native/cgo/no-cgo, containers and supported architectures from pinned source | Disclose feature differences; errors/missing backends cannot retain a full-PQ claim |
| PQ-OPS-018 · Independent readmission and first-failure retention | P0 Invariant · Reviewer | Download current-head raw artifacts, revalidate and compare with the first failure | Complete case counts, source hashes and artifacts; overwriting failures or rerunning jobs cannot substitute for fixes |

## SEC: Algorithm agility and security-dependency review (16 cases)

Owner: `cryptography/security/contracts`. Profiles: `algorithm-lab`, `combined`. Phase: `D0-D6`.

Sources: `PROJECT`, `EIP-7932`, `EIP-8051`, `EIP-8052`, `EIP-8355`, `EIP-7885`, `EIP-7619`, `FORMAL-MATH`. Gates: `G10`, `G11`, `G12`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-SEC-001 · Standard and historical vectors | P0 Invariant · Cryptographic-library maintainer | Test every claimed format with public KATs, independent providers and real signatures | Each parameter/encoding passes separately; self-sign/self-verify is not standard compatibility |
| PQ-SEC-002 · Cross-scheme confusion | P0 Negative · Attacker | Cross-feed SLH-DSA, historical SPHINCS, leanSPHINCS, XMSS and lattice bytes | Strict scheme/parameter/length/semantic separation; CL claims cannot enter EL aggregation |
| PQ-SEC-003 · Two ML-DSA variants | P0 Negative · Cryptographic-library maintainer | Verify standard and EVM-optimized 8051/8355 selections separately | SHAKE/Keccak, parameters and expanded-key layouts follow their profiles; non-FIPS variants cannot claim FIPS compatibility |
| PQ-SEC-004 · Falcon/FN-DSA encodings | P0 Negative · Cryptographic-library maintainer | Compare historical Falcon, padded/detached forms and the selected FN-DSA provider | Classify precisely; do not infer compatibility from enums or signature size |
| PQ-SEC-005 · NTT/InvNTT and arithmetic | P0 Positive · Contract developer | Verify transforms/boundaries against pinned 7885/other selected algorithm vectors | Mathematical results, parameters and gas agree; correct arithmetic is not complete signature security |
| PQ-SEC-006 · Address/algorithm-ID conflicts | P0 Negative · Protocol developer | Combine conflicting registry/precompile drafts | Fail before profile startup; do not silently choose by overwriting map entries |
| PQ-SEC-007 · Contract-level algorithm migration | P0 Positive · Wallet user | Move from scheme A to B using authorized upgrade/rotation rules | Preserve balances, authority and replay domains; validate the new policy before activation |
| PQ-SEC-008 · No downgrade to disabled algorithms | P0 Negative · Attacker | Wrap an untrusted algorithm as an old version or classic fallback | Reject under declared account/experimental policy; do not change a network-wide consensus switch unilaterally |
| PQ-SEC-009 · Consensus-algorithm upgrade boundaries | P0 Invariant · Protocol team | Request continued same-chain production with an unapproved circuit/parameter set | Require explicit fork/restart and interop; hot-swap functions cannot bypass specification selection |
| PQ-SEC-010 · Hybrid OR/AND policies | P0 Negative · Security reviewer | Omit half the signatures or sign different messages with each half of an explicitly selected hybrid verifier | Check one message/key policy; an easily bypassed OR cannot support a dual-algorithm security claim |
| PQ-SEC-011 · Shared prover/verifier failure causes | P0 Invariant · Cryptographic reviewer | Inventory shared circuits, hashes, Fiat–Shamir, compilers and verifier dependencies | Publish actual dependency graph and audit scope; different algorithm names are not independent failure domains |
| PQ-SEC-012 · Application/control-plane ECC | P0 Invariant · Security reviewer | Audit admins, guardians, oracles, bridges, ZK, TLS/certificates and software-update signatures | Disclose every retained non-PQ trust edge; account PQ labels cannot hide them |
| PQ-SEC-013 · Separate TLS KEM and authentication | P0 Invariant · Infrastructure operator | Inspect PQ/hybrid key exchange, certificate authentication and RPC/remote-signer controls | KEM confidentiality improvements do not prove PQ identity authentication or encrypt public-chain data |
| PQ-SEC-014 · DoS and bounded work | P1 Measurement · Security tester | Stress large keys/proofs, malformed encodings and duplicate claims | Perform suitable structural/budget checks first; legitimate service and cryptographic work remain measurable |
| PQ-SEC-015 · Implementation security and audit evidence | P0 Invariant · External auditor | Review C/Rust/Go/FFI, RNG, secret handling, constant-time scope and dependencies | Publish audit/formal coverage and exclusions; a green function test is not a cryptographic audit |
| PQ-SEC-016 · Research-update incident drill | P0 Invariant · Project maintainer | Inject a new cryptanalysis alert and perform inventory, reproduction, isolation and new-profile evaluation | Produce measurable impact/migration evidence; asymptotic results do not justify claiming all current algorithms broken or changing the protocol arbitrarily |

## SHOW: Complete public user demonstrations (8 cases)

Owner: `wallet/product/integration/security`. Profiles: `combined`. Phase: `D6`.

Sources: `PROJECT`, `PR-12714`, `PR-12787`, `EIP-8530`, `PR-12566`, `PR-12604`. Gates: `G01`, `G02`, `G03`, `G04`, `G05`, `G06`, `G07`, `G08`, `G09`, `G10`, `G11`.

| ID | Kind / actor | User action or fault | Required observation |
| --- | --- | --- | --- |
| PQ-SHOW-001 · PQ ETH from scratch | P0 Positive · Ordinary user | Create a PQ account, obtain test assets, transfer and check through an explorer | User actions trigger real PQ verification; finality and fees can be independently checked |
| PQ-SHOW-002 · Protect assets after same-address migration | P0 Positive · Existing user | Migrate an existing account, then show a failed old-key attack and normal PQ-key payment | Preserve assets/authority and disable old control paths; explicitly label this a test-capability drill |
| PQ-SHOW-003 · Everyday DApp suite | P0 Positive · DApp user | Complete token/NFT, DEX, vault, governance and PQ multisig operations in sequence | All business results and internal-signature/admin dependencies are visible; empty calldata alone is not a demo |
| PQ-SHOW-004 · Sponsored low-friction experience | P0 Positive · New user | Use a limited sponsor from an ETH-free account, complete business operations and inspect actual fees | Gas payer, limits, failures and user authority are clear; sponsorship does not bypass PQ control |
| PQ-SHOW-005 · Same-set aggregation demo | P0 Positive · Public observer | Compare actual inline/8288-aggregate network evidence for the same transaction set | Downloadable real proofs/exact claims support readmission; show bandwidth benefits and fees separately |
| PQ-SHOW-006 · Explainable failure demo | P0 Failure/recovery · Public observer | Force a short reorg, prover loss or node restart, then resume operations | Rollback, reinclusion, exactly-once fees and finality states are visible; new signatures cannot conceal failures |
| PQ-SHOW-007 · Complete PQ DC/DA lifecycle | P0 Positive · Public observer | Execute contract/blob operations on a selected PQ DC+DA network | Trace EL proofs, DA availability, both PQ duty types and actual finalized outcomes; missing specifications prevent completion claims |
| PQ-SHOW-008 · Public release and security claims | P0 Invariant · Operations and external reviewer | Publish reproducible manifests, tests, evidence, audit scope and blockers | Public can distinguish passed, not run, undecided and classical dependencies; do not claim a mathematical proof of absolute whole-chain security |
