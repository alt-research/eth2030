# Public-01 upgrade

- [x] Keep the original RC3 ceremony, client checksums and signer history intact.
- [x] Pin the replacement EL for both services on a verified resume.
- [x] Check finalized transaction bodies, aggregation metadata, gas limits and gateway behavior.
- [x] Exercise the upgrade, failure and restart paths offline.
- [x] Document independent Dora staging, live acceptance, cutover and rollback.
- [x] Verify the RC3 GAR receipt, digest-pinned Docker staging and English deployment instructions.

## Dora RC3.1 and Lane 1

- [x] Verify both merges, the immutable tag, GAR publication and the digest pull.
- [x] Isolate Dora from the running RC3 instance and check the staging failure paths.
- [x] Exercise the Lane 1 probe offline with a simulated Sidecar and the real verifier.
- [x] Pin the two operator downloads.
