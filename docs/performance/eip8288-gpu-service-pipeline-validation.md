# Incremental EIP-8288 GPU service validation

Measurement UTC date: December 10, 2026. This report concerns our independent genesis profile, `eip8288-7188434f-leanvm022-v1`. It measures provider and node interfaces for that independent network.

The HTTP/node integration, incremental public uploads, early proofs, recursive preparation and bounded tenant scheduling are implemented. The earlier25/s baseline passes its sustained-rate and latency gates. Short50/s attempts still miss deadlines. At the user's request, the frozen response-driven25/s run was stopped after about47minutes and the subsequent50/s hour was not started. Its recorded70,575 successful dependencies and470 final proofs remain partial evidence, not hour qualification. Physical T4, WAN and complete EL/CL/builder/Dora acceptance remain separate gates.

## Scope and source identity

The baseline is the requester-supplied performance requirements at `cc4d420b` and the assessment at `c7e21c3f`. The inspected parents are GPU PR7, `3fac969481738de9ed62368d97f98c83c4548ba0`, and EL PR201, `8cbe3bfa7625c9207fded60afcf945d67c237760`. Both remain separate review dependencies.

The completed 25/s baseline provider is `41a6949966ba3edfe3318dfe4dba5cca2fd14b5b`, CUDA worker SHA-256 `a6d83038da07f28ee255db1c9f35005122263a904e40baa1ed67010b1adf6343`. The frozen response-driven candidate is `c553bb3eb8e48202378506d893de6b06bcb264f2`, worker SHA-256 `497ac2775e027b1f097f512898151c965b42ccdf4fa9a40e34a7b55bc1aaecc7`. Its default refills four ordered private credits on individual replies and limits speculative recursive background reservations. Both batch/coordinator scheduling and optional coordinator background placement remain available; the latter is disabled after a worse latency trial. The earlier baseline hour does not qualify this new scheduler. Node code is `d88e874da64709575580a38b6802ba7e9c79817c`, including asynchronous release, strict v5 arrays and the partial-cache builder repair.

Proof protocol remains 5, private worker IPC remains 1 and local node SDK IPC remains 3. The local SDK is pinned to `9d84a9bf3f07f812c6ad7b7126787defa8db61f4`, verification key `bc9850ae0acf80652a049b2ca3bad5ad3ffb7960e4c6756b9ad506f6b95cd246`. The separately built node verifier is SHA-256 `89db8a95942c96df743eeac4e8b398915e0c06fb8cbd7094aa24058178a40bb0`; the continuous campaign's separate CPU-only verifier is `ba922ca5cf4db8787856ffda762f8c43d7f4858110f4331ad954c2585f5b6116`.

The frozen [EIP-8288](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md) supplies dependency coverage, wrapper and block-proof rules. Public service work units, cache sizes and scheduling budgets are implementation policy. No proof format, guest, signature scheme, verification key, signing history, fence, expected root or consensus rule changes.

## Hardware and load model

The isolated host is `10.1.1.80`: Ryzen 7 3800X, eight physical cores / 16 logical threads, 32 GiB RAM; RTX 2080 Ti reporting 22,528 MiB, SM 7.5; driver 595.112.07 and CUDA compiler 12.5.82. The board's memory capacity is nonstandard. No power, clock or driver settings were changed.

Each phase starts a clean gateway/worker group with 16 configured proving threads, two private children, a 64-unit work quantum and the existing bounded GPU pool. Each child uses eight proving threads. In the default rolling campaign, even an isolated proof uses a private child's eight-thread pool. Optional batch/coordinator placement can also use the coordinator's full pool, up to32 configured proving threads together with both children. This is not a hard whole-host CPU limit. The independent CPU verifier is a separate process. These tests use loopback HTTP and include client processing and independent verification; they exclude WAN, transaction execution, CL duties and finality.

The dataset contains 280,000 individually signed and verified public leanSPHINCS witnesses. One deliberately public key signs distinct messages. This is a distinct-message synthetic workload, not diverse-wallet mainnet qualification. The planned full hour campaigns use disjoint ranges:25/s uses indices2,500 through93,999;50/s uses97,000 through279,999. The current run was stopped before exhausting its25/s range, and its50/s hour was not started. Earlier smoke trials reuse portions of that public dataset and are reported separately. Every timed 16-input leaf must report positive GPU work and must not be a cached result.

Every second offers 25 or 50 fresh dependencies as concurrent jobs of at most 16. Thus 25/s uses 16+9, while 50/s uses 16+16+16+2. This is an explicit microburst model, not evenly spaced individual arrivals. Two authenticated tenants receive disjoint work. First-half incremental uploads precede proving submission; recursive parents are prepared in groups of four. Each tenant freezes its exact preceding 12-second dependency set and requests final closure. The two tenants' distinct final selections do not share their final proof.

