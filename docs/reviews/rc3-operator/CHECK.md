# RC3 persistent devnet documentation

- [x] Check lifecycle and startup arguments against both RC3 tags.
- [x] Separate first commissioning, ordinary starts and optional traffic.
- [x] Check command syntax, release identity and signing-history safeguards offline.

Checks used the RC3 execution and Lighthouse source pins, Bash syntax checks, mock systemd, HTTP and RPC calls and a synthetic registry with empty fixture files. Both initial VC calls used the initialization flag. Neither resume call did. A missing database and an extra key assignment were rejected. No live services or real signing keys were used.
