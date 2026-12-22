# RC3 private Mode 1 corpus

The [copy instructions](../../operations/public8288-rc3.en.md#copy-the-private-rc3-files) use a fixed set of signed test transactions prepared on T4 on 22 December 2026. This supplement leaves the [original inventory](../../operations/public8288-v6-20261222-rc3.json), tags and GPU archive unchanged. Its scope is a private rehearsal of the [P0 v6 profile](../../../pkg/research/public8288/profile.json).

## Inputs and checks

| Item | Value |
| --- | --- |
| EL and workload | `cfdf6b87b02db566d089439c00c1a5733a4f7101` |
| Linux amd64 workload SHA-256 | `ccd0cd64e9f01d5134c7e2786d38e3dc05bc00ebf2b8d00e2533a1aff7e7a083` |
| Ethereum.LeanPq 0.23.0-beta.3 SHA-256 | `6d209d304bdfab95077ae9b1c426df9b25fea86bb1f37159f6491e391b8cd943` |
| Original RC3 GPU archive SHA-256 | `ad563e18f642f38fcb048e601c4737dde47df35d0cd02e53ef049821e51f2c41` |
| `groups.jsonl` SHA-256 | `30a0d9f7e81747913317a8b6bcbf22efece3c883d3896fb660598b30d21c30f6` |
| `SHA256SUMS` SHA-256 | `d9e041e98c8eb9c9383b0c974093e02fb944d5eb8f2c09e80ace06738c06495d` |

The preparation job generated fresh test keys in memory and used parallel signing with the pinned native library. The tagged `workload users` command computed all signing hashes in global public-key order. The job checked the eleven files from the RC3 archive. Two independent CUDA coordinators on GPUs 0 and 1 used disposable mTLS identities, one isolated LIV3 preparation grant, generation 1 and region bytes `00 01 … 1f`. The trial tenants retained their existing grants.

The tagged `workload groups-p4` command admitted the signed transactions and generated 2,048 Mode 1 wrappers with 16 users each. The [CPU verification receipt](receipt.json) covers 473,684,678 bytes, with 1,024 groups on lane 0 and 1,024 on lane 1. Each proof digest matched a verified LIV3 selection. The checker validated group boundaries, global key order, unique transaction IDs and the absence of trailing data. It reconstructed the wrappers and verified every proof against the signing hashes. A separate 64-user control rejected an altered proof, a mismatched wrapper and an extra group.

## Repeat the offline check

Use the client build from section 3 of the guide. Set `OPS` to the checkout containing this report. Keep `EL` on the tagged runtime. The verifier uses CPU only and needs temporary space for the wrapper manifest. Run from the client shell after staging the corpus. Compare the JSON output with [receipt.json](receipt.json).

```bash
cd "$EL/pkg"
python3 -B "${OPS:?set OPS to the updated documentation checkout}/docs/reviews/rc3-corpus/verify.py" \
  "$BUILD" "/srv/artifacts/$RC-handoff/groups.jsonl" \
  30a0d9f7e81747913317a8b6bcbf22efece3c883d3896fb660598b30d21c30f6
```

The copy test used separate destination directories on T4. The client checked both digests, verified the extracted runtime and accepted the first 64 and 256 groups with the tagged reader. The GPU destination used only the archive. A second attempt to overwrite the run corpus failed. The tagged Linux test binary ran against two fresh CUDA coordinators with a separate PIP3/LIV3 tenant plan. Both `TestPublicPairLiveRecovery` (16.23 s) and `TestPublicPairLiveHandoff` (12.01 s) passed on the first 64 groups. These times cover entire test cases. Each new deployment must obtain its own plan-bound recovery receipt. Cross-host block production, sustained finality and concurrent Silver acceptance remain separate tests.

## Future replacement only

Keep this handoff immutable. To prepare a different test corpus, use a new directory with two dedicated preparation sockets and the grant above. Never add preparation rights to the trial tenants. Use the tagged serial generator below or equivalent parallel signing. The keys, proof bytes, timings and lane assignments can differ. Verify and publish a separate digest for any replacement.

```bash
cd "$EL/pkg"
python3 -B "$DEV/users.py" "$BUILD" 32768 "$RUN/users.bin"
( set -C; "$BUILD/workload" groups-p4 "$BUILD/n.nupkg" "$PREP0" "$PREP1" 32768 \
  < "$RUN/users.bin" > "$RUN/groups.jsonl" )
```