The full qualification design uses3,660seconds:60seconds warmup followed by3,600seconds at the target rate. This was completed for the earlier baseline only; later stopped or short phases do not inherit that duration. Warmup failures are retained. The report retains all successful-job percentiles, every failure, all five-minute completion windows and the final-thirty-minute backlog. A missing/expired proof is never counted as completed. Every returned proof is checked by the separate CPU verifier; final statements must equal the entire frozen set. The final proof/claims files are retained.

The live resource observer records GPU utilization, memory, power, temperature and clocks every 200 ms, plus owned service/client process CPU/RSS and per-tenant queues every second. Aggregate RSS includes shared pages. Client RSS additionally includes the mapped input dataset and must not be mistaken for provider memory growth.

## Reproduction contract

Use the GPU repository's `public_load_inputs` example to create the deliberately public fixture before any timed work:

```bash
cargo run --locked --release -p leanvm-prover-service \
  --example public_load_inputs -- 280000 8 /DATA/public-load-280000.bin
```

Start a fresh gateway for each phase with `--enable-v5`, `--pipeline-workers 2`, `--pipeline-scheduling rolling`, `--threads 16`, `--work-quantum 64` and `--gpu-pool-mb 1024`. Do not select `--background-coordinator` for the default campaign. Pin the actual worker hash and source revision, provide distinct operator and named-tenant tokens, and bind loopback. The example requires a new output fixture file, avoiding accidental replacement of existing data.

For a separately requested full qualification, the unchanged harness supports these two cases against separate clean gateways. They are reproduction commands, not a claim that both were completed, and will not be resumed automatically after the user stopped long testing:

```bash
python3 crates/prover_service/tests/load_service.py \
  --endpoint http://127.0.0.1:28393 \
  --token-file /SECURE/operator.token --second-token-file /SECURE/node-b.token \
  --cpu-worker /BIN/independent-cpu-worker \
  --inputs /DATA/public-load-280000.bin --start-index 2500 \
  --rate 25 --duration 3660 --warmup 60 --output /EVIDENCE/rate25
# Restart the gateway with empty in-memory caches before this second case.
python3 crates/prover_service/tests/load_service.py \
  --endpoint http://127.0.0.1:28393 \
  --token-file /SECURE/operator.token --second-token-file /SECURE/node-b.token \
  --cpu-worker /BIN/independent-cpu-worker \
  --inputs /DATA/public-load-280000.bin --start-index 97000 \
  --rate 50 --duration 3660 --warmup 60 --output /EVIDENCE/rate50
```

Keep the source/worker/verifier receipts, complete job logs, resource samples and saved final `.proof`/`.claims` files. No compiler, fixture signer or other prover should run concurrently on the measured host. Reverify stored finals only after both timed phases end, independently deriving each window's exact statement from the public input range, rate and tenant assignment. The earlier baseline hour, aborted runs, short thread comparisons and failed coordinator-placement trial remain separate evidence; none substitutes for a completed current-candidate hour.

## Earlier baseline: completed25/s hour

All 91,500 dependencies, including 1,500 warmup dependencies, complete with zero failed jobs. The qualified hour completes 90,000 dependencies. All 12 five-minute windows complete exactly 7,500. All seven final-thirty-minute boundary samples have zero outstanding dependencies.

| Output | Count including warmup | P50 | P95 | P99 | Maximum |
| --- | ---: | ---: | ---: | ---: | ---: |
| Fresh leaf |7,320|323.8ms|396.2ms|452.3ms|1,015.7ms|
| Prepared parent |1,830|747.5ms|834.9ms|856.3ms|884.1ms|
| Exact final closure |610|975.9ms|1,047.9ms|1,110.4ms|1,147.1ms|

Five leaf completions exceed one second end to end; the P99 requirement passes. No final closure exceeds two seconds. This is not a claim that every round completes within one second. These times include the harness's result-release housekeeping, making them conservative relative to the instant of verification.

Application bodies total 728,871,873 uploaded bytes and 2,295,528,335 downloaded bytes over the full phase, approximately 0.199 MB/s ingress and 0.627 MB/s egress. Headers, TCP/TLS and unsuccessful HTTP exchanges are outside these counters. Intermediate proof downloads mean this workload's egress exceeds its raw-signature ingress; incremental upload alone does not solve provider bandwidth.

## Current candidate: user-stopped25/s run

The latest default, `c553bb3e`, records70,575 fresh dependencies completed,5,646 successful leaves,1,410 prepared parents and470 final closures. The last recorded completion is2,822.344seconds after the load base, about47minutes. No failure rows, leaf completions above1second or final closures above2seconds are recorded. This does not meet the full-hour duration gate. Work interrupted at shutdown is not counted as completed, and no exact final offered/completed equality is inferred after interruption.

