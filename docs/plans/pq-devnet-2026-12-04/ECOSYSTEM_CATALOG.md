# Ethereum ecosystem extension

Authoritative data: [ecosystem-catalog.json](ecosystem-catalog.json). All cases are `not_run`; all ecosystem transaction drivers remain `not_implemented`. Names identify version-pinned recipes, not compatibility certifications.

These are acceptance obligations, not a count of independent transactions or protocol certifications. `extends_baseline_cases` maps related existing assertions for reuse; one run may cover several assertions only if each oracle is evaluated explicitly.

Each case additionally requires the shared deployment pins, evidence and cryptographic dependency graph recorded in JSON. Execute with a real PQ wallet and a classical control, then repeat the relevant reorg/restart and revocation paths. Protocol-specific drivers must add exact ABI calls and independent integer-math/state oracles; preflight and native integration cannot qualify these cases.

## Tokens, wrappers and allowances

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-ASSET-001: Wrapped native asset | Deposit ETH and withdraw a partial amount through the PQ wallet | Wrapper supply and native/token balances reconcile including gas | Reverting recipient must not burn shares without payment |
| PQ-ECO-ASSET-002: Standard token transfers | Transfer and transferFrom with finite allowance | Sender, recipient, allowance and Transfer logs match exact amounts | Unauthorized spender and over-allowance transfer revert |
| PQ-ECO-ASSET-003: Nonstandard ERC20 returns | Exercise explicitly pinned false-return and no-return token adapters | Safe adapter rejects false and accepts successful empty return only under its defined policy | Raw successful CALL must not be confused with successful token movement |
| PQ-ECO-ASSET-004: Zero-first approvals | Change allowance through a zero-first token | Allowance reaches intended value with both receipts and no residual excessive approval | Direct forbidden nonzero-to-nonzero transition rejects |
| PQ-ECO-ASSET-005: Fee-on-transfer assets | Deposit and swap a transfer-tax token on a supporting adapter | Credit uses observed received amount and reconciles tax recipient | Unsupported router rejects rather than inventing credited value |
| PQ-ECO-ASSET-006: Rebasing assets | Transfer before and after a deterministic rebase | Share ownership and value conversion follow pinned rounding rules | Fixed-balance assumptions cannot create withdrawable value |
| PQ-ECO-ASSET-007: Decimals and dust | Send tokens with 6, 8 and 18 decimals and minimum units | Integer base units match signed user intent and UI display | Floating-point rounding and decimal spoofing cannot inflate spend |
| PQ-ECO-ASSET-008: ERC2612 permit compatibility | Try permit with PQ contract signer on the pinned implementation | Actual contract support or expected ECDSA-only incompatibility is reported | A PQ transaction envelope must not make an invalid internal permit succeed |
| PQ-ECO-ASSET-009: Permit2 signature and allowance paths | Approve then execute exact spender/token/amount/nonce permit | Only the pinned version-supported contract signature path transfers value | Replay, wrong spender and wrong chain fail; allowance revocation prevents future spend |
| PQ-ECO-ASSET-010: ERC3009 and DAI-style variants | Execute supported transfer authorization and separate boolean-allowance permit recipes | Version-specific domain, validity interval and consumed authorization state agree | Do not substitute ERC2612 ABI or treat unsupported PQ signatures as accepted |
| PQ-ECO-ASSET-011: ERC1363 and recipient hooks | Transfer to a contract receiver and exercise its callback | Exactly one transfer and permitted callback state change | Reentrant callback cannot exceed allowance or bypass wallet policy |
| PQ-ECO-ASSET-012: Allowance revocation race | Revoke an allowance then attempt pending delegated transfer | Canonical ordering explains outcome and final allowance is zero | Reorg and resubmission cannot resurrect a previously finalized revoked authorization |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [PERMIT2](https://github.com/Uniswap/permit2).

## AMMs, liquidity and routed execution

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-DEX-001: V2 swap and liquidity lifecycle | Add liquidity, exact-input swap and remove liquidity on a pinned V2 pool | Reserves, LP supply, fees and wallet deltas reconcile independently | Expired deadline and insufficient output revert atomically |
| PQ-ECO-DEX-002: V3 concentrated positions | Mint position, cross a tick, collect fees and decrease liquidity | Liquidity, position NFT, fee growth and token deltas match independent math | Invalid tick spacing and out-of-range slippage do not leak approvals |
| PQ-ECO-DEX-003: V4 unlock and settlement | Perform swap through the pinned PoolManager unlock flow | All currency deltas settle and accounting closes | Unsettled deltas or unauthorized callback revert the entire unlock |
| PQ-ECO-DEX-004: V4 hook permissions | Deploy a pinned hook and execute declared callbacks | Address permission bits and actually invoked hooks match deployment recipe | Undeclared callback or wrong hook address fails without bypass |
| PQ-ECO-DEX-005: Universal router composition | Route native wrap, multiple swaps and unwrap in one signed command stream | Command-specific outputs, dust refunds and recipient balances match | Tampering one command or recipient invalidates the signed intent |
| PQ-ECO-DEX-006: Router allowed partial failure | Trigger the version-defined allow-revert command path | Allowed failure leaves exactly documented residual assets and refunds | Non-optional failure must revert the enclosing operation |
| PQ-ECO-DEX-007: Multi-hop slippage | Route through two pools with deterministic price movement | End-to-end minimum output and per-hop deltas reconcile | Stale quote cannot bypass the signed output bound |
| PQ-ECO-DEX-008: Exact-output refunds | Execute exact-output route with a maximum input budget | Refund and spent input sum to budget; router residual balance accounted | Malicious refund recipient cannot redirect another user's change |
| PQ-ECO-DEX-009: LP NFT custody | Transfer or stake a concentrated-liquidity position from a PQ wallet | Owner, approvals and fee recipient follow intended custody | Former owner cannot collect after transfer |
| PQ-ECO-DEX-010: Stable-swap rounding | Exchange and add/remove liquidity in a pinned Curve-style pool | Invariant and fees match an independent version-specific reference | Dust, zero liquidity and depegged fixtures cannot mint excess shares |
| PQ-ECO-DEX-011: Weighted pool joins and exits | Exercise a pinned Balancer pool and router | Vault accounting, weights, fees and BPT supply reconcile | Unsupported transfer-tax token and oversized limit reject |
| PQ-ECO-DEX-012: Signed RFQ and intents | Fill a version-pinned RFQ or intent order via supported contract validation | Maker, taker, output, expiry and fill counter match exact authorization | Legacy ECDSA-only path remains incompatible; no silent fallback |

References: [UNISWAP](https://developers.uniswap.org/docs/protocols/universal-router/overview), [HOOKS](https://developers.uniswap.org/docs/protocols/v4/concepts/hooks), [PERMIT2](https://github.com/Uniswap/permit2), [BALANCER](https://docs.balancer.fi/), [CURVE](https://docs.curve.finance/).

## Lending, collateral and yield vaults

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-CREDIT-001: Supply borrow repay withdraw | Complete lending lifecycle with separate supplier and borrower PQ wallets | Debt indexes, collateral, interest, cash and final balances reconcile | Over-borrow and withdrawal below required health factor reject |
| PQ-ECO-CREDIT-002: Liquidation accounting | Move a pinned oracle price and liquidate an unhealthy position | Close factor, seizure, bonus and remaining debt match version reference | Healthy position and manipulated stale oracle cannot be liquidated |
| PQ-ECO-CREDIT-003: Flash loan success and revert | Borrow, use callback and repay principal plus premium | Pool restored with exact premium and wallet profit/loss | Missing approval or repayment reverts all callback effects |
| PQ-ECO-CREDIT-004: Aave efficiency and caps | Exercise selected release eMode, supply and borrow caps | Accepted assets and exact version-defined limits enforced | Removed features are not asserted: V3.7 isolation mode/debt-ceiling tests belong only to older pinned releases |
| PQ-ECO-CREDIT-005: Credit delegation | Grant and revoke borrowing delegation through supported authorization | Borrow occurs only within approved delegated debt and collateral rules | Revoked delegate and wrong debt token cannot borrow |
| PQ-ECO-CREDIT-006: Compound III base and collateral | Supply base/collateral then borrow, repay and withdraw | Base principal, indexes, collateral factors and reserves reconcile | Collateral token is not incorrectly treated as an independently borrowable base |
| PQ-ECO-CREDIT-007: Compound absorption | Execute absorb and collateral purchase in a pinned market | Protocol reserves and collateral accounting match version semantics | Ineligible account and invalid discounted purchase fail |
| PQ-ECO-CREDIT-008: Morpho market identity | Create and use a market with pinned asset/oracle/IRM/LLTV parameters | Market ID and positions bind all selected parameters | UI label or symbol cannot substitute a different oracle or market |
| PQ-ECO-CREDIT-009: Morpho callbacks and liquidation | Supply, flash borrow or liquidate with a controlled callback | Shares, cash and callback repayments reconcile | Reentrant callback cannot duplicate withdrawal or collateral credit |
| PQ-ECO-CREDIT-010: ERC4626 conversions | Deposit, mint, withdraw and redeem around nontrivial exchange rates | Preview, maximums, events and rounding agree with pinned vault | Donation/inflation attack and tiny initial deposit cannot silently satisfy a user minimum |
| PQ-ECO-CREDIT-011: ERC7540 asynchronous redemption | Request redemption and later claim under controller/operator policy | Pending, claimable and claimed amounts are distinguished and conserved | Early claim, double claim and revoked operator reject |
| PQ-ECO-CREDIT-012: Vault strategy loss | Realize deterministic strategy profit and loss then withdraw | Share price and realized user proceeds reflect actual assets | Stale preview and privileged sweep cannot be presented as guaranteed return |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [AAVE](https://aave.com/docs/aave-v3/overview), [FLASH](https://aave.com/docs/aave-v3/guides/flash-loans), [MORPHO](https://docs.morpho.org/get-started/resources/apps/market/), [COMPOUND](https://docs.compound.finance/collateral-and-borrowing/).

## Staking, liquid staking and restaking

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-STAKE-001: Liquid staking deposit | Deposit through a pinned staking adapter | Receipt shares and asset backing reconcile; consensus duty scope remains separately qualified | Paused protocol and minimum deposit boundaries reject correctly |
| PQ-ECO-STAKE-002: Rebasing and wrapped staking | Wrap stETH-like shares, apply oracle update and unwrap | Shares stay consistent through rebase and rounding | Treating wrapped balance as rebasing must not invent value |
| PQ-ECO-STAKE-003: Withdrawal request NFT | Request withdrawal and transfer its queue receipt | Queue ownership, locked shares and withdrawal NFT follow actual contract | Previous NFT owner cannot claim after transfer |
| PQ-ECO-STAKE-004: Withdrawal finalization and claim | Finalize the selected queue batch then claim from PQ wallet | Pending and claimable states, burn and payout are evidenced separately | Premature claim and repeated claim fail |
| PQ-ECO-STAKE-005: Oracle update authority | Apply valid then unauthorized staking reports | Only pinned report authority changes rate and limits | Classical oracle authority prevents a full-PQ security claim |
| PQ-ECO-STAKE-006: Validator exit and user withdrawal | Relate selected CL exit/withdrawal evidence to protocol payout | Actual withdrawal source, recipient and finality match | An EL receipt alone cannot establish PQ consensus or completed validator exit |
| PQ-ECO-STAKE-007: Restaking delegation | Delegate, undelegate and complete delayed withdrawal on a pinned fixture | Operator, delay, slashing window and payout reflect exact version | Unauthorized operator and premature completion fail |
| PQ-ECO-STAKE-008: Restaking slashing | Trigger authorized slash and test withdrawal interaction | Loss allocation and remaining collateral match policy | PQ depositor does not hide classical slasher or upgrade authority |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [LIDO](https://docs.lido.fi/contracts/withdrawal-queue-erc721/).

## Stablecoins and asset issuers

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-STABLE-001: Collateralized mint and burn | Open collateralized position, mint, repay and close | Issued supply, collateral and fees reconcile | Unsafe debt and underfunded repayment reject |
| PQ-ECO-STABLE-002: Issuer mint roles | Mint, burn and rotate issuer authority | Only current issuer changes supply and balances | Compromised or classical issuer remains an explicit trust dependency |
| PQ-ECO-STABLE-003: Freeze and blacklist policy | Freeze account, attempt transfer, then unfreeze | All transfer paths follow selected token policy | Permit and transferFrom cannot bypass the actual blacklist semantics |
| PQ-ECO-STABLE-004: Authorization windows | Exercise supported USDC-style transfer authorization intervals and cancellation | Nonce, validity window and cancellation bind exact owner/recipient/value | Used, cancelled, too-early and expired signatures reject |
| PQ-ECO-STABLE-005: Stablecoin conversions | Use a pinned DAI/USDS-style conversion adapter | Token units, approvals, fees and conversion rate reconcile | Names or assumed 1:1 display cannot replace actual received amounts |
| PQ-ECO-STABLE-006: Peg and oracle stress | Change price and liquidity under deterministic stress | Liquidation and swap outcomes reflect pinned inputs | A successful transfer is not evidence of stable purchasing power |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [EIP-712](https://eips.ethereum.org/EIPS/eip-712).

## Wallets, signing and account modules

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-WALLET-001: Safe threshold execution | Execute a threshold-approved operation with supported contract signatures | Owners, threshold, nonce and exact operation hash are verified | Missing owner and duplicate signature do not count toward threshold |
| PQ-ECO-WALLET-002: Safe modules and guards | Enable module and guard, execute and revoke | Module privileges and guard coverage match pinned implementation | Direct module execution cannot be assumed to pass the ordinary transaction guard |
| PQ-ECO-WALLET-003: Safe fallback handler | Validate contract signatures through the selected handler | Original caller context and validation result follow exact handler ABI | Spoofed appended caller cannot authorize a different application |
| PQ-ECO-WALLET-004: ERC4337 operation lifecycle | Submit, include and inspect a supported UserOperation | EntryPoint version, operation hash, nonce, actual execution and gas charged agree | RPC acceptance or simulation alone cannot count as inclusion |
| PQ-ECO-WALLET-005: Safe4337 authorization graph | Enable the pinned module and fallback route | Both module authority and signature validation paths are audited | Removal of one route cannot leave an undocumented spender path |
| PQ-ECO-WALLET-006: Counterfactual validation | Validate ERC6492-style undeployed wallet signatures via a sandboxed adapter | Deployment side effects and validation result follow selected verifier | Arbitrary factory calls cannot execute outside the validation sandbox |
| PQ-ECO-WALLET-007: Nested typed-data signatures | Sign an ERC7739-style application request where supported | Wallet and application domain binding independently verified | Cross-application replay and deceptive nested domain reject |
| PQ-ECO-WALLET-008: EIP7702 boundary | Use only specified legacy delegation flow or record incompatibility | Actual ECDSA authorization and delegation lifetime are disclosed | Do not manufacture a PQ authorization tuple or invent migration consensus rules |
| PQ-ECO-WALLET-009: Session key limits | Create scoped session, spend within limits and revoke | Contract, selector, value, token, chain and time budgets enforced | Wrong target, exceeded cumulative budget and revoked session reject |
| PQ-ECO-WALLET-010: Modular account upgrades | Install and remove a pinned ERC7579 or ERC6900 module | Supported standard and account-specific permission model remain distinct | Mixing the two interfaces cannot grant unintended authority |
| PQ-ECO-WALLET-011: Hardware and remote signers | Sign exact supported PQ request with remote or hardware integration | Displayed intent, signed bytes, algorithm ID and result agree | Unsupported firmware and silent ECDSA fallback produce explicit incompatibility |
| PQ-ECO-WALLET-012: Network and account switching | Change chain/account during queued signing request | UI cancels or rebinds request with fresh user confirmation | Old domain and account cannot be broadcast as the new selection |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [SAFE](https://docs.safe.global/advanced/erc-4337/4337-safe), [SAFE-HANDLER](https://docs.safe.global/advanced/smart-account-fallback-handler), [ERC-4337](https://www.erc4337.io/docs), [EIP-7702](https://eips.ethereum.org/EIPS/eip-7702), [EIP-712](https://eips.ethereum.org/EIPS/eip-712).

## Cross-chain and rollup trust boundaries

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-BRIDGE-001: Bridge deposit | Deposit ETH and ERC20 to a pinned two-chain bridge | Source escrow/burn and destination mint bind actual recipient and domain | Wrong token mapping and spoofed messenger reject |
| PQ-ECO-BRIDGE-002: OP withdrawal lifecycle | Initiate, prove and finalize under selected portal and dispute configuration | Inclusion proof, challenge/finality conditions and one-time payout evidenced | Do not hard-code a universal delay or finalize from merely confirmed state |
| PQ-ECO-BRIDGE-003: Arbitrum retryable redemption | Create and redeem a pinned retryable ticket | Submission fee, gas bid, call value and execution are separately accounted | Underfunded redemption cannot masquerade as delivered application message |
| PQ-ECO-BRIDGE-004: Retryable refunds and expiry | Exercise failed redemption, retry and expiry | Refund beneficiaries and ticket lifetime follow selected implementation | Wrong refund address and repeated refund cannot steal escrow |
| PQ-ECO-BRIDGE-005: Address aliasing | Message from contract and delegated account across selected bridge | Source sender and destination alias follow pinned message path | Raw L1 address equality cannot bypass destination authorization |
| PQ-ECO-BRIDGE-006: Outbox replay defense | Prove and execute a withdrawal through the pinned outbox | Spent marker, message index and destination payout agree | Repeated proof and wrong sibling/path cannot replay funds |
| PQ-ECO-BRIDGE-007: ZK rollup proof boundary | Submit a real supported proof and mutate its public inputs | Proof system, curve/hash assumptions and validity rejection are explicit | A PQ wallet cannot relabel pairing-based rollup verification as PQ |
| PQ-ECO-BRIDGE-008: Intent bridge settlement | Fill and settle a pinned cross-chain intent | Source finality, destination fill, fees and refund reconcile | Duplicate fill, wrong domain and expired intent do not earn settlement |
| PQ-ECO-BRIDGE-009: Bridge governance and oracle | Rotate relayer/admin and exercise emergency controls | Every attestation, validator and upgrade key appears in trust graph | Classical threshold signatures remain a disclosed security dependency |
| PQ-ECO-BRIDGE-010: Cross-chain reorg recovery | Reorg source inclusion before permitted finality then resubmit | Destination does not irreversibly release funds on orphaned evidence | Chain ID reuse and stale finalized-root cache do not authorize a second payout |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [OP](https://specs.optimism.io/protocol/withdrawals.html), [ARB](https://docs.arbitrum.io/how-arbitrum-works/deep-dives/l1-to-l2-messaging), [EIP-7702](https://eips.ethereum.org/EIPS/eip-7702).

## NFT marketplaces, games and ownership

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-NFT-001: NFT mint transfer burn | Mint ERC721 and ERC1155 assets, approve operators, transfer and burn | Owner, balances, supply and logs reconcile | Wrong operator and unsafe recipient callbacks reject |
| PQ-ECO-NFT-002: Seaport contract orders | Fill exact order through supported contract-signature path | Order hash, consideration, recipient and fill state match | ECDSA-only order route is recorded as incompatible, never bypassed |
| PQ-ECO-NFT-003: Marketplace cancellation | Cancel and partially fill an order with selected counter semantics | Fill fraction and remaining consideration follow actual contract | Cancelled or overfilled order cannot execute |
| PQ-ECO-NFT-004: Zones conduits and fees | Execute order through pinned zone and conduit | Transfer authority, zone validation and fees bind signed order | Malicious conduit or substituted fee recipient cannot broaden allowance |
| PQ-ECO-NFT-005: Royalties and secondary sales | Use ERC2981 discovery and selected marketplace payment policy | Quoted and actually paid royalties are distinguished | Discovery support alone cannot be reported as enforced royalty payment |
| PQ-ECO-NFT-006: Rental expiration | Grant ERC4907-style temporary use then expire or revoke | Owner and user rights remain distinct at exact timestamps | Renter cannot transfer ownership or exercise after expiry |
| PQ-ECO-NFT-007: Game batch actions | Batch game assets and state actions under session limits | Inventory, per-action nonce and atomicity match game policy | Partial execution and replay cannot duplicate rewards |
| PQ-ECO-NFT-008: Randomness and metadata | Update game randomness or metadata through pinned authority | Entropy source and update rights are disclosed and testable | Classical VRF or centralized metadata is not labeled PQ-secure |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [SEAPORT](https://github.com/ProjectOpenSea/seaport), [EIP-712](https://eips.ethereum.org/EIPS/eip-712).

## Governance, upgrades and treasury

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-GOV-001: Proposal vote queue execute | Complete a pinned governor lifecycle from PQ account | Quorum, vote weights, delay and target effects match independent snapshot | Early execution and insufficient quorum reject |
| PQ-ECO-GOV-002: Delegated votes | Delegate and undelegate at selected clock boundaries | Historical voting power uses actual snapshot clock units | Current balances cannot rewrite historical vote weight |
| PQ-ECO-GOV-003: Signed voting compatibility | Submit supported signature vote or record ECDSA-only incompatibility | Nonce and domain follow exact vote implementation | PQ envelope does not validate a forged internal ballot |
| PQ-ECO-GOV-004: Timelock role graph | Grant and revoke proposer, executor, canceller and admin | Reachability of treasury execution matches exact role state | Extra proposer or emergency admin cannot be omitted from PQ claim |
| PQ-ECO-GOV-005: Treasury batch and veto | Execute multi-target payment with cancellation controls | Every target, value and calldata binds approved proposal | Altered batch and cancelled operation reject atomically |
| PQ-ECO-GOV-006: Proxy upgrade authorization | Upgrade UUPS, transparent and beacon fixtures separately | Each real admin route and storage compatibility is pinned | Wrong proxy pattern and former admin cannot upgrade |
| PQ-ECO-GOV-007: Two-step ownership recovery | Propose and accept ownership then test recovery | Pending and active owner have precisely selected rights | Unauthorized acceptance and obsolete recovery authority reject |
| PQ-ECO-GOV-008: Emergency pause and restart | Pause affected actions then resume with authorized control | Required protection and permitted recovery actions match version policy | Pause cannot erase user balances or silently enable a classical bypass |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [OZ](https://docs.openzeppelin.com/contracts/5.x/governance), [EIP-712](https://eips.ethereum.org/EIPS/eip-712).

## Naming, login and user sessions

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-IDENTITY-001: ENS registration lifecycle | Commit, reveal, renew and transfer a pinned name | Commitment age, owner, price and expiry follow deployment | Early reveal, expired commitment and stolen reveal reject |
| PQ-ECO-IDENTITY-002: ENS resolution and reverse | Update resolver records and primary name | Forward resolution and reverse ownership match at canonical block | Unverified reverse label cannot substitute transaction recipient |
| PQ-ECO-IDENTITY-003: CCIP-read verification | Resolve through a pinned offchain gateway verifier | Request, response expiry and gateway proof bind exact query and domain | Malicious gateway response cannot pass on HTTP success alone |
| PQ-ECO-IDENTITY-004: Sign-in with Ethereum | Authenticate supported contract wallet through exact SIWE message | Domain, URI, nonce, chain and expiry independently verified | Replay, wrong origin and changed statement reject; unsupported signature path disclosed |
| PQ-ECO-IDENTITY-005: Session transport and revocation | Connect, disconnect and revoke wallet application session | Requests after revocation fail and selected chain/account remains visible | Stale session cannot reuse signing consent |
| PQ-ECO-IDENTITY-006: Name-based payments | Resolve then sign payment with displayed resolved address | Signed recipient equals confirmed user target under defined resolution time | Name update between preview and signing requires refreshed confirmation |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [ENS](https://docs.ens.domains/resolvers/ccip-read/), [SIWE](https://eips.ethereum.org/EIPS/eip-4361), [EIP-712](https://eips.ethereum.org/EIPS/eip-712).

## RPC, indexers and application infrastructure

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-INFRA-001: Canonical state queries | Query balance, code, storage and call by pinned canonical block | Two nodes agree at identical block hash and state roots | EIP1898 requireCanonical rejects an orphaned block where supported |
| PQ-ECO-INFRA-002: Receipt and log indexing | Index transaction, internal application events and finality | Exact topics, addresses, statuses and transaction order match receipts | Empty receipt or missing logs cannot be converted to successful user action |
| PQ-ECO-INFRA-003: Removed logs and backfill | Subscribe then force reorg and reconnect with backfill | Orphaned logs removed and canonical replacements indexed exactly once | Duplicate delivery cannot double-credit a deposit |
| PQ-ECO-INFRA-004: Batch RPC responses | Send heterogeneous calls with distinct IDs | Results correlate by ID independent of response order | Duplicate/missing IDs, error-as-result and truncated batch reject |
| PQ-ECO-INFRA-005: Simulation versus execution | Simulate then execute with state changing between steps | Final receipt and state determine actual success and fees | Successful estimate or eth_call is not inclusion or spend proof |
| PQ-ECO-INFRA-006: Tracing PQ authorization | Trace supported transaction with proof and wallet execution | Actual validation path, gas and revert boundaries are visible or explicitly unsupported | Missing trace support cannot be reported as successful PQ validation |
| PQ-ECO-INFRA-007: Large payload transport | Send valid maximal scoped PQ payload through RPC proxy and wallet | Every layer preserves bytes and explicit size limits | Truncation, decompression bombs and timeout cannot yield accepted partial transaction |
| PQ-ECO-INFRA-008: Explorer presentation | Display actual signer/profile, inclusion and finality state | Labels derive from verified manifest and canonical receipts | Chain name or clientVersion cannot grant PQ security badge |
| PQ-ECO-INFRA-009: Proxy source verification | Bind ABI and source to proxy and implementation code | Runtime fingerprint, compiler and upgrade history are independently reproducible | Verified proxy shell alone cannot certify implementation |
| PQ-ECO-INFRA-010: Independent node recovery | Query and reconcile after node restart and lagging sync | Canonical hashes, receipt state and finality recover without trusting one RPC | Two URLs for the same backend are not independent node evidence |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [RPC](https://ethereum.org/en/developers/docs/apis/json-rpc/), [EIP-1898](https://eips.ethereum.org/EIPS/eip-1898).

## Bundles, intents and transaction ordering

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-MEV-001: Atomic bundle execution | Submit supported bundle with declared block range and dependencies | Exactly selected order and state effects occur within validity range | One required revert prevents partial value extraction |
| PQ-ECO-MEV-002: Private submission expiry | Submit private transaction then cancel or expire through actual service | Relay guarantees and canonical observations are recorded separately | Relay acknowledgment is not inclusion or cryptographic cancellation |
| PQ-ECO-MEV-003: User price protection | Compete with deterministic sandwich attempts | Signed minimum output and deadline remain enforced | PQ signatures alone cannot be claimed to prevent MEV |
| PQ-ECO-MEV-004: Solver intent settlement | Compete two solvers for one signed order | Winning fill and fee bound reconcile; unused approval remains constrained | Duplicate solver fills and substituted recipient fail |
| PQ-ECO-MEV-005: Inclusion policy boundary | Exercise only selected FOCIL/frame transaction policy | Actual selected inclusion obligations and validity rules evidenced | Missing specification remains blocked; do not invent an AA inclusion consensus rule |
| PQ-ECO-MEV-006: Reorg and replacement bidding | Replace authorized pending intent then reorg its inclusion | Exact selected transaction identity and nonce rules determine canonical winner | RPC alias or fee bump cannot change unsigned economic intent |

References: [UNISWAP](https://developers.uniswap.org/docs/protocols/universal-router/overview), [RPC](https://ethereum.org/en/developers/docs/apis/json-rpc/), [EIP-712](https://eips.ethereum.org/EIPS/eip-712).

## Payments, automation and recurring operations

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-PAY-001: Merchant checkout | Pay unique invoice from PQ wallet | Asset, amount, merchant, invoice and finality match independently | Reused invoice and wrong-chain receipt cannot settle a second order |
| PQ-ECO-PAY-002: Streaming payments | Open, withdraw and cancel a deterministic payment stream | Accrued payout, remaining deposit and refund reconcile at boundary times | Over-withdraw and post-cancel accrual reject |
| PQ-ECO-PAY-003: Vesting claims | Fund vesting then claim before, at and after cliffs | Time schedule, beneficiary and already-released amount match | Early or double claim cannot exceed vested allocation |
| PQ-ECO-PAY-004: Subscription delegation | Authorize periodic session-bounded debit | Period, cumulative budget and recipient enforced onchain | Revoked or exhausted mandate cannot charge again |
| PQ-ECO-PAY-005: Token-funded gas | Use actual supported paymaster/account sponsorship path | Sponsor debit, wallet charge, refunds and failure fees reconcile | Unknown canonical paymaster rules remain gated; no invented consensus path |
| PQ-ECO-PAY-006: Batch payroll | Pay multiple recipients with explicit atomicity policy | Total debit equals successful allocations plus declared fees | Duplicate recipients, overflow and one reverting receiver follow stated policy |
| PQ-ECO-PAY-007: Keeper execution | Trigger a conditional user-authorized action | Execution only occurs for selected condition and budget | Untrusted keeper cannot broaden target or reuse completed action |
| PQ-ECO-PAY-008: Multisig operational recovery | Rotate payment operators and exercise recovery delay | Spend continuity and revoked-key rejection both proven | Emergency classical key is disclosed rather than hidden behind PQ branding |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [EIP-712](https://eips.ethereum.org/EIPS/eip-712).

## Composability and end-to-end security claims

| ID / behavior | User or contract action | Required outcome | Negative control |
| --- | --- | --- | --- |
| PQ-ECO-RISK-001: Complete authorization graph | Enumerate every path to spend, recover, upgrade, price and bridge assets | Each reachable authority has an algorithm, threshold and compromise consequence | One unclassified or classical control prevents a full-PQ claim |
| PQ-ECO-RISK-002: Cross-protocol signature reuse | Present one valid wallet signature to different protocol adapters | Application domain, nonce and purpose enforce isolation | Valid signature in one application cannot authorize another |
| PQ-ECO-RISK-003: Cross-protocol reentrancy | Chain loan, swap, callback and vault operations adversarially | Per-protocol and end-to-end conservation hold | Transient intermediate balances cannot mint unbacked shares |
| PQ-ECO-RISK-004: Algorithm incident drill | Disable a compromised laboratory provider and migrate under selected account policy | New authorizations reject compromised algorithm and users retain documented recovery | Do not alter consensus acceptance or retroactively rewrite finalized history |
| PQ-ECO-RISK-005: Backend unavailable | Stop prover, signer or gateway mid-operation | Operation remains pending/rejected with conserved funds and explicit error | Missing proof cannot be accepted for liveness or silently use ECDSA |
| PQ-ECO-RISK-006: Recovery authority compromise | Compromise a test guardian and attempt takeover | Threshold, delay and user veto work under pinned wallet policy | A single compromised classical guardian cannot be hidden by a PQ primary key |
| PQ-ECO-RISK-007: Deployment substitution | Replace implementation, oracle or router after a successful run | Capability and security claim invalidated until rerun with fresh pins | Prior green evidence cannot authorize a different bytecode deployment |
| PQ-ECO-RISK-008: Public claim audit | Compare demo UI, documentation and machine artifacts against executed scope | Every public claim maps to actual qualified case evidence and unresolved gates | Passing smoke, native historical tests or synthetic fixtures cannot qualify a combined PQ devnet |

References: [ERC](https://github.com/ethereum/ercs/tree/d2a890e9f118f2faf784d842fb9b8cc0c9645836/ERCS), [SAFE](https://docs.safe.global/advanced/erc-4337/4337-safe), [OP](https://specs.optimism.io/protocol/withdrawals.html), [OZ](https://docs.openzeppelin.com/contracts/5.x/governance).
