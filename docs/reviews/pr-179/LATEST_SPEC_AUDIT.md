# Latest EIP consistency audit

This is the first latest-spec audit's record. The subsequent 4 December review
is in [SECOND_REVIEW.md](SECOND_REVIEW.md) and `SECOND_REVIEW.json`; it observes
published master 94433ac7 with unchanged candidate heads. The JSON sibling of
this document retains its historical source-lock and validation identities.

Observed 3 December 2026 (UTC; Asia/Shanghai local date). This follow-up re-fetched
published drafts, latest candidate heads, immutable source bytes and recent
discussion records. Exact observations and validation hashes are in
`LATEST_SPEC_AUDIT.json`. A final live recheck caught EIP-8298 changing during
the audit; its new source was locked without upgrading the old execution profile.

## Authority and version selection

| Source | Current revision | Treatment |
| --- | --- | --- |
| [Published EIPs](https://github.com/ethereum/EIPs/tree/e8e0f37581d4e38def47171092b5c09a29e124e0) | e8e0f375 | Latest published Draft snapshot, not mainnet activation. Its delta from initial c00232c6 adds EIP-8483; the four audited EIPs are unchanged. Published 8141/8288/8437 still describe older models than the candidate rewrites. |
| [8141 PR #12714](https://github.com/ethereum/EIPs/pull/12714) | 040e94a4 | Latest unmerged candidate for the standalone hash, HASCLAIM and named-protocol claim components. |
| [8288 PR #12787](https://github.com/ethereum/EIPs/pull/12787) | 87000095 | Latest unmerged candidate for stripping, dependencies and leanVM aggregates. |
| [8437 PR #12784](https://github.com/ethereum/EIPs/pull/12784) | acf1d0bd | Latest unmerged aggregate-only networking proposal; node transport activation remains gated. |
| [8298 PR #12716](https://github.com/ethereum/EIPs/pull/12716) | 8e888ebe | Updated from 716c7df0 during the audit: code-store availability, source gas and grouping system calls at one BAL index are clarified. Runtime/adoption composition remains gated; the old archive is retained. |
| [Engine PR #1028](https://github.com/ethereum/execution-apis/pull/1028) | d2a7534c | Unmerged dependency-proof transport proposal; no new Engine method is activated here. |

These sources are not combined into an invented fork. In particular, the 8288
PR body's proposed stable identity does not replace the normative text or
resolve 8141's witness-bound identity. A comment proposing TXPARAM selector 0x0B
does not change the current table's 0x0C or make 0x0B defined.

## Implemented component checks

| Component | Required behavior and audit result |
| --- | --- |
| Native envelope | Shared six-field codec, leading PROOF frames, bounded frame/field counts and latest-profile READ rejection retained. Blob hashes are now bounded before typed decoding. |
| Blob bounds | 8141's Blob handling adopts the unchanged [EIP-7594 six-blob per-transaction bound](https://eips.ethereum.org/EIPS/eip-7594). Six hashes remain accepted; seven and bad version bytes are rejected. This is separate from the active fork's block blob limit. |
| Signature hash | All proof witnesses are elided with their lengths; committed proofs additionally bind their digest. Zero messages resolve to this hash. Upstream golden vectors still pass. |
| Identifying hash | Witness digests contribute in frame order, including duplicates. Complete 040 transactions use the specified hash; stripped transactions cannot reconstruct missing witnesses and retain an explicit error. |
| Verified claims | Every leading named-protocol proof must verify before exposing the claim set. HASCLAIM compares all three full words, charges three gas and treats a zero operand message literally. |
| Policy VM | Selected TXPARAM fields retain two-gas behavior; 0x08 is the signing hash, 0x0C is state gas, and undefined 0x0B halts. This is an isolated policy runner, not transaction processing. |
| Dependencies | Only eligible leanSPHINCS proofs map to scheme 0x10; 0x11 remains reserved. Resolve messages, then deduplicate and sort by message/key. Header and transport commitments remain distinct. |
| Stripping | Only the selected aggregatable witnesses are removed. Complete-copy/identity gates, logical data length and intrinsic/floor accounting remain unchanged. |
| Aggregate proof | Bare protocol-1 leanVM proofs must establish exactly the SPHINCS claim set, with no XMSS claims. Union and subset pruning use proving; subset verification is not substituted. |
| Public-pool dependency count | Added an explicit, separate check for at most sixteen distinct resolved dependencies in complete or stripped forms. Seventeen shared frames count once; seventeen distinct dependencies fail this check but remain structurally valid block inputs. This does not implement full 8141 pool admission. |

The existing real state-changing integration test remains explicitly pinned to
9c7074e0. It is not relabeled as latest 040 execution or a new 8288 devnet.

## Corrections

The previous parser hardened frame lists but still let the shared typed decoder
allocate a caller-sized blob-hash array before rejecting its count. The added
preflight reuses the existing six-blob rule; a 10,000-hash malformed input is now
rejected with three local allocations. Boundary tests ensure the fast check does
not bypass versioned-hash validation or reject a valid six-blob transaction.

Tracing that obligation into the node also reproduced the same class of problem
in the shared six-field decoder: a 90,036-byte input allocated 10,000 frames
before later validation. The shared codec now checks its existing 64-frame and
six-blob limits before reflection decoding. Both direct and generic node-facing
decoders reject the oversized cases with 3–5 allocations; valid boundary wire
bytes remain unchanged. This preserves the old profile's READ/claim behavior
and does not select latest-profile execution.

Full-main race testing exposed two additional implementation defects, unrelated
to EIP disagreements. SignatureCache.Get released its read lock before promotion
and copied values after unlocking, racing Add and allowing stale-node promotion
after eviction/Purge. Lookup, promotion and value copying now share one lock.
Announcement-trie Root/Prove/export updated hash caches under read locks; these
cache writes now have exclusive protection. Cache churn/LRU invariants and
concurrent Merkle proof/root/export regressions each passed ten targeted race
runs. Neither fix changes signature algorithms, trie hashing or consensus rules.
The failed full-race run is retained in the shared-safety validation record;
final qualification uses a new, complete run after both fixes.

The archive check also found four accidental extra EOF newlines: 8141,8298 and
both canonical-paymaster source files. Those extra bytes were removed without
changing source semantics. All forty-one upstream files now match independently
retrieved Git blob IDs and sizes, including the new 8298 candidate. The
forty-second archive is the derived EthLib comparison. The lock/checker now
binds these IDs, candidate revisions, Engine
inventory, SDK identity and the EthLib target. A test changes an archive and its
local SHA-256 together and confirms the upstream blob check still rejects it.
No canonical-paymaster runtime was rebuilt or installed.

Earlier `VALIDATION.json` and `REVIEW_VALIDATION.json` records retain their old
source-lock hashes and test counts. They are historical evidence; the JSON
sibling of this audit records the corrected-source run.

Changes to shared executable sources require fresh A/M1 source bindings.
`SHARED_SAFETY_VALIDATION.json` records the predecessor report hashes, current
source fingerprints and the complete new test logs. Historical logs are not
renamed or relabeled. The M1 evidence writer now dates new records in the stated
Asia/Shanghai timezone instead of reusing its original hardcoded date.

## Unresolved items remain isolated

The [latest 8141 review](https://github.com/ethereum/EIPs/pull/12714#pullrequestreview-6167021393)
still asks about outside-call failure scope, warmness, delegation and BAL;
another comment asks about SELFDESTRUCT beneficiaries. The current claim-only
text is not permission to choose the remaining address interactions locally.

[Forum post 190](https://ethereum-magicians.org/t/eip-8141-frame-transaction/27617/190)
raises state-budget starvation across calls and discusses EIP-1930. This is a
security/design follow-up, not an adopted gas fallback or cap. No such rule was
added. The 8288 forum's broader aggregation schemes also do not unreserve 0x11
or authorize arbitrary verifier substitution in the current candidate.

B01–B08 remain closed. Latest full node/pool/RPC integration, adoption
composition, CL transport/retention and FOCIL stripped inclusion need their
existing specification and integration gates. Source-only checks are not
crypto qualification, and finite native tests are not a cryptographic audit.

The new [EIP-8483 Draft](https://eips.ethereum.org/EIPS/eip-8483) registers
consensus PQ material and leanXMSS proof of possession. It is a separate
validator/builder registration path, not permission to accept XMSS claims in an
8288 leanSPHINCS aggregate. Its request-type/fork coordination and CL handling
remain outside this component delivery; no request type or predeploy was added.
