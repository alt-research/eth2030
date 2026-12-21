## GAR image workflow repair (2026-12-10)

PR: https://github.com/alt-research/eth2030/pull/203

The source checkout is isolated under `source/`; builds and maximum-mode cache
exports finish before cloud authentication. The exact loaded image receives
revision/startup smoke tests before any push. Registry publication subsequently
pushes that tested image, pulls its digest, and rechecks the source revision.

The PR branch now has a build-only push trigger to bootstrap workflow
registration before default-branch integration. Explicit manual dispatch
supports older source refs and a `publish=false` validation mode. The CLI and
default-branch UI requirements are documented in `.github/GAR_IMAGE.md`.

Validation so far: six local regression tests and actionlint v1.7.7 passed.
No successful
GAR publication is claimed. Repository-level publication variables are absent;
organization-level availability was checked by the live publication preflight
below. No protocol or EIP behavior is changed.

## Live validation

- Local build: `env -u GOROOT go -C pkg build ./...` and `go -C pkg test ./cmd/eth2030` passed.
- Six regression checks, actionlint v1.7.7, and syntax checks for all nine shell blocks passed.
- The first branch-push workflow registered successfully. An explicit CLI dispatch against `ci/gar-image-pq8288` with the old RC2 source and `publish=true` was accepted: https://github.com/alt-research/eth2030/actions/runs/48555479986.
- That publication attempt stopped at preflight with `Set GAR_IMAGE before publishing`; no build, authentication, or registry write occurred in that run. Required cloud variables have been requested. Live GAR authentication and publication remain blocked on configuration.
- The exact common push/verify shell block passed against an isolated local registry using a small ARM64 fixture: three tags pushed, digest pulled, and revision label verified. Fixture digest: `sha256:c9f3ebceea4be13eb2cc1357234f1275b1d06971b2629e7257651a1eb476718c`. This validates shell publication mechanics, not GAR IAM or the application images. The test container, registry data volume, and fixture image tags were removed afterwards.
- Hosted Linux/amd64 application image build and smoke validation **passed** for source `e036797d7eda75d43af6030f903a6cc99b7315d1`: https://github.com/alt-research/eth2030/actions/runs/48556303115. Build-only mode skipped all cloud-authentication and publication steps, as intended. Review-evidence-only commits do not retrigger branch builds, while tag pushes retain publication behavior.
