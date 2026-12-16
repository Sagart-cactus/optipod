# Dependency license review

The [CNCF policy](https://github.com/cncf/foundation/blob/main/policies-guidance/allowed-third-party-license-policy.md)
distinguishes Apache-2.0 components from other licenses. For automatic
approval of a non-Apache component, verify all three conditions.

1. Verify from versioned upstream files that the complete component can be
   licensed under the approved list, including any applicable Apache-2.0
   terms. Preserve licenses, copyrights, attribution and notices.
2. Record unmodified storage in a designated third-party directory or,
   for components kept outside this repository, retrieval from upstream or
   a package repository during install or build.
3. Verify standard library status or a GitHub repository at least 12 months
   old with at least 10 stars or 10 forks. Record the date and source.

Review [existing decisions](https://exceptions.cncf.io/) for the applicable
project, version and use. Document the exact scope of any exception.
Escalate unresolved cases before distribution. Never translate unknown
licenses to a permissive default. Review GPL, LGPL, AGPL, SSPL, BUSL and
custom terms explicitly, including bundled code and combined expressions.

## Reviewing a dependency change

With Python 3, Ruby and the Go toolchain installed, run from the project root
against the committed PR head. Use the actual base branch for your PR.

```sh
python3 -B -m unittest discover -s compliance
python3 -B compliance/check.py "$(git merge-base HEAD origin/main)"
```

CI compares the proposed merge with the event's base SHA. It checks Go
requirements, replacements, tools, exclusions and sums, npm dependency
specifications and lock entries, Helm dependency declarations, lockfiles
and packaged chart archives. Nested Go module files, workspaces and npm
shrinkwrap files receive whole-file review. Keep a lockfile with each npm project. It does not install npm packages. It flags
new records, including changes to integrity, license metadata and scope.
Removed records require no entry. Dependabot changes also need evidence. Review changes to the check itself.

For each new record use the key printed after the diagnostic prefix in
[reviews.json](reviews.json). Include links to versioned source and license
files, distribution scope, usage evidence and the review date. For example,
the following illustrates the format for a hypothetical dependency.

```json
{
  "go example.org/library@v1.0.0 indirect": {
    "license": "Apache-2.0",
    "scope": "Linked into the controller",
    "evidence": "https://example.org/library/v1.0.0/LICENSE and upstream NOTICE",
    "disposition": "Include both files in the controller notices"
  }
}
```

A disposition is mandatory for nonlisted terms and mismatches with npm
metadata. Explain the selected alternative, exclusion from distribution
or applicable approval. The check validates presence of evidence. Reviewers
must verify its accuracy and reject unsupported claims. Changes to import
reachability, source headers, generated assets, image layers, workflow
tools and external downloads need separate review even if manifests are
unchanged. Repeat the inventory for each release.

## Release evidence

- [Go imports and license review](go-review.md) describes the controller,
  console, agent and CLI dependency graphs on Linux and macOS.
- [Review of the v1.6.4 image layers](image-review.md) maps the package
  metadata to files and distinguishes runtime data from build tools.
- [Website review](web-review.md) covers the MiniSearch implementation, earlier Pagefind releases,
  attribution, public notices and outstanding license questions.
- The console archive build includes the project license and notices
  generated from each executable. The archive workflow checks all four
  target platforms before uploading the artifacts.

To compare an image inventory against the Debian records and expected
third-party Go modules, place the six extracted SPDX documents in one
directory and run the offline check. Omit the flag for Debian alone.

```sh
python3 -B compliance/image_review.py artifacts/sbom --go-modules
```

Use `sbom-amd64.json` and `sbom-arm64.json` for the controller. For the
other four files add the component before the architecture, for example
`sbom-console-arm64.json` or `sbom-agent-amd64.json`. A difference requires
manual review. An exact match still requires verifying the image digests,
notices and availability of corresponding source. The command never contacts
a registry or changes a release.

The [Go inventory](image-modules.csv) covers third-party modules for the
three Linux executables. The comparison checks package names, versions,
package URLs, source binary paths and SHA-256 values against the decoded
Go module sums in [go.sum](../go.sum). These values identify module
contents. The image and application file digests need separate verification.
The project module, Go standard library and toolchain are outside this check.
Changes to scanner metadata can also produce findings.

The release workflow runs the comparison in a separate read-only job after
the controller and component SBOMs are available. Check the job summary and
the `debian-review` artifact for missing documents, changes and tool errors.
The comparison is advisory. It leaves publication and signed downloads
unchanged and skips legacy recovery.

### Rebuilding the proposed Go inventory

Use a clean checkout and the Go toolchain for the release. Stage the
executables from both architectures or build local comparison binaries
as below. Record the source revision, toolchain and artifact provenance.

```sh
set -eu
stage=$(mktemp -d)
for arch in amd64 arm64; do
  mkdir "$stage/$arch"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -mod=readonly -o "$stage/$arch/manager" cmd/main.go
  for name in optipod-agent optipod-console; do
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -mod=readonly -trimpath -o "$stage/$arch/$name" "./cmd/$name"
  done
done
python3 -B compliance/go_inventory.py "$stage" > "$stage/proposed.csv"
diff -u compliance/image-modules.csv "$stage/proposed.csv"
```

The generator uses `go version -m -json` without executing the staged
binaries. It stops on replacements, invalid module sums, wrong targets or
differences between the architecture lists. Inspect any differences before
updating the CSV. If a module becomes reachable in a new artifact, review
its terms and notice coverage even when the lockfile has not changed.
Recheck the actual release executables and signed inventories independently.

### Website and chart notices

After `npm ci` and `npm run build` in `website`, run from the repository root.

```sh
python3 -B compliance/website_review.py website > pages.sha256
(cd website/dist && shasum -a 256 -c ../../pages.sha256)
```

The PR and deployment workflows check the notice files and links, native Pagefind
exclusions, the search index and its section links. Pages builds retain the
`pages-checksums` artifact outside the site. Check it against the extracted
Pages artifact from the same run. A matching hash confirms file identity,
not license approval. The checksum list excludes hidden files, like the
Pages upload. Keep the generated site free of symlinks.

If the local PostgreSQL subchart changes, refresh the tracked archive with
`helm dependency build charts/optipod-console --skip-refresh`. Check the
packaged license, values and template with the compliance tests and add
review evidence for the new digest. Compare rendered manifests before and
after. Review external container images separately.

## Baseline and open work

[The historical inventory](v1.6.4-inventory.csv) records 1,813 observations
for [v1.6.4](https://github.com/Sagart-cactus/optipod/tree/v1.6.4) in
December 2026. Its rows include repeated packages across artifacts.
License signals are preliminary. The change check leaves this baseline
open for review and does not treat its records as approvals.

| Evidence | Coverage | Follow-up |
| --- | --- | --- |
| Go | 309 selected modules. 98 in Linux amd64 command imports, 7 additional test imports, 3 other declarations and 201 graph-only entries. | Recheck root license text and nested material against each binary. Review [pgpassfile](pgpassfile.md), BSD variants, 16 MPL signals, CC0 and the unresolved logex module. |
| npm | 963 website and 2 browser-test lock entries. Includes optional platforms and transitives. | Rebuild and inspect emitted assets. Separate Sharp/libvips platform packages and build tools from shipped fonts, scripts and data. A dev flag alone cannot establish distribution. |
| Images | 512 SPDX package records from six controller, agent and console platform documents. 470 declared NOASSERTION. | Trace Debian base-files, netbase and ca-certificates GPL/MPL signals to files in the final layers. Review licenses, source obligations and exception scope by digest. |
| CI | 27 hook or action references, checked at upstream repository level. | Review downloaded tools separately. GPL tools such as yamllint and golangci-lint run during development. Check for redistribution before packaging any tool. |

For a new release, compare `go list -m all` with `go list -deps` for each
target and `go version -m` on each built executable. Compare npm lock
integrities to upstream metadata and unpack uncertain tarballs. Inspect the
static site output, chart archives and all platform SBOMs. Preserve the
historical inventory when recording updated findings.