| Output | Recorded count | P50 | P95 | P99 | Maximum |
| --- | ---: | ---: | ---: | ---: | ---: |
| Fresh leaf |5,646|320.0ms|595.8ms|644.2ms|755.6ms|
| Prepared parent |1,410|552.6ms|951.7ms|972.1ms|1,046.4ms|
| Exact final closure |470|657.5ms|1,026.6ms|1,047.1ms|1,091.3ms|

Compared with the earlier full baseline, observed final median/P99 improve while leaf P99 increases. This is a tradeoff, not an across-the-board speedup or a controlled equal-duration A/B claim. All returned proofs were independently checked during the original run. The470 saved proof/claim pairs are retained; no extra proof rerun was launched after the stop request.

The sampled GPU averages23.17% utilization and peaks at54%,3,904MiB VRAM and64C. Provider aggregate RSS peaks at1,277,218,816bytes. The final and preceding15-minute RSS means are1,110,548,548 and1,110,135,134bytes, respectively, with no obvious growing provider-memory trend in this interval. Client mapped-input RSS is excluded. GPU utilization is sampled busy time, not kernel occupancy or a measured hardware ceiling. On cleanup the GPU returns to0% and17MiB, with the owned load, gateway and verifier processes stopped.

The [machine-readable summary](evidence/gpu-service-pipeline-20261210/summary.json) preserves the baseline gates, partial counters, thread trials, stop receipt and raw-job hashes. Raw jobs, resource samples and original proof files remain in the recorded evidence directories.

## 50/s status

The earlier attempt is stopped after repeated deadline misses; its partial observations and failures are retained without an hour claim. Short response-driven trials below also fail. The planned frozen-candidate50/s hour was not started after the user stopped long testing. No50/s qualification follows from isolated bulk throughput or the successful baseline25/s campaign.

| Short50/s trial,180seconds | Completed / offered fresh dependencies | Successful leaf P99 | Successful final P99 |
| --- | ---: | ---: | ---: |
| Response-driven,16 proving threads |8,846 /9,000|1,051.1ms|1,510.2ms|
| Response-driven,8 proving threads |8,876 /9,000|1,151.9ms|1,924.9ms|
| Response-driven,12 proving threads |8,850 /9,000|1,110.9ms|2,046.3ms|
| Streamed coordinator background parents,16 threads |8,604 /9,000|1,234.4ms|1,478.8ms|

These percentiles describe successful outputs only. Missing/expired jobs remain failures and cannot disappear into a latency percentile. The coordinator trial saves some imports but blocks ordered replies/refill; it is retained as explicit opt-in rather than the default. None of these short runs qualifies a sustained tier.

## Third-party service implications

