"""Regenerate a proposed Linux module baseline from staged binaries, or compare SPDX records."""

import argparse
import base64
import csv
import json
from pathlib import Path
import subprocess
import sys
from urllib.parse import unquote

ROOT = "github.com/optipod/optipod"
TARGETS = {"manager": "command-line-arguments",
           "optipod-agent": ROOT + "/cmd/optipod-agent",
           "optipod-console": ROOT + "/cmd/optipod-console"}
HERE = Path(__file__).resolve().parent


def sums(path):
    result = {}
    for line in path.read_text().splitlines():
        name, version, digest = line.split()
        if version.endswith("/go.mod"):
            continue
        if not digest.startswith("h1:") or (name, version) in result:
            raise ValueError(f"invalid or duplicate module sum for {name} {version}")
        value = base64.b64decode(digest[3:], validate=True)
        if len(value) != 32:
            raise ValueError(f"invalid checksum length for {name}")
        result[name, version] = value.hex()
    return result


def baseline(path=HERE / "image-modules.csv", sum_file=HERE.parent / "go.sum"):
    checksums = sums(sum_file)
    targets = {binary: {} for binary in TARGETS}
    seen = set()
    with path.open(newline="") as stream:
        reader = csv.reader(stream)
        if next(reader, None) != ["module", "version", "binaries"]:
            raise ValueError("unexpected module inventory header")
        for name, version, binaries in reader:
            if name in seen or not binaries.split() or (name, version) not in checksums:
                raise ValueError(f"duplicate, empty or unpinned inventory entry for {name}")
            seen.add(name)
            for binary in binaries.split():
                if binary not in targets or name in targets[binary]:
                    raise ValueError(f"invalid target {binary} for {name}")
                targets[binary][name] = (version, checksums[name, version])
    if not all(targets.values()):
        raise ValueError("empty image module inventory")
    return targets


def compare(packages, binary, expected):
    """Compare Syft and BuildKit's Go module observations with an independent build."""
    seen = set()
    for package in packages:
        name = package["name"]
        source = package.get("sourceInfo", "")
        urls = [unquote(ref["referenceLocator"]) for ref in package.get("externalRefs", [])
                if ref["referenceType"].lower() == "purl"
                and ref["referenceLocator"].lower().startswith("pkg:golang/")]
        if not (urls or name in expected or "go module information" in source.lower()
                or package.get("SPDXID", "").lower().startswith("spdxref-package-go-module-")):
            continue
        if name in (ROOT, "stdlib"):
            continue
        if name in seen:
            yield f"duplicate Go module {name}"
        seen.add(name)
        if name not in expected:
            yield f"unexpected Go module {name} {package.get('versionInfo')}"
            continue
        version, checksum = expected[name]
        if package.get("versionInfo") != version or urls != [f"pkg:golang/{name}@{version}"]:
            yield (f"expected Go module {name} {version} and matching package URL, "
                   f"found {package.get('versionInfo')} and {urls!r}")
        if source != f"acquired package info from go module information: /{binary}":
            yield f"unexpected binary attribution for {name}"
        digests = [c["checksumValue"].lower() for c in package.get("checksums", [])
                   if c["algorithm"] == "SHA256"]
        if digests != [checksum]:
            yield f"Go checksum missing or inconsistent with go.sum for {name}"
    for name in sorted(expected.keys() - seen):
        yield f"missing Go module {name} {expected[name][0]}"


def inspect(info, binary, arch, checksums):
    settings = {item["Key"]: item["Value"] for item in info["Settings"]}
    if (info["Path"] != TARGETS[binary] or settings.get("GOOS") != "linux"
            or settings.get("GOARCH") != arch or settings.get("CGO_ENABLED") != "0"):
        raise ValueError(f"unexpected build for linux/{arch}/{binary}")
    result = {}
    for dep in info["Deps"]:
        name, version = dep["Path"], dep["Version"]
        if dep.get("Replace") or name in result:
            raise ValueError(f"replaced or duplicate dependency {name}")
        # The Dockerfile compiles cmd/main.go as an individual file.
        if name == ROOT and binary == "manager" and version == "(devel)":
            continue
        expected = checksums.get((name, version))
        if not expected or dep.get("Sum") != "h1:" + base64.b64encode(bytes.fromhex(expected)).decode():
            raise ValueError(f"unverified {name} {version} in {binary}")
        result[name] = version
    if not result:
        raise ValueError(f"no Go dependencies found in {binary}")
    return result


def generate(directory, output):
    checksums = sums(HERE.parent / "go.sum")
    modules = {}
    versions = {}
    for binary in TARGETS:
        builds = []
        for arch in ("amd64", "arm64"):
            path = directory.resolve() / arch / binary
            data = subprocess.check_output(["go", "version", "-m", "-json", str(path)])
            builds.append(inspect(json.loads(data), binary, arch, checksums))
        if builds[0] != builds[1]:
            raise ValueError(f"architectures differ for {binary}, review separately")
        for name, version in builds[0].items():
            if versions.setdefault(name, version) != version:
                raise ValueError(f"versions differ across executables for {name}")
            modules.setdefault((name, version), []).append(binary)
    writer = csv.writer(output, lineterminator="\n")
    writer.writerow(["module", "version", "binaries"])
    for (name, version), binaries in sorted(modules.items()):
        writer.writerow([name, version, " ".join(binaries)])


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path, help="directory with amd64 and arm64 binaries")
    generate(parser.parse_args().directory, sys.stdout)
