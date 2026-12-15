# Go dependency notices

The manager, console and standalone agent images each include OptiPod's
`LICENSE` and a binary-specific `THIRD_PARTY_NOTICES` under
`/usr/share/doc/optipod/`. The generator runs on the build host and reads
Go build metadata without executing the target binary.

For standalone manager releases, download the matching
`optipod-<os>-<arch>.NOTICES.txt` alongside each binary. It contains the
project's `LICENSE` followed by the Go notices for that build. Both files
are covered by `checksums.txt` and the signed `SHA256SUMS`. The historical
v1.6.1 recovery workflow keeps its original binary-only artifacts.

To reproduce the notices for an existing binary, run from the same module
checkout with the same Go toolchain and populated module cache.

```sh
go run ./internal/tools/notices /path/to/optipod-agent > THIRD_PARTY_NOTICES
```

The output includes Go's root license and patent files plus recognized
license, notice, copyright and patent files from the linked modules. It
includes nested files conservatively, even when only part of a module is
used. The command fails on module version or checksum mismatches, replacement
modules, empty notices and missing root licenses. Review such changes before
adjusting the generator.

This inventory does not determine license compatibility or cover source
headers, base image packages, web assets or other non-Go components.
