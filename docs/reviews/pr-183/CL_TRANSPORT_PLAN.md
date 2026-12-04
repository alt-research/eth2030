# Confirmed yq fork and three-network development plan

The user corrected the organization reference and selected
`jiayaoqijia/lighthouse:eth2030`. Its rechecked head is
`e021d1bb17c16579432aa402441c82ed375a93ef`. The EL target remains canonical
`alt-research/eth2030:master@78a07b832daa3452b34719168b1a01bf47320121`.
Work is committed separately in each repository; no target branch is merged
automatically.

## Selected authorities

The [official pq-devnet-2 note](https://notes.ethereum.org/@ethpandaops/pq-devnet-2)
now targets three successive networks on December 8, 2026, with 65,536
validators on 182 nodes. Only aggregate proof transport changes between them.
The final retrieved note SHA-256 is
`d257d8b7b03d4156272cdb45599d4ec9269b99000fff730ea63320515e80986c`;
the earlier source inventory remains historical, not a qualification of the
subsequently added transports.

| Authority | Selected revision and scope |
| --- | --- |
| EIP-8141 PROOF | `c7dc1a493dac3aa607ef9aea36e7bd38aff7c49a`, current six-field native Frame profile |
| EIP-8529 WOOF | `d8b7046df4a344907247bcc3c0c5fd82834cbf41`, 392-line draft including sender AggregateID consistency |
| PQ consensus | `66f143ec87da07452e3059b0954584014043125e` |
| leanVM | `17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b`, selected 0.19.2 |
| Waggle | `b9181c6ae67b6c4d2fc843892feb4d3a1b36b6fd` |
| Retained libp2p | `3bf763f9978627d96ef45f9902cd1fcaec103879`, partial-peer recovery plus PQ telemetry |

All three selected upstream Lighthouse heads were rechecked and remain those
in the table below. The official plan uses geth ELs; it does not qualify this
additional native PROOF wallet experiment or a native EIP-8288 composition.

## Implemented candidates and executed acceptance

| Candidate | Upstream source | Review | Executed scope |
| --- | --- | --- | --- |
| Existing-fork current PROOF bridge | yq `eth2030@e021d1bb` | [CL #25](https://github.com/jiayaoqijia/lighthouse/pull/25) | 47 EL bridge tests, unchanged captured 384-validator Gloas state/root/three proofs, actual pinned Lodestar encrypted peer and real KZG validation of delivered bytes |
| pq-devnet-2, gossipsub | `4c2f21662396fee06302040813aa53812b96e59c` | [CL #24](https://github.com/jiayaoqijia/lighthouse/pull/24) | Four optimized native node cases, independent 40-block real-XMSS/reference-proof replay, selected reference and component tests |
| pq-devnet-2-waggle, 250/100ms | `54ccb90be1fe8e73de68ab1f0eec5dd5f81b3da2` | [CL #26](https://github.com/jiayaoqijia/lighthouse/pull/26) | 64 actor/topic/encrypted-vector peer cases, 145 network units including two complete-frame boundaries, three independent Python/Rust vector cases, actual encrypted real-XMSS/Reference-proof admission |
| pq-devnet-2-waggle-announce-pull, 0/0ms | `8b92b895b17b2a9f7054a95ce77bb8800692b677` | [CL #27](https://github.com/jiayaoqijia/lighthouse/pull/27) | Separate 64/145/3 transport/network/vector execution and actual encrypted admission; immediate requests, announcement-only relays, publisher pushes and four-node convergence |

Each PQ variant passes locked workspace/all-target checks and has a clean,
fixed-revision native release whose embedded commit and BN/VC help commands
were verified. The retained release sources are:

| Variant | Qualified build source | Executable SHA-256 |
| --- | --- | --- |
| Gossipsub | `c66b064d6981ce95d96c51dd30bbd0a2f4e005fc` | `07582e92a929afbf08465a3b1ecfbfbb56b408c5b72d14a6d48ffdc79d8c866c` |
| WOOF | `3416d3c9ec7e884e04f872982d32f78bfdaf7480` | `dc2f7fed32c9bced8c6eb253a06b23fec366a2684d2865e4610f346a3c089ebc` |
| Announce/pull | `737397bf89bc8f3672b12296ac6a21417349f57a` | `115faead6103cbf57a91ccd6ec974b23a98e0ba58f06e438c24f7ef321dcf429` |

Later documentation commits do not relabel those artifact sources. The CL
review directories bind exact commands, source/log hashes, historical failures,
proof backends and retained executable paths. These are native builds and
component/reference acceptance, not deployed independent-client finality.

## EIP review corrections retained in both WOOF variants

- An eligible sender's first AggregateID is retained through its complete
  tracking window, including reconnect, header rejection and aggregate
  deletion. A 128-root attack cannot queue unbounded XMSS verification.
- The complete message cap includes its unsigned-varint prefix. Tests use
  Waggle's actual protobuf codec at the mainnet/minimal limit, reject one-byte
  excess and reject an oversized declaration before a body is supplied.
  The mainnet complete-frame cap is 28,211 bytes.
- Independent Python vectors check canonical 64-chunk boundaries, SHA-256
  Merkle/SSZ/signing roots, raw Snappy pieces and maximum sizes. Codec fixtures
  use synthetic proofs/zero signatures and are explicitly invalid gossip.
- Actual encrypted admission uses real XMSS and Reference aggregate proofs,
  with wrong-leaf/invalid-proof/duplicate controls. Full proof validation
  precedes Seen and pool admission; invalid committed proofs do not penalize
  forwarding peers.
- Source comparison confirms the announce/pull production body changes only
  the two dissemination values/comments. Critical signer, proof, framed-codec
  and dependency files remain byte-identical to the WOOF base.
- Noise/curve security updates and the encoding macro's supported Syn 2
  parser satisfy audit/dependency policy without new advisory/ban exceptions.
  Focused CI covers both stacked profiles and rejects zero-test omissions.

## Merge and remaining development sequence

1. Review EL [#183](https://github.com/alt-research/eth2030/pull/183) and CL #25
   independently. #25 adds six-field decoding while preserving old state
   layouts and raw transaction trie bytes. HASCLAIM execution/proof authority
   remains in the EL; the CL bridge does not authorize a transaction.
2. Keep #24 as a separate fresh-genesis PQ candidate. Review #26 after #24,
   and #27 after #26. Use the corresponding binary and separate network
   instances for the official transport comparison. These are draft reviews,
   not authorization to upgrade an existing beacon database.
3. Before adopting the broad PQ merge for legacy networks, obtain a selected
   transition definition and implement fork-specific Validator/Builder/state
   containers plus database/upgrade qualification. Preserve the original
   captured state and roots. The current global upstream key-layout change
   still fails that capture and 15 selected legacy upgrade inputs.
4. Close the upstream aggregate scheduled-leaf statement-binding gate, then
   test genuine full-proof paired processes and independent-client finality.
   Current real-crypto reference execution records 1,082 passes, zero case
   assertion failures, 15 legacy pre-state load errors, 176 crypto-mode skips
   and 20 known skips. Static SSZ records 7,011 passes and 369 unsupported
   helpers; its arbitrary-point mode uses fake BLS and real XMSS. None of the
   skips/load errors is counted as a pass.
5. Select a normatively compatible native PROOF/aggregation composition before
   enabling it. Latest EIP-8288 `87000095e49d539ea818daadcfaacc42fdb8df6e`
   does not close the c7 witness-digest identity issue. No third tuple field or
   mixed activation is invented here. PQ DC/DA, the wider application catalog,
   public image/network admission and scale/soak remain separate unqualified
   work; the December 8 aggregate-transport note does not select them.

The existing source-blocked gates remain visible in CHECK.md. This candidate
delivery does not close them or turn historical component tests into a public
network qualification.
