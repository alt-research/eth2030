# Build with the pinned Lighthouse checkout as the context, not the EL tree.
FROM rust:1.99.1-bookworm AS builder
RUN apt-get update && apt-get -y upgrade && apt-get install -y cmake libclang-dev clang
ENV CARGO_BUILD_JOBS=2 CARGO_INCREMENTAL=1 CARGO_NET_GIT_FETCH_WITH_CLI=true
WORKDIR /lighthouse
COPY . .
ARG SOURCE_REVISION
ARG SOURCE_REPOSITORY=https://github.com/jiayaoqijia/lighthouse.git
# Source archives omit .git, which otherwise leaves telemetry commit identity
# unavailable. Fetch only the exact source commit and verify tracked source bytes
# except this deployment Dockerfile. reset --mixed supplies real Git metadata
# without replacing the supplied files.
RUN test "${#SOURCE_REVISION}" = 40 \
    && git init \
    && git remote add origin "${SOURCE_REPOSITORY}" \
    && git fetch --depth=1 origin "${SOURCE_REVISION}" \
    && git reset --mixed FETCH_HEAD \
    && git diff --quiet -- . ':!Dockerfile'
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    --mount=type=cache,id=lighthouse-target-cgu1,target=/lighthouse/target \
    touch common/eth2_network_config/build.rs common/lighthouse_version/build.rs \
    && FEATURES=spec-minimal,portable make install \
    && FEATURES=portable make install-lcli

FROM ubuntu:24.04
RUN apt-get update && apt-get install -y --no-install-recommends libssl-dev ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=builder /usr/local/cargo/bin/lighthouse /usr/local/bin/lighthouse
COPY --from=builder /usr/local/cargo/bin/lcli /usr/local/bin/lcli
COPY --from=builder /lighthouse/leanvm-revision /usr/local/share/lighthouse/leanvm-revision
ARG SOURCE_REVISION
LABEL org.opencontainers.image.revision="${SOURCE_REVISION}" \
      org.eth2030.pq.profile="pq8288-87000095-sighash-v1"
ENTRYPOINT ["lighthouse"]
