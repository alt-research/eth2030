# Full merged-mainline PQ devnet acceptance

- [x] Verify EL PR188 is merged at 5b2bac96 and CL eth2030 is ff839e84.
- [x] Read both requested ethpandaops notes directly, including the 5 December devnet-3 draft; distinguish tentative targets from final pins.
- [ ] Record exact source/image/build identities and preserve every existing implementation, fixture, key and signing history.
- [ ] Run the complete private genesis network from merged source, including paired EL/CL/VC, explorer, transaction workload and measurement collection.
- [ ] Verify genuine PQ signatures and nonempty EL aggregates, independent claim/header reconstruction, exact requests, application effects and common nonoptimistic finality.
- [ ] Exercise gossipsub, waggle and announce/pull with identical genesis/configuration; retain complete histories through restarts and require new finality after recovery.
- [ ] Exercise peer catch-up, sustained transactions, RPC/receipt consistency and bounded resource use; investigate every persistent error instead of hiding it.
- [ ] Compare official devnet-2 pins/geometry/telemetry and draft devnet-3 single-layer SDK/leaf/lineage/network changes against concrete implementation and actual run evidence.
- [ ] Fix discovered bugs using pinned EIP/spec authority, add meaningful regression tests, build locally and commit only owned changes.
- [ ] Publish source-specific public results and remaining gaps; keep all secrets and complete signer databases private. Require applicable CI before any normal merge.
