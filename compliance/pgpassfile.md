# Proposed review of pgpassfile v1.0.0

**Open. No exception has been requested or granted by this document.**

OptiPod uses [pgx v5.13.0](https://github.com/jackc/pgx/blob/v5.13.0/pgconn/config.go)
for [console persistence](../internal/console/store.go). Its connection
configuration uses [pgpassfile v1.0.0](https://github.com/jackc/pgpassfile/tree/v1.0.0)
to parse PostgreSQL password files. The module is linked transitively,
unmodified, via the Go module build and pinned in [go.sum](../go.sum).
Retain the upstream [MIT license and copyright](https://github.com/jackc/pgpassfile/blob/v1.0.0/LICENSE)
in binary and image notices.

The [GitHub repository](https://api.github.com/repos/jackc/pgpassfile)
was created on 2019-03-30 and had 6 stars and 5 forks on 2026-12-15.
MIT appears on the CNCF list, but this nonstandard library did not meet
the separate usage threshold on that date. No applicable blanket decision
was identified in the review. Recheck before relying on these figures.

## Requested scope if review is still needed

Seek a decision covering the unmodified library in the Linux and macOS
console archives and Linux console images for amd64 and arm64. The
[updated import review](go-review.md) found the library only in the console
on all four targets. In v1.6.4 the standalone agent also
imported it via server types. Confirm the next agent release drops that
dependency before limiting the request to the console. Neither the
controller nor optipodctl required it in the baseline Linux import graph.

```sh
for target in ./cmd ./cmd/optipod-agent ./cmd/optipod-console ./cmd/optipodctl; do
  echo "$target"
  imports=$(CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go list -mod=readonly -deps "$target") || exit 1
  printf '%s\n' "$imports" | grep -Fx github.com/jackc/pgpassfile || echo "Absent"
done
```

Repeat for arm64 and compare with the compiled binaries and SPDX records.
Keep pgx configuration, password-file behavior and database transactions
unchanged while seeking review. Removing a checksum, excluding a module
from a report or disabling a connection option does not remove linked code.

If the [policy](https://github.com/cncf/foundation/blob/main/policies-guidance/allowed-third-party-license-policy.md)
still requires review, confirm the prospective project's route with CNCF
before an authorized maintainer uses the
[exception form](https://github.com/cncf/foundation/issues/new?template=license-exception-request.yaml).
Record the decision and applicable versions here. If denied, evaluate an
upstream driver change with password-file, TLS, connection pooling,
migration, onboarding, authentication and persistence regression tests
before changing the dependency.
