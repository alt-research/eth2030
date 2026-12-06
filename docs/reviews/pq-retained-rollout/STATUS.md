# Retained private-network rollout status

The native cold-observer experiment exposed two configuration gaps: the owned Docker network does not enable private discovery, so its private ENRs are excluded from discovery routing tables, and ordinary Compose regeneration uses only the base image/arguments, ignoring the observer image and trusted-checkpoint records established during cold-sync qualification.

The fix will affect the private-network runner only. Existing genesis, protocol encodings, roots, proof verification, validator keys, complete signing histories and production client defaults remain unchanged. Live acceptance and hosted CI remain pending.
