# EIP-8483 edba685d7f contracts

`source.md` is the unmodified CC0 EIP at the immutable revision named in
`MANIFEST.json`. The four binary files are decoded directly from its hex blocks,
in source order. Verify them offline with `python3 tools/eip8483/extract_contracts.py`.
The verifier refuses differences; it does not regenerate or overwrite fixtures.

Addresses and CREATE2 salts are TBD upstream. These are bytecode artifacts, not
canonical Ethereum allocations. Use explicit devnet addresses and an owned
genesis. Imported allocations and existing empty/custom accounts are preserved.
The real EVM executes the embedded leanXMSS verifier; no native verification
shortcut or unrelated leanSPHINCS implementation stands in for it.
