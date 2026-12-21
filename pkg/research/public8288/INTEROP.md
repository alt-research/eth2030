# Public 8288 interoperability corpus 1

Only for the isolated eth2030-8288-p0-v6 genesis. These are the experimental
8141 and 8288 revisions identified in profile.json. Do not substitute a newer
draft, SDK022, a legacy chain, or a v7 guest. No live keys or RPC are required.

Verify each manifest.json file SHA-256, then produce an observation object
with exactly four fields. Include client (ASCII letters, digits, dot, dash or
underscore, 1–64 characters), revision (lowercase 40-hex source commit),
manifest (lowercase SHA-256 of the exact manifest.json bytes), and observed
(the flat keys and JSON types shown in expected.json). Generate results
independently. Return the receipt and a link to reproducible client code.

* valid uses each vectors.json case's raw wire. Return 40-byte signing hash,
  transaction hash, resolved sorted unique 90-byte dependencies as lowercase
  hex without prefixes, and proof gas for all occurrences before deduplication.
  Also return the four named v6 header/SSZ commitments from the complete set.
* invalid and reject ask whether each raw input passes transaction shape
  validation. control is the valid dependency-free wire from interop.json.
* shape asks whether a CL can derive commitments. Use no transactions for
  empty, the control for inline and every valid wire in order for all. absent
  omits dependencyProof, null sends JSON null, empty sends 0x. Use the raw
  proof files for v6/v7 and 1048576 or 1048577 zero bytes for limit/over.
  A positive shape says nothing about proof validity.
* payloads.json rows give name, transaction set, proof, header transaction
  set, header proof, verifier availability and expected EL verdict. subset
  takes only the first valid wire. changed flips the last bit of v6. oversized
  is over and must fail before checking a header. Verify exact coverage and
  v6 validity, independently of the prover. Offline means unavailable.

A matching receipt is a self-report. It cannot replace independent execution,
fork negotiation, peer sync, payload import, restart and reorg trials.
