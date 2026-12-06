# Fresh private PQ genesis material

Build both commands in the isolated native module with `-tags leanvm`:

```sh
go build -tags leanvm -o /tmp/pq-genesis-keys ./cmd/pq-genesis-keys
go build -tags leanvm -o /tmp/pq-devnet-genesis ./cmd/pq-devnet-genesis
/tmp/pq-genesis-keys -out /absolute/new-keys -count 128 -chain-id 1337
/tmp/pq-devnet-genesis -out /absolute/new-bootstrap \
  -keys-public /absolute/new-keys/public.json
```

The first command uses a fresh random 512-bit root, ERC-8517 validator paths and
HKDF domains. It writes AES-256-CTR/PBKDF2-262144 ERC-8519 keystores into two
separate validator directories, a random 256-bit ASCII password file, typed PQ
validator definitions, public genesis records and a `.vrf` state artifact.
Account/XMSS/VRF seeds stay in memory. Outputs use exclusive creation, private
directories and mode 0600 files. An existing output directory is refused.

The VRF uses genuine leanVM 0.19.2 range-tree construction for slots `[0, 2^20)`.
The SDK derives non-openable `VRF_SURROGATE` commitments outside that range. The
slot-zero artifact contains each root, zero slot and all 31 real siblings. It
fits Lighthouse's supported first-2^20-slot signer horizon. The public manifest
records the horizon and asserts that these newly generated consensus keys have
never signed. Generation does not sign any consensus message.

Each VC receives its own half of the keystores and the common public VRF
artifact. Its first launch can explicitly use `--initialize-unused-pq-keys` for
these fresh accounts. Subsequent launches must retain its complete latest
`slashing_protection.sqlite` and owned data directory. The keystores alone are
insufficient for recovery. Keep the two key sets separate and never run another
signer for the same account concurrently. The encrypted account files and their
passwords are the backups; the generated root is not persisted.

The second command creates the exact private EL genesis, real native genesis
hash/state root, public input for `lcli pq-genesis`, and one SPHINCS-authorized
PROOF/HASCLAIM wallet transaction. It allocates real beacon/history and all
request predeploys, including the three compiler-frozen XMSS request contracts.
The transaction writes application storage and submits all three request
families. Separate disposable XMSS request keys sign those submissions once;
each reserved message is synced to a public history receipt before signing.
They are unrelated to the never-signed consensus accounts and never loaded by
a VC. The voluntary-exit record names an unknown key, so CL should ignore it;
this wire campaign does not claim an eligible validator exit.

Both commands require the real native SDK and fail closed without it. Tests
compare ERC-8517's published derivation, independently decrypt generated
ERC-8519 files, restore their actual SDK identities/VRF branches, and load the
advertised EL genesis into a real node before executing the signed transaction.
The native genesis hash, application write and exact three request records must
match. Full CL/EL/VC operation is a separate acceptance campaign.

For a sustained workload, `pq-devnet-genesis --transactions N` pre-signs up to
256 distinct consecutive wallet nonces and writes the public `transactions.json`.
Every nonce has its own stateless SPHINCS signature. Only transaction zero
contains the one-time XMSS preregistration/request signatures; later transactions
do not sign those keys again. The private wallet secret is never written out.
The default remains the original single-transaction campaign.

`--wallets W` creates up to 16 independent funded PQ accounts and distributes the
pre-signed transactions round-robin, with consecutive nonces within each account.
This permits simultaneous current-nonce pool entries without weakening the
Frame public-pool nonce policy. Genuine native execution tests cover three
wallets and reject a signature reused under another nonce.

`--eligible-exit-workload` adds one separately owned exit-only genesis validator
and moves its authenticated exit to the last pre-signed transaction. With 128
ordinary generated accounts the network therefore has **129** genesis validators;
the additional validator has no VC and can deliberately miss proposal duties.
Its only XMSS signature is reserved in request-history-2.json before signing;
its disposable secret is destroyed and must never be imported by a signer.
The operator must withhold the final transaction until the actual CL state
passes its unchanged SHARD_COMMITTEE_PERIOD and other exit checks. Preparation
and EL execution do not establish CL exit eligibility. Verify the real validator's
exit_epoch on the running finalized chain; do not count the default unknown-key
exit or an early ignored request as successful eligible-exit acceptance.
