"""Require review evidence for dependency changes without installing PR packages."""
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
import tempfile

# These names are signals only. Usage, provenance and scope still require review.
LISTED = set("""
Apache-2.0 0BSD BSD-2-Clause BSD-2-Clause-FreeBSD BSD-3-Clause
CDLA-Permissive-2.0 MIT MIT-0 ISC OpenSSL OpenSSL-standalone PSF-2.0
Python-2.0 Python-2.0.1 PostgreSQL SSLeay-standalone UPL-1.0 X11 Unicode-3.0 Zlib
""".split())


def fingerprint(data):
    return hashlib.sha256(data).hexdigest()


def inventory(files):
    entries = {}
    for path, data in files.items():
        if Path(path).name == "package.json":
            if not any(str(Path(path).with_name(name)) in files
                       for name in ("package-lock.json", "npm-shrinkwrap.json")):
                raise ValueError(f"Missing npm lock for {path}")
        if path == "go.sum":
            for row in data.decode().splitlines():
                name, version, digest = row.split()
                entries[f"sum {name}@{version} {digest}"] = None
        elif path == "go.mod":
            with tempfile.NamedTemporaryFile(suffix=".mod") as mod:
                mod.write(data)
                mod.flush()
                parsed = json.loads(subprocess.check_output(
                    ["go", "mod", "edit", "-json", mod.name]))
            for req in parsed.get("Require") or []:
                scope = "indirect" if req.get("Indirect") else "direct"
                entries[f"go {req['Path']}@{req['Version']} {scope}"] = None
            for directive in ("Replace", "Tool", "Exclude"):
                for change in parsed.get(directive) or []:
                    entries[directive + " " + json.dumps(change, sort_keys=True)] = None
        elif path.endswith("package-lock.json"):
            lock = json.loads(data)
            if lock.get("lockfileVersion") != 3 or "" not in lock.get("packages", {}):
                raise ValueError(f"Unsupported npm lock format in {path}")
            for location, pkg in lock["packages"].items():
                if not location:
                    continue
                # Ignore hoisting changes but track new versions, origin, integrity,
                # declared license and promotion from a dev-only dependency.
                name = location.split("node_modules/")[-1]
                attrs = {k: pkg.get(k) for k in (
                    "name", "version", "resolved", "integrity", "license", "dev", "link")}
                key = fingerprint(json.dumps(attrs, sort_keys=True).encode())
                entries[f"{path} {name}@{pkg.get('version')} {key}"] = pkg.get("license")
        elif path.endswith("package.json"):
            manifest = json.loads(data)
            for field in ("dependencies", "devDependencies", "optionalDependencies",
                          "peerDependencies", "overrides"):
                for name, value in manifest.get(field, {}).items():
                    spec = json.dumps(value, sort_keys=True)
                    entries[f"{path} {field} {name} {spec}"] = None
        elif path.endswith("Chart.yaml"):
            # Ignore release version bumps and metadata-only chart edits.
            deps = subprocess.check_output(
                ["ruby", "-ryaml", "-rjson", "-e",
                 "puts JSON.generate(YAML.safe_load(STDIN.read).fetch('dependencies', []))"],
                input=data)
            for dep in json.loads(deps):
                entries[f"{path} {json.dumps(dep, sort_keys=True)}"] = None
        else:
            entries[f"{path} {fingerprint(data)}"] = None
    return entries


def issues(before, after, reviews):
    for key in sorted(after.keys() - before.keys()):
        review = reviews.get(key, {})
        signal = after[key]
        if not all(isinstance(review.get(k), str) and review[k].strip()
                   for k in ("license", "scope", "evidence")):
            yield f"Missing review ({signal or 'inspect upstream'}): {key}"
            continue
        # Complex expressions must be explained rather than guessed by substring.
        if review["license"] not in LISTED or (signal and signal != review["license"]):
            if not isinstance(review.get("disposition"), str) or not review["disposition"].strip():
                yield f"Document license choice, exclusion or exception: {key}"


def snapshot(revision):
    paths = subprocess.check_output(["git", "ls-tree", "-r", "-z", "--name-only",
                                     revision]).decode().split("\0")
    files = {}
    for path in paths:
        if (Path(path).name in ("go.mod", "go.sum", "go.work", "go.work.sum",
                                "package.json", "package-lock.json", "npm-shrinkwrap.json",
                                "Chart.lock", "Chart.yaml")
                or (path.startswith("charts/") and path.endswith(".tgz"))):
            files[path] = subprocess.check_output(["git", "show", revision + ":" + path])
    return inventory(files)


if __name__ == "__main__":
    base = sys.argv[1]
    if not re.fullmatch("[0-9a-f]{40}", base):
        sys.exit("Expected the full base commit SHA")
    prior, current = snapshot(base), snapshot("HEAD")
    reviews = json.loads(Path("compliance/reviews.json").read_text())
    problems = list(issues(prior, current, reviews))
    print(f"Compared {len(prior)} to {len(current)} dependency records.")
    for problem in problems:
        print(json.dumps(problem))
    sys.exit(bool(problems))
