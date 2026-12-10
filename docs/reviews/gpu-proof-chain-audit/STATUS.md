# Actual GPU proof signature-chain audit

In progress on a separate branch based on PR200 head
`e0559b2dd4e06d8137a6050b9abcbeb73067def7`. The primary input is the actual
16-signature CUDA proof retained from the 2026-12-10 RTX 2080 Ti qualification,
not a replacement proof or a transport double. Official verifier/prover tools
will be pinned to SDK revision `9d84a9bf3f07f812c6ad7b7126787defa8db61f4` and
proof protocol 5, matching the deployed private genesis profile.

The audit separates three propositions: validity of each original signature
byte string; existence of valid witnesses for the exact public key/message
claims in the aggregate proof; and rejection of changed statements or invalid
witnesses. Existing proof validity does not authenticate an arbitrary replacement
signature byte string when signature bytes are not part of the public statement.
No runtime, genesis, signing history, fence or expected root will be changed.
