# Build with pkg/ as the context. The native SDK requires glibc, not Alpine musl.
FROM golang:1.26.11-bookworm AS builder
ENV GOMAXPROCS=2
WORKDIR /src
COPY . .
ARG SOURCE_REVISION
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags "-X main.commit=${SOURCE_REVISION}" -o /out/eth2030 ./cmd/eth2030 \
    && CGO_ENABLED=0 go build -trimpath -ldflags "-X main.commit=${SOURCE_REVISION}" -o /out/pq8288-aggregator ./cmd/pq8288-aggregator
WORKDIR /src/research/pq8288
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=1 go build -tags leanvm -trimpath -o /out/pq8288-worker ./cmd/pq8288-worker \
    && CGO_ENABLED=1 go build -tags leanvm -trimpath -o /out/pq-genesis-keys ./cmd/pq-genesis-keys \
    && CGO_ENABLED=1 go build -tags leanvm -trimpath -o /out/pq-devnet-genesis ./cmd/pq-devnet-genesis

FROM ubuntu:24.04
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates libgcc-s1 \
    && rm -rf /var/lib/apt/lists/*
COPY --from=builder /out/ /usr/local/bin/
ARG SOURCE_REVISION
LABEL org.opencontainers.image.revision="${SOURCE_REVISION}" \
      org.eth2030.pq.profile="pq8288-87000095-sighash-v1"
ENTRYPOINT ["eth2030"]
