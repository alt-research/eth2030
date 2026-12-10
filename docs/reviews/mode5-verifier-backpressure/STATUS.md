# Mode5 bounded verification backpressure

Based on PR199 head `620df1b6723b0a81f258d8b970136a7de122f6ac`, preserving the
existing CPU HTTP v3, independent HTTP v4 and locally pinned SDK022 verifier.
The observed failure is transient contention for one local verification slot:
Engine validation receives `ErrBusy`, and CL2 briefly reports its EL offline.

The intended repair bounds and serializes waiting verification requests while
honoring cancellation and the original deadlines. Proof generation retains its
existing admission and separate remote-prover budget. No cryptographic check,
expected root, profile, signing history or fence will be replaced or bypassed.

Reproduction and regression work are in progress. The running nine-service
network and its advanced histories remain authoritative; do not restore an older
snapshot. The user authorized local reacceptance and a separate PR, and explicitly
waived waiting for CI.
