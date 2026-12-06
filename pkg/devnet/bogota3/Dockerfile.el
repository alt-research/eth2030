# The parent supplies the already qualified, unchanged SDK worker and glibc.
# Pass its immutable image ID; the EL itself is rebuilt from this exact source.
ARG PQ_RUNTIME
FROM golang:1.26.11-bookworm AS builder
ENV GOMAXPROCS=2
WORKDIR /src
COPY . .
ARG SOURCE_REVISION
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags "-X main.commit=${SOURCE_REVISION}" -o /out/eth2030 ./cmd/eth2030

FROM ${PQ_RUNTIME}
COPY --from=builder /out/eth2030 /usr/local/bin/eth2030
ARG SOURCE_REVISION
ARG PQ_RUNTIME
LABEL org.opencontainers.image.revision="${SOURCE_REVISION}" \
      org.eth2030.pq.runtime-parent="${PQ_RUNTIME}"
