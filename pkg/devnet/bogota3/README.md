# Bogota devnet-3 composition qualification

This runner exercises actual native EL processes with authenticated Engine RPC,
encrypted transaction gossip, block construction/import, full-history cold sync
and disk restart. It is an **EL integration devnet with an Engine-driven consensus
harness**, not a claim of validator-driven Gloas/BLS or PQ finality. Retained
private PQ/8288 CL/EL qualification is recorded separately in the review report.

The explicit genesis selection `bogotaDevnet3: bogota-devnet3-75fa26cc-v1` requires
latest PROOF, EIP-8250 and EIP-7906 from genesis. This local selection records the
official Frames-only composition; it is not an upstream standardized genesis
field or a mainnet activation. It uses Amsterdam FCU V4 / newPayload V5 /
getPayload V6 without FOCIL inclusion-list views. Historical Hogota/Heze and
private `pq8288-87000095-sighash-v1` selections retain their original behavior.
Existing executed databases cannot silently switch between these profiles.

Build the actual node and actual pinned SDK workload generator:

```sh
env -u GOROOT go -C pkg build -o /tmp/eth2030-bogota3 ./cmd/eth2030
env -u GOROOT go -C pkg/research/pq8288 build -tags leanvm -o /tmp/bogota3-workload ./cmd/bogota3-workload
/tmp/bogota3-workload --out /absolute/new-bootstrap --root-slot 7
python3 -m pip install -r pkg/devnet/bogota3/requirements.txt
python3 pkg/devnet/bogota3/run.py --root /absolute/new-campaign --binary /tmp/eth2030-bogota3 --bootstrap /absolute/new-bootstrap
```

Both output paths must be new. The generator uses fresh stateless leanSPHINCS
keys, exports no secret keys and uses public ECDSA/P-256 fixture keys for the
other schemes. It never initializes an XMSS signing key or touches an existing
campaign. Databases, logs and results remain after all owned processes stop.
RPC and Engine ports bind only to loopback; use `--port-base` for isolation.

The unchanged upstream EIP-8250 vectors independently check identifying hashes
in Python and Go. Every live block's actual complete wire bytes are checked
against its Python-reconstructed transaction trie and RLP header hash. Receipt
frames, proof charges, ASSERT rollback, historical application values and nonce
slots must agree between peers, after restart and after empty-observer replay.
The workload includes all three real signature schemes, sequential/single-use
nonces, root publication/reference, expiry, assertion failures and invalid
signature/key/gas/root/order controls. A mempool work-budget refusal is tested
separately from consensus validity; the latter does not inherit pool limits.

For a private-PQ candidate image, `Dockerfile.el` rebuilds the EL from a tracked
source archive and preserves the immutable already-qualified SDK runtime parent.
Resolve and record the parent's actual image ID before using its verified local
reference, and pass the source's full commit as a build argument.
Never replace used XMSS keys, reinitialize signing history or reset a retained
network's genesis while updating its EL.
