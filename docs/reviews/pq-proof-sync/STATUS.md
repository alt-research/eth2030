# PQ historical proof synchronization status

The merged EL PR189 passed all 16 checks on both its reviewed head and merge commit. A subsequent empty-database observer experiment exposed an additional full-sync path: sequential historical proof requests exhaust the unchanged serving quota. Downloaded block RLP also omits the separately stored dependency proof, so the staging cache must retain both proof bytes and their availability.

The original observer databases and logs are retained. Both signing nodes continue running with their original keys and complete histories. The replacement observer uses a finalized checkpoint independently agreed by those nodes; weak subjectivity checks remain enabled. Its execution layer is still optimistic while this issue is being corrected. This experiment has not yet passed acceptance.

Reference: EIP-8288, Block Structure Modification, Block Validity Rules, Engine API historical retrieval and proof retention. This fix retains the approved private genesis profile and does not claim compatibility with the unresolved latest wire format.
