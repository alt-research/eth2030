# RC3 persistent devnet documentation

- [x] Check lifecycle and startup arguments against both RC3 tags.
- [x] Separate first commissioning, ordinary starts and optional traffic.
- [x] Check command syntax, release identity and signing-history safeguards offline.

## Restart review

- [x] Check pinned client data paths, key assignment and slashing database schema.
- [x] Exercise initial startup, interrupted provisioning, stop and cold resume.
- [x] Reject partial, stale or inconsistent signing state before starting services.
- [x] Validate the updated runbook and operator commands offline.

The lifecycle test uses the RC3 launch tool with synthetic EL responses, a minimal test registry, disposable SQLite databases, a stubbed user manager and simulated service commands. It verifies the boot peer arguments, a pre-genesis restart with a partial key move, an extra key tree, service ordering, two resumes, and the failure paths for a busy lock, missing bus, wrong manifest, missing stores, changed assignments, corrupt or swapped databases, pending SQLite state and stale history. It exercises the runbook's socket recovery with real local Unix sockets.

Run from the repository root with Bash, Python 3, PyYAML, jq, sha256sum and OpenSSL.

```bash
bash -n docs/operations/rc3-operator.sh
bash docs/reviews/rc3-operator/test-operator.sh
(cd pkg/devnet/public8288 && python3 -B -m unittest test_launch test_tenant_binding test_tenant_ops)
```

No actual nodes, GPU lanes, signer keys or existing databases were used. Host restart, public reachability and sustained finality still need a live operator rehearsal.
