# Consecutive 1,024-transaction public payloads

## Scope

A four-second slot requires sustained service of 256 transactions per second. The 60M gas test genesis can fit the 1,024 distinct one-signature users of this workload. More expensive wallets and unrelated transactions will reduce capacity. The previous [Mode 1 experiment](cold-stream.md) handled already aggregated 16-user origins. Its 64 proofs per inventory require substantial recursive work. This experiment starts from individual signed P0 transactions, with four fresh 256-record GPU inputs and one four-child merge. It dedicates both P40s and the RTX 2080 Ti to the EL. It does not measure concurrent Silver voting or the throughput of third-party Mode 1 proofs.

## Controlled setup

Use a fresh private native Lighthouse pair and the [public devnet procedure](../../operations/public8288-devnet.en.md) with P0, the policy worker, and the ordered PIP3/LIV3 pair. Set the following overrides on the paired launcher only.

- Generate the signed corpus once from the package and workload binary with `python3 -B devnet/public8288/users.py "$build" 4096 "$corpus"` from the EL module. Keep the resulting public signed input separate from validator data.
- Use `S3_BLOCK_STRESS=1 S3_STREAM=1 S3_MODE1_WAVE=mixed S3_MODE1_PRELOAD=0 SILVER_8288_BATCHES=256 P3_GENESIS_LEAD=94`. Set the existing corpus option `S3_MODE1_GROUPS` to the signed file. The explicit `S3_DIRECT_SOCKET` selects the direct decoder for this run. Leave gas and arrival overrides unset.
- Route that socket to a third pinned v6 CUDA service on the RTX with the first tenant's identity, region and generation 1. The harness checks three distinct live instance IDs. The P40s take one leaf each. The RTX takes two and constructs the root. Each lane keeps its session and local verifier across offers. Signatures enter this first tenant's proving service.
- The harness creates separate private `ETH2030_PUBLIC8288_BUNDLE_SOCKET` endpoints on the two ELs. This interface requires the paired stream configuration. Restrict it to cooperating local users handling public order flow. It is a local Builder input, outside JSON-RPC and peer propagation. The two ELs independently verify all 64 ordinary Mode 0 wrappers and the full aggregate. The existing pool remains capped at 1,024. A full inventory waits for the prior one to drain, stages against one head generation, and commits one journal update. Gas selection, execution, final statement validation and block import remain in force.
- Offers start 3.25 seconds after genesis at four-second intervals. Admission opens 3.75 seconds after each scheduled offer to avoid racing the preceding candidate snapshot. The proposer lookahead in this trial is 1,650 ms. A late GPU reply consumes the original time budget. The observer counts from the scheduled offer through the first matching canonical read on both ELs. It checks receipts, the two Lighthouse envelopes, commitments and the exact proof independently after two shared finalized checkpoints. Fresh VC keys are used on every genesis.

