# Demonstrating GPU aggregation on the ETH2030 experimental network

**20 December 2026 · Ready for a recorded engineering demonstration.** Open the [offline page](public8288-demo.html) in a browser. It includes four selected traces from the [second isolated run](public8288-silver-repeat.md). It makes no calls to the lab. A viewer can inspect hashes, but needs the actual signed block and proof bytes for independent verification.

## A short walkthrough

1. Select block 2. The [generator](../../pkg/devnet/public8288/signed.go) rotates 16 sender addresses and reuses a fresh per-run set of 16 public keys. One Mode 0 wrapper carries one transaction with 16 Mode 5 declarations. The [wallet](../../pkg/devnet/public8288/signed.py) tests the first key's claim. The proof covers every declared signature. The run measures neither 16 transactions per block nor a 16-of-16 multisig wallet.
2. Show the digest and commitments. EL2 accepts the RPC call. EL1 admits the wrapper from a peer. Both schedule preparation. The selected EL checks the v6 result locally. The [observer](../../pkg/devnet/public8288/soak.py) compares Engine and historical Lighthouse bytes on both pairs. A [separate process](../../pkg/devnet/public8288/verify.go) recomputes the candidate and rechecks both commitments with the same pinned library. Two nodes using the same implementation do not establish cross-client interoperability.
3. Select block 403. Its 2,496.825 ms preparation and 602.953 ms Builder stage overlap. The latter includes a 565.960 ms wait. Neither is GPU kernel time. Submission to the later of the two EL acceptances took 3,482.737 ms. This event precedes consensus finality. Block 1 shows pipelined admission and block 2,084 shows the second producer.
4. Separate the workloads. One P40 handled v6 Builder traffic on a four-second chain. A second P40 ran the four-stream v6/v7 load. A separate Silver network used v9 on an RTX 2080 Ti. Only the first path included the signed P0 transactions. The lab is stopped after capture. The persistent GPU endpoints do not expose a public testnet.

## Evidence boundaries

Rechecked both closed captures against the hashes in the [first](public8288-silver-isolation-4096.json) and [second](public8288-silver-repeat-4096.json) summaries. Both passed signed canonical, per-node acceptance, Builder timing, envelope import, Silver position and finalized-tail reconciliation. This review used the retained observations, without re-executing private chains.

* In each run, the same 2,084 snapshot identifiers appeared on both nodes, for 4,168 preparations. The selected node reported one tree for each canonical result, 2,083 via PRE3 followed by SEL3 and one via UPL3 followed by FIN3. No selected trace used the small CPU path. A final selection cache hit is compatible with new GPU work during preparation. Independent tenant preparation is distinct from retried work after timeout. These counts do not measure physical kernel launches.
* In the second run, proof length ranged from 165,904 to 169,776 bytes. The mean was 167,992 bytes versus 90,336 bytes of raw signatures. Both runs averaged about 1.86 times the signature bytes. This excludes wrapper, transaction and transport overhead. The 4.569 s maximum selection interval measures cadence with a 4 s slot. The 272.981 ms Builder p95 excludes earlier preparation. For each block, subtract the included transaction's sent time from the later first canonical acceptance on either EL. The nearest-rank p95 was 3,488.515 ms. Both ELs and the generator shared a host clock.
* Chain throughput was scheduled at one transaction per four seconds. No block in these two runs combined distinct transactions. Separate [signed fork tests](public8288-signed-reorg.md) covered two transactions and 32 claims. [P2](public8288-p2.md) and [P3](public8288-p3.md) covered subsets and pre-aggregated inputs separately. These are different workloads.

## Protocol status at review

The [EF overview](https://pq.ethereum.org/briefs/eip8288/) describes draft work. The [P0 decision](../designs/eip8288-public-p0.md) documents an independent profile. Its 90-byte encoding, 36-byte keys, digest projection and claim lookup differ from the [8288 draft](https://eips.ethereum.org/EIPS/eip-8288), which has 96-byte entries and unresolved digest and verifier parameters. The [proof-frame proposal](https://github.com/ethereum/EIPs/pull/12787) remains a draft.

The [updated 8141](https://eips.ethereum.org/EIPS/eip-8141) uses SHAKE256 for signing. The pinned [EL implementation](../../pkg/core/types/public8288.go) uses the prior Keccak construction. The wallet also uses the old TXPARAM signing-hash accessor. Fee schedules diverge, including the [new proof floor](https://github.com/ethereum/EIPs/pull/12919). Preserve historical P0 bytes and introduce a separate version for future interoperability.

The [peer relay](../../pkg/node/public8288_peer.go) sends original groups and can re-prove a subset. It uses p0dep/1, without the [8437](https://eips.ethereum.org/EIPS/eip-8437) announcement and retrieval protocol. The [P0 genesis checks](../../pkg/core/config/dependency8288.go) exclude inclusion lists. The demonstration does not cover a network-wide, recurring merge and discard cycle with FOCIL.

## Before a public interoperability claim

Run a multi-sender workload with several eligible wrappers per block, a proof-only child, competing candidates and forced exclusion. Publish a replayable test vector with the exact header, typed transactions, proof bytes, commitments, version pins and verifier command. Correlate the selected proof to a redacted service trace. Measure raw and proof bytes, inclusion latency and throughput over a batch-size sweep against a matched CPU baseline. For a public launch, also qualify a second implementation, public bootstrap and history sync, WAN failures and operator recovery. Share only the offline page until review of the public bundle.
