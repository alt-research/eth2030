# Public8288 RC3 source reconciliation

## Why the merged build differed

[GPU PR 28](https://github.com/alt-research/leanVM-gpu/pull/28) merged at `52bda0495`. It applied the v6 changes to a branch that lacked the earlier service work. Three release inputs have distinct roles.

| Input | How the combined build uses it |
| --- | --- |
| Coordinator and Sidecar at `020d0412c` | Compare the Rust service sources, lockfile, device rules and profile pins before building the combined checkout. |
| v6 CUDA worker at `dc7d0f0c0` | Build the parallel child checks from the combined checkout with the original guest, CUDA donor and policy. |
| Controls at `2554692b7` | Read the original worker source from Git for both CPU verifiers and the comparison v7 CUDA build. |

[GPU PR 29](https://github.com/alt-research/leanVM-gpu/pull/29) integrates the missing history through the measured worker tests. It retains the newer upstream bindings and reference fixture. The restored service checks GPU work for large and recursive Silver requests, reuses verified groups and restores device placement, queue and CUDA changes. The independent Silver operator tooling remains pinned separately. Running the v6 build does not start Silver.

## Build comparison

On the reference four-T4 machine, a fresh build at `637601ef3` reproduced the coordinator and Sidecar. Building every profile directly with a random source directory produced a different worker and registry despite successful CPU verification. Rust embedded the source directories in the binaries. The release also used the older worker for the controls. Recreating the original paths and selecting the correct source for each profile reproduced both controls, both CUDA executables, both native libraries and the registry.

| SHA-256 | Ordinary build | RC3 rebuild |
| --- | --- | --- |
| v6 CUDA executable | `1881d82894681b599789090b375310a084657bdb35315be60d36e7cac90c78ac` | `8bf5d921164b5fa12de0d572d848698b8424b7b2fbc721e643d0b3127350d06f` |
| Registry | `fa2836b3254f91139fec0bc0f907d2e200d2797a58c5fb181abb16354a049697` | `87de1414fc741c6c483f7805fb3e8884e71669a723dd6285fd3c0507753ab62f` |

The first concurrent recipe exposed a Git config lock collision when CPU and CUDA both initialized the upstream cache. The [deployment recipe](../../operations/public8288-rc3.en.md#rebuild-the-archive-from-the-combined-source) at `a28d2add8baff7d910074c8464870bda77474070` serializes initialization and fetches, and checks all eleven runtime files and the final compressed bytes against the unchanged [inventory](../../operations/public8288-v6-20261222-rc3.json).

## Final build and smoke test

On 22 December 2026 the recipe ran from a fresh checkout at `a28d2add8`. GitHub's test merge `f19a96f99` of PR 29 into `52bda0495` had the same Git tree as the T4 build, `f26a6efc4f9aa4f2ec144bd58da5d090d4a99738`. This comparison identifies the reviewed sources. The test merge is temporary. Use the build revision in the guide and verify the tree again after merging.

- The rebuilt private archive contained 36,829,603 bytes and matched the original archive byte for byte. Its SHA-256 was `ad563e18f642f38fcb048e601c4737dde47df35d0cd02e53ef049821e51f2c41`.
- On GPUs 0, 1 and 2, three coordinators and five Sidecars exercised two tenants over loopback. Each coordinator produced a 214,816-byte proof from the same 256 public records. The CPU verifier accepted all three. Their SHA-256 was `0a614f6f423ed9911a9c448c26c5d691fc46575ba05f39953de6ec5ef4d5c2e0`.
- The separate protocol 9 worker on GPU 3 passed CPU comparison and fallback checks, including two 256-record CUDA runs with five GPU trees each. The serial and parallel v6 child check also passed.
- Local Rust workspace tests passed 493 cases with six ignored. The separate profile, Sidecar and service library suites passed 78 tests. Formatting, Clippy, Rust documentation, offline cargo-machete and 22 Python launcher, rebuild and fleet tests passed. A fresh shallow checkout through local mirrors verified all 13 release pins and the combined source. All 183 Public8288 Python tests passed.

The T4 build used a prepopulated upstream Git cache and offline Cargo dependencies. The archive is private. The release tags, EL profile, SDK022, old 8288 behavior and signing histories are unchanged. This check covers the GPU deployment. Cross-host EL, Lighthouse, validator and concurrent Silver chain acceptance remains open.