The [node design](../designs/eip8288-gpu-service-v5.md) and [provider wire contract](https://github.com/alt-research/leanVM-gpu/blob/codex/gpu-service-pipeline/crates/prover_service/SERVICE-V5.md) describe the implementation.

Public signatures/proofs use profile/key-bound content IDs. A customer resolves known IDs and uploads only unknown material. Immutable public objects can be adopted into another customer's own quota. Exact jobs coalesce across tenants; input IDs include complete witness bytes, so an altered invalid raw signature cannot borrow a valid proof for the same claim. Job lookup and mutable ownership stay tenant scoped. This is a public-material service, not a confidentiality service.

Many nodes following the same public workload need not multiply unique proving work by node count. Their distinct selections and recursive layouts can reduce sharing. Proof egress and each node's independent verification still scale with recipients. The 25/s result already averages about 5 Mbit/s of application proof egress for the two-tenant test workload. Capacity planning must model recipients, output frequency and recursive proofs separately from raw ingress; signature count alone is insufficient.

Bounded tenant work/request/byte credits, input pins, work quanta and global pending limits prevent unbounded queues. They do not reserve an execution deadline or attest billable work. Client cancellation drains without resetting other tenants; only the backend watchdog owns stuck-worker recovery. Resource release is not proof that the caller received or verified the result. The operator/v4 credential stays private because legacy proving deadlines can reset its worker; customers receive only named v5 tokens. TLS/mTLS termination, connection controls and routing affinity are required for an off-host deployment. Random balancing across in-memory worker groups causes epoch/material/job misses.

The measured instruction path remains `compute_75`; the kernel and proof mathematics are preserved. This keeps the Turing path used for T4 compatibility, but does not establish physical T4 memory, thermal or deadline performance. More GPU cards on a shared constrained CPU cannot be assumed to multiply capacity. Host CPU work, serialization, proof verification and egress require their own measured budgets.

## Interpretation against the original quantitative targets

The original acceptance contract separates fresh throughput, one-second round latency, two-second final handoff and complete gas-valid chain integration. Existing evidence supports the25/s service baseline on its named prior version and positive current-candidate latency/resource observations. It does not establish all operating or end-to-end gates.

The16-thread rolling50/s trial illustrates why average throughput is insufficient. Of720 offered leaf jobs,706 return and17 returned leaves still exceed one second from scheduled arrival through independent verification. Only689/720, or95.69%, complete within one second. Nearest-rank P99 at that sample size requires at least713 within the threshold. Separately, only16 of30 expected final sets return, covering4,800 of9,000 offered dependencies in completed final outputs. The98.29% successful dependency count therefore does not imply comparable final-set availability. Successful-only P99 excludes missing outputs and cannot certify the whole workload.

The harness waits on leaf futures when constructing parents and finals. A leaf failure propagates without another recovery attempt within the final two-second budget. These results fail this workload, but they are not an observed Ethereum block failure rate and do not prove that the actual node cannot recover a late cached proof. A targeted recovery case must retain both original round failure accounting and the independent final deadline; it must never publish an incomplete set.

There is also a final-statement geometry boundary. The two tenants have disjoint inputs. All610 baseline finals and470 current partial-run finals prove150 claims each at25/s; the16 successful50/s finals prove300 each. The original single-chain planning model is300 or600 global dependencies per12seconds. Two smaller final statements do not directly qualify one complete300/600-claim block statement or actual builder handoff. The earlier larger isolated merge measurements do not substitute for that exact statement under concurrent arrivals.

The current25/s P99 figures leave approximately356ms below the one-second leaf target and953ms below the two-second client-final target in loopback. These are arithmetic differences, not additional WAN budgets: remote resolve/upload/poll round trips, queue variation, actual node/header checks and EL/CL payload delivery still consume the consumer deadline. Multi-dependency demand also scales by the unique dependency union:25 transactions/s at two independent dependencies each already reaches the unqualified50/s tier.

For the2,200-dependency burst on25/s background, a simple fixed-capacity model needs roughly60–62 fresh dependencies/s across the allowed arrival/recovery window. This is only arithmetic; the real test also needs bounded admission, parent work and queue recovery. Neither the25/s offered-load observation nor earlier large-batch throughput certifies it. The specified burst/endurance, physical T4, WAN and complete-chain gates remain open.

Future development should first use short fixed schedules for50/s and one complete300/600-claim final statement, recording success/failure and the original deadlines. Preserve late valid cached results for an independently bounded final recovery check. Longer qualification remains deferred at the user's request; no new load or proof tests were started for this interpretation.

## Validation and remaining gates

The affected Go dependency8288, txpool, node and CLI suites pass under the race detector, with local build/vet. Transport/lifecycle tests cover one bounded material repair, asynchronous release ownership and exact 32-byte response arrays. Own review reproduced a builder cache shortcut that discarded an unknown remaining raw witness; the new regression fails before the fix and passes after it. The shortcut now requires one child and no remaining raw inputs. The current EL/provider pair passes all three genuine node/SDK controls: wrapper/header binding; logical256 composition, early upload, parent lineage, subset pruning, bad raw witnesses including that builder path and cached outage; and a real Node admitting mode0 over RPC, preparing it and publishing an independently verified exact mode1 round.

The Rust release workspace, strict Clippy and rustdoc checks pass. The workspace preserves its five existing ignored slow/manual cases; no new test is skipped. Manual table regeneration is not a validation command and was not used to change an oracle. Current Linux service release tests pass: CPU8 library/8 process cases, CUDA8 library/15 process cases. The process suite now automatically includes HTTP/scheduler, pipe and real-proof campaigns; the latest standalone CPU/GPU runs pass24 HTTP/scheduler cases,4 full-duplex/stream cases and12 real-proof cases; the existing12 legacy adapter/lifecycle cases also pass. Genuine CPU and GPU suites demonstrate one computation shared across eight authenticated callers, independent verification for every result, rejection of changed raw witness bytes, two leaves plus an independent parent, exact pruning and cold recovery. Cargo uses a separate verification-only process with GPU disabled; the continuous and node campaigns additionally use separately built CPU/SDK executables identified above.

The50/s deadline target remains unmet in the short tests. Next work should first use bounded, repeatable small-job/parent/final schedules and instrument their queue/import/compute/return/local-verification stages. Physical T4, WAN/proxy behavior, burst/endurance and a complete EL/CL/builder/Dora network at target rate remain separate acceptance. Longer campaigns are deferred at the user's request; do not automatically restart them. These are not inferred from the component campaign. Hosted CI is not awaited, per the user's instruction.
