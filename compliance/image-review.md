# OptiPod v1.6.4 production image licenses

**Reviewed 2026-12-15. Open for distribution review.** Keep the existing
[Distroless static](https://github.com/GoogleContainerTools/distroless/blob/main/base/README.md)
runtime. The release contains Debian files that warrant review independently
of the Apache-2.0 application. No CNCF exception has been requested or
granted by this assessment.

## What shipped

The [release](https://github.com/Sagart-cactus/optipod/releases/tag/v1.6.4)
identifies three image indexes in
[IMAGES.json](https://github.com/Sagart-cactus/optipod/releases/download/v1.6.4/IMAGES.json).
The [controller](https://github.com/Sagart-cactus/optipod/blob/v1.6.4/Dockerfile#L26)
and [agent and console](https://github.com/Sagart-cactus/optipod/blob/v1.6.4/Dockerfile.console#L16)
use `gcr.io/distroless/static:nonroot`. The following immutable release
identifiers avoid relying on the current contents of that moving tag.

| Component | Image index |
| --- | --- |
| Controller | `ghcr.io/sagart-cactus/optipod@sha256:91450f2923ac77fd06b703cef95eaa96621be8338425d59639a10e0da3bce08b` |
| Agent | `ghcr.io/sagart-cactus/optipod@sha256:f74ec4ecaa9799d2041d773942c69da7750c68e2ed21bb7ab1786496782e81c7` |
| Console | `ghcr.io/sagart-cactus/optipod-console@sha256:a8d35d88cf3acecc3d4a4a35185ae7620e030121a29cf3e85569b8555650a676` |

| Linux image | Platform manifest SHA-256 |
| --- | --- |
| Controller amd64 | `dab64aa3fcbb47ba0fb5bb07eae73d2e6702aba9ffe6dfbf3ebb8f19452f0e05` |
| Controller arm64 | `b4f8096a1d33550eba7716d5d5bcac93785e833bd41d9b99a2fd0b99e77ae2ae` |
| Agent amd64 | `a43c493b3c559e462bbe659153e1c8af70ef598b7fa23190a33f5e0ab1ebc792` |
| Agent arm64 | `a25269e0817e43f3fdff9782024109a0bfeee4c0879eaa998ce7ab760c650677` |
| Console amd64 | `bde8b20ea5d8f1d4b6764ce870041c57d0332f873c506b979fa87b7991b67ec3` |
| Console arm64 | `6d08a9cc165aaa501a0580af5865fb71d18379c2ac1870241b2f7201c13ca614` |

Verified the three index and six manifest digests, their image configurations
and the contents of all 14 distinct uncompressed base layers. Each image
has 13 base layers. Twelve have identical uncompressed digests across
all six images. The first layer varies by architecture. The two copies
of the `base-files` copyright notice match.

The [release checksums](https://github.com/Sagart-cactus/optipod/releases/download/v1.6.4/SHA256SUMS)
match the saved index list and both controller SPDX documents. The controller
binary entries match their configuration layer IDs. Agent and console SPDX
entries from the OCI attestations match the corresponding application layer
descriptors. The six documents contain 512 package records, including 36
Debian records. Of the 512, 470 have no declared license and all 512 have
`NOASSERTION` for the concluded license. These counts include repetitions.
This review did not download the large application layers, verify signatures
or establish licenses for linked Go code.

## Files and notices in every base image

The [Distroless repository license](https://github.com/GoogleContainerTools/distroless/blob/main/LICENSE)
is Apache-2.0. Bundled Debian components retain their own terms.
Each package below includes `/usr/share/doc/<package>/copyright` and
`/var/lib/dpkg/status.d/<package>`. The links identify the exact Debian
source descriptors verified during review. A descriptor lists the source
archives and checksums. Keep the actual archives available for recipients.

- [base-files 13.8+deb13u8](https://deb.debian.org/debian/pool/main/b/base-files/base-files_13.8+deb13u8.dsc)
  includes `/etc/update-motd.d/10-uname`, profiles and OS metadata.
  Its general notice credits Software in the Public Interest under
  GPL-2.0-or-later. Preserve the separate verbatim-copy notices for
  Free Software Foundation and Perl Foundation license documents.
- [netbase 6.5](https://deb.debian.org/debian/pool/main/n/netbase/netbase_6.5.dsc)
  includes `/etc/services`, `/etc/protocols`, `/etc/ethertypes` and `/etc/rpc`.
  The package notice credits Peter Tobias, Anthony Towns and Marco d'Itri
  under GPL-2.0-only. Preserve that notice with the data.
- [ca-certificates 20250419+deb13u1](https://deb.debian.org/debian/pool/main/c/ca-certificates/ca-certificates_20250419+deb13u1.dsc)
  contributes `/etc/ssl/certs/ca-certificates.crt`, the copyright file and
  package metadata. The notice separates GPL-2.0-or-later packaging and
  tooling from Mozilla Contributors' MPL-2.0 `certdata.txt` and `nssckbi.h`.
  The CA layer contains no installer or build scripts. Confirm the terms
  applicable to the generated certificate bundle and preserve both notices.
- [media-types 13.0.0](https://deb.debian.org/debian/pool/main/m/media-types/media-types_13.0.0.dsc)
  includes `/etc/mime.types`. Debian records public-domain material under
  an ad hoc notice. Keep the exact notice for review.
- [tzdata and tzdata-legacy 2026f-0+deb13u1](https://deb.debian.org/debian/pool/main/t/tzdata/tzdata_2026f-0+deb13u1.dsc)
  supply time-zone data. Both notices credit IANA and identify the database
  as public domain.

The files `/usr/share/common-licenses/AGPL-3.0` and
`/usr/share/common-licenses/BSL-1.0` are license texts. The latter names
the Boost Software License. Neither filename establishes inclusion of
AGPL software or Business Source License code. The GPL package notices
above cover real files. [GPLv2 sections 1–3](https://spdx.org/licenses/GPL-2.0-only.html)
distinguish aggregation from derivative works and address redistribution
in source and executable form. A package label alone cannot establish
that the OptiPod executable is subject to the GPL.

## Proposed release steps

1. Keep the base layers and entrypoints intact. Recheck each new platform
   digest. Preserve the six Debian notices, common license texts and
   Distroless provenance alongside the application notices. Retain CA
   roots, network databases, time-zone data and non-root identity settings.
2. For each release, verify the Debian source descriptors and source
   checksums. Offer the matching source archives, Debian patches, relevant
   build scripts and a digest-to-source index alongside downloads and
   through the image distribution channel. Explain how recipients can
   obtain the covered source under [MPL 2.0 section 3](https://www.mozilla.org/en-US/MPL/2.0/).
   Confirm sufficiency for each channel before release. Keep the source
   archive outside the runtime filesystem.
3. The [CNCF policy](https://github.com/cncf/foundation/blob/main/policies-guidance/allowed-third-party-license-policy.md)
   does not list GPL or MPL for automatic approval. No matching OptiPod or
   generally applicable image decision was found in the
   [495 recorded decisions](https://github.com/cncf/foundation/blob/main/license-exceptions/exceptions.json)
   dated through 2026-09-07. Confirm with CNCF how OS files shipped
   in the same image, public-domain data and the generated CA bundle are treated.
   If needed, seek a [scoped decision](https://contribute.cncf.io/resources/how-to/submit-license-exception-request/)
   covering the specific files, versions, platforms and distribution method.
   Keep this question separate from obligations owed to upstream authors.
4. Verify the final image contents and notices by digest. If only external
   release materials change, the image digests should stay identical.
   For rebuilt images, compare application hashes, base layer IDs, user
   and entrypoint, then exercise TLS, name resolution and time zones
   on both platforms.
