# Full PQ devnet acceptance status — 6 December 2026

The approved private fresh-genesis profile is functionally accepted on the full
native service topology. Two distinct campaigns finalized 272 transactions in
total. The three-wallet campaign finalized 144 transactions on three EL/CL peers;
all 67 nonempty aggregate blocks passed independent SDK verification and both
negative controls. Three independent trie checks per block verify all 201 exact
wire commitments. Every one of 144 explorer database rows and pages matches
native RPC data. The separate exit-only validator reached exited_unslashed at
finalized epoch 93. Complete signing histories and the original explorer data
remain retained; nine stopped signer backups were rehashed and integrity-checked.

The full results, source/image identities, actual resource and telemetry scope,
known initial failures, fixes and limitations are in RESULTS.md and RESULTS.json.
COMPARISON.md records both requested official notes; PLAN.md separates the
accepted private profile from official scale/interoperability and draft
single-layer/latest-wire work. Old telemetry context records with empty build
revisions remain explicitly invalid; corrected capture is validated separately.

CL31 and Dora1/2 are merged into their eth2030 branches, with the original yq
lineage and both independent beacon clients retained. EL189 publishes the runner
and source-bound acceptance. Final mainline merge is governed by the exact PR
head's normal hosted checks and required independent review. The accepted live
network stays running on loopback explorer port 50080; the exit campaign is
cleanly stopped with its data and complete histories preserved.
