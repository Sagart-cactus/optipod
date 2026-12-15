# Go dependency licensing review

**Reviewed 2026-12-15.** This assessment covers [OptiPod's integration tree](https://github.com/Sagart-cactus/optipod/tree/22084289ce120915793a92ff0cd6040ff4920e21),
based on v1.6.4, including [agent protocol separation](https://github.com/Sagart-cactus/optipod/pull/111).
It records evidence for review. No exception was requested or granted here.

## Keep PostgreSQL behavior intact

The [CNCF policy](https://github.com/cncf/foundation/blob/35a1370c153f425c3ad51e1504c589c295c8af7a/policies-guidance/allowed-third-party-license-policy.md)
allows Apache-2.0 dependencies directly. Automatic approval of other
components requires eligible terms, eligible sourcing and evidence of use.
For a nonstandard library, the GitHub repository must be at least a year old
with at least 10 stars or 10 forks.

**Open for the console only.** OptiPod calls `pgxpool.ParseConfig` in
`internal/console/store.go`. [pgx v5.13.0](https://github.com/jackc/pgx/blob/v5.13.0/pgconn/config.go#L648)
reads PostgreSQL password files using [pgpassfile v1.0.0](https://github.com/jackc/pgpassfile/blob/v1.0.0/LICENSE).
The library is MIT-licensed and fetched as an unmodified Go module.
Its [repository](https://api.github.com/repos/jackc/pgpassfile) was created
2019-03-30 and had 6 stars and 5 forks. The [Go package index](https://pkg.go.dev/github.com/jackc/pgpassfile@v1.0.0)
listed 46 importing modules. This supports a review request but does not
satisfy the GitHub test. The [CNCF decision register](https://exceptions.cncf.io/)
and a public foundation issue search yielded no matching decision.

Keep pgx, password-file support, pooling and TLS unchanged. Retain the MIT
notice in both console images and downloadable console archives. Recheck
the counts before filing. If still below threshold, confirm the
prospective-project route and seek a [scoped CNCF decision](https://contribute.cncf.io/resources/how-to/submit-license-exception-request/)
for the unmodified library linked into Linux and macOS console binaries
and Linux images on amd64 and arm64. Verify the next agent binaries and
SBOMs before excluding them from scope. The v1.6.4 agent still included it.

## Other dispositions

- Of 98 modules imported by the commands, 50 had Apache-only signals. No GPL, LGPL, AGPL,
  SSPL or BUSL signal appeared in the Go root-license scan. The other 48 mapped
  to 41 GitHub repositories. Only pgpassfile fell below the usage threshold.
  [pgservicefile](https://api.github.com/repos/jackc/pgservicefile) qualified
  narrowly at 10 stars and 7 forks. The seven additional test modules and
  the non-Apache declaration outside those imports also met the usage test.
- The two command-level BSD-family signals both include source retention,
  binary reproduction and non-endorsement clauses. Preserve the exact
  [ANTLR](https://github.com/antlr4-go/antlr/blob/v4.13.1/LICENSE) and
  [go-difflib](https://github.com/pmezard/go-difflib/blob/5d4384ee4fb2/LICENSE)
  texts. The inventory's labels alone do not establish full-file clearance.
- **Graph only.** None of the 16 MPL-2.0 entries, [CC0 goe](https://github.com/pascaldekloe/goe/blob/57f6aae5913c/LICENSE)
  or logex appeared in the command or Linux amd64 test imports checked, or
  by module name in the six historical image SPDX documents. Their selected
  versions have only `/go.mod` checksums in [go.sum](https://github.com/Sagart-cactus/optipod/blob/v1.6.4/go.sum).
  Leave the graph intact. Reopen review before importing or bundling them.
- The [495 CNCF records](https://cncf-license-exceptions.netlify.app/exceptions.json)
  dated through 2026-09-07 include conditional all-project approvals for
  11 MPL names under `github.com/hashicorp/` — `consul/api`, `errwrap`,
  `go-cleanhttp`, `go-immutable-radix`, `go-multierror`, `go-rootcerts`,
  `go-sockaddr`, `go-uuid`, `golang-lru`, `hcl` and `serf`. Verify unmodified
  third-party storage or upstream build-time retrieval if used. No matching
  all-project records were found for HashiCorp `consul/sdk`, `logutils`,
  `memberlist`, `mitchellh/cli`, `mitchellh/gox` or CC0 `goe`.
- **logex remains unresolved at v1.1.10.** An [older pprof requirement](https://github.com/google/pprof/blob/cbba55b83ad5/go.mod#L6)
  references it. The [seven-file module archive](https://proxy.golang.org/github.com/chzyer/logex/@v/v1.1.10.zip)
  contained no license or source grant. The [maintainer confirmed a later release](https://github.com/chzyer/logex/issues/5#issuecomment-1107840114)
  and [v1.2.0 includes MIT](https://github.com/chzyer/logex/blob/v1.2.0/LICENSE).
  Do not apply that later grant retroactively. If code becomes necessary,
  review a licensed tag and test compatibility first.

## Reproduction and limits

Go 1.26.0 selected the same 309 third-party modules as v1.6.4. With
`CGO_ENABLED=0`, both architectures produced these unique dependency
module counts for each platform.

| Platform | Controller | Standalone agent | Console | optipodctl |
| --- | ---: | ---: | ---: | ---: |
| Linux | 92 | 62 | 69 | 62 |
| macOS | 92 | 61 | 68 | 61 |

Use `go list -mod=readonly -m all`, `go mod graph`, and
`go list -mod=readonly -deps -f '{{with .Module}}{{.Path}}{{end}}' <target>`
for each GOOS and GOARCH pair. Deduplicate and exclude the project module.
Repeat with `-test ./...` on Linux amd64. The union was 98 modules imported by the commands
plus 7 test modules, leaving 3 other declarations and 201 graph-only entries.
This review used package reachability and historical license signals.
Compare `go version -m`, final archives, notices and SBOMs for the actual
release. Nested code, alternate build tags and non-Go content need separate review.
