"""Compare Linux image SPDX files with Debian and optional Go inventories offline.

Run `python3 -B compliance/image_review.py artifacts/sbom` from the repository.
Add --go-modules to include the third-party Go module comparison.
Stage sbom-{amd64,arm64}.json and sbom-{agent,console}-{amd64,arm64}.json
in one directory. Use the extracted SPDX documents, not attestation envelopes.
Exit 0 means matching records, 1 requests manual review, 2 indicates CLI misuse.
This informational comparison does not authenticate images or approve licenses.
Verify image digests, source availability, notices and other content separately.
"""

import argparse
import json
from pathlib import Path
import re
from urllib.parse import parse_qs, unquote

import go_inventory


COMPONENTS = {"": "manager", "agent-": "optipod-agent", "console-": "optipod-console"}


# All six v1.6.4 SPDX documents had these exact declarations. The scanners
# concluded NOASSERTION even for packages with a declared license.
REVIEWED = {
    "base-files": ("13.8+deb13u8", "GPL-2.0-only AND GPL-2.0-or-later AND LicenseRef-verbatim"),
    "ca-certificates": ("20250419+deb13u1", "GPL-2.0-only AND GPL-2.0-or-later AND MPL-2.0"),
    "media-types": ("13.0.0", "LicenseRef-ad-hoc"),
    "netbase": ("6.5", "GPL-2.0-only"),
    "tzdata": ("2026f-0+deb13u1", "LicenseRef-public-domain"),
    "tzdata-legacy": ("2026f-0+deb13u1", "LicenseRef-public-domain"),
}


def review(document, binary, arch):
    if document["SPDXID"] != "SPDXRef-DOCUMENT" or document["spdxVersion"] != "SPDX-2.3":
        raise ValueError("expected the reviewed SPDX 2.3 format")
    applications = [f for f in document["files"] if f["fileName"].lstrip("/") in COMPONENTS.values()]
    if len(applications) != 1 or applications[0]["fileName"].lstrip("/") != binary:
        yield f"expected exactly one OptiPod application file /{binary}"
    else:
        application = applications[0]
        if set(application.get("fileTypes", [])) != {"APPLICATION", "BINARY"}:
            yield f"/{binary} missing or inconsistent binary file types"
        digests = [c.get("checksumValue", "") for c in application.get("checksums", [])
                   if c["algorithm"] == "SHA256"]
        if len(digests) != 1 or not re.fullmatch(r"[0-9A-Fa-f]{64}", digests[0]):
            yield f"/{binary} expected one SHA256 checksum"

    seen = set()
    for package in document["packages"]:
        name = package["name"]
        urls = [ref["referenceLocator"] for ref in package.get("externalRefs", [])
                if ref["referenceType"].lower() == "purl" and ref["referenceLocator"].lower().startswith("pkg:deb/")]
        # Keep reporting Debian packages if a scanner drops their package URLs.
        if not (urls or package.get("SPDXID", "").lower().startswith(("spdxref-package-deb-", "spdxref-package-dpkg-"))
                or re.search(r"\bdpkg\b", package.get("sourceInfo", ""), re.IGNORECASE)):
            continue
        if name in seen:
            yield f"duplicate Debian package {name}"
        seen.add(name)
        if name not in REVIEWED:
            yield f"new Debian package {name} {package.get('versionInfo')} ({package.get('licenseDeclared')})"
            continue
        version, declared = REVIEWED[name]
        for field, expected in (("versionInfo", version), ("licenseDeclared", declared),
                                ("licenseConcluded", "NOASSERTION")):
            if package.get(field) != expected:
                yield f"{name} {field} expected {expected!r}, found {package.get(field)!r}"

        if len(urls) != 1:
            yield f"{name} expected one Debian package URL"
            continue
        identity, _, query = urls[0].partition("?")
        expected_arch = arch if name == "base-files" else "all"
        expected = {"arch": [expected_arch], "distro": ["debian-13.8"]}
        if name == "tzdata-legacy":
            expected["upstream"] = ["tzdata"]
        try:
            qualifiers = parse_qs(query, keep_blank_values=True, strict_parsing=True)
        except ValueError:
            yield f"{name} invalid package URL qualifiers: {urls[0]}"
            continue
        if (unquote(identity) != f"pkg:deb/debian/{name}@{package.get('versionInfo')}"
                or qualifiers != expected):
            yield f"{name} inconsistent package URL for {expected_arch}: {urls[0]}"

    for name in sorted(REVIEWED.keys() - seen):
        yield f"missing Debian package {name}"


def audit(directory, modules=None):
    for arch in ("amd64", "arm64"):
        for prefix, binary in COMPONENTS.items():
            file = directory / f"sbom-{prefix}{arch}.json"
            try:
                document = json.loads(file.read_bytes())
                for problem in review(document, binary, arch):
                    yield f"{file.name}: {problem}"
                if modules is not None:
                    for problem in go_inventory.compare(document["packages"], binary, modules[binary]):
                        yield f"{file.name}: {problem}"
            except FileNotFoundError:
                yield f"{file.name}: missing document"
            except (OSError, ValueError, KeyError, TypeError, AttributeError) as exc:
                yield f"{file.name}: cannot read SPDX evidence ({exc})"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path, help="directory containing the six release SBOMs")
    parser.add_argument("--go-modules", action="store_true",
                        help="also compare linked modules against image-modules.csv and go.sum")
    args = parser.parse_args()
    try:
        modules = go_inventory.baseline() if args.go_modules else None
    except (OSError, ValueError) as exc:
        print(f"Cannot read the Go module inventory ({exc})")
        return 1
    findings = list(audit(args.directory, modules))
    if findings:
        for issue in findings:
            print(issue)
        print(f"{len(findings)} finding(s) require manual review.")
        return 1
    if modules is not None:
        for binary, expected in modules.items():
            print(f"{binary}: {len(expected)} third-party Go modules matched on both architectures")
    print("All six documents match the v1.6.4 Debian records. License review remains open.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
