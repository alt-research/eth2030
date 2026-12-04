# Native devnet discovery integration

The unmodified selected ethereum-package launcher passes discovery.v4=false
and discovery.v5=true. The native CLI previously rejected those flags, before
creating a node. Its standalone in-memory DiscV5 research helper has a no-op
transport and cannot satisfy this requirement.

The explicit flags now select authenticated UDP discovery in the actual P2P
server using the already pinned go-ethereum v1.17.10 discovery implementation.
Authority: EIP-778 in refs/EIPs at ade9e9cab7e148bba4cd293f916a4a189cd7a8aa,
and the devp2p Node Discovery v5.1 protocol. The persisted RLPx key signs ENRs;
the discovery database retains record sequence state. No new cryptographic
primitive, SDK revision, consensus activation or transaction composition is
introduced. Unspecified discovery flags preserve existing static-peer behavior.

Both discovery versions can share one UDP socket. Shutdown closes the primary
V4 reader before its V5 unhandled-packet consumer. Startup failure releases the
socket, discovery database and native node resources. Discovered candidates are
bounded atomically; newer authenticated record sequences update endpoints,
older records and remote attempts to replace configured static endpoints fail.
The existing dial loop now consumes these verified candidates as well as
configured peers.

Focused regressions execute actual loopback V5 challenge/session/PING exchange,
reject a wrong identity at a real endpoint, exchange V4 and V5 on a shared
socket, detect shutdown deadlock, exercise UDP-bind failure/database reopening,
and race untrusted candidate admission against exact limits. Native startup
rollback/retry and CLI selection/malformed-value controls cover the real node
boundary. These tests do not certify public discovery scale or optional
TopDisc extensions. Paired CL/EL process acceptance is recorded separately.
