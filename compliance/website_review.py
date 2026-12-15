"""Verify built Pages output and print a sorted SHA-256 manifest outside the site."""

import argparse
import hashlib
from html.parser import HTMLParser
import json
from pathlib import Path
import re


class Links(HTMLParser):
    def __init__(self):
        super().__init__()
        self.hrefs = set()

    def handle_starttag(self, tag, attrs):
        if tag == "a":
            self.hrefs.add(dict(attrs).get("href"))


def verify(website):
    dist = website / "dist"
    if website.is_symlink() or dist.is_symlink() or any(p.is_symlink() for p in dist.rglob("*")):
        raise ValueError("Unexpected symlink in site")

    def required(name):
        path = dist / name
        if not path.is_file() or not path.stat().st_size:
            raise ValueError(f"Missing or empty website asset: {name}")
        return path

    required("index.html")
    links = Links()
    links.feed(required("terms/index.html").read_text(encoding="utf-8"))
    for name, source in (("astrowind-license.txt", "LICENSE.md"),
                         ("third-party-notices.txt", "public/third-party-notices.txt")):
        if required(name).read_bytes() != (website / source).read_bytes():
            raise ValueError(f"Published notice differs from {source}")
        if f"/optipod/{name}" not in links.hrefs:
            raise ValueError(f"Terms must link to {name}")

    packages = json.loads((website / "package-lock.json").read_bytes())["packages"]
    version = packages["node_modules/pagefind"]["version"]
    if not re.fullmatch(r"\d+\.\d+\.\d+", version) or tuple(map(int, version.split("."))) < (1, 6, 0):
        raise ValueError("Review the browser dependency graph before changing the Pagefind version floor")
    entry = json.loads(required("pagefind/pagefind-entry.json").read_bytes())
    if entry["version"] != version:
        raise ValueError("Generated Pagefind version differs from the npm lock")
    notices = (dist / "third-party-notices.txt").read_text(encoding="utf-8")
    for label, package in (("Pagefind", "pagefind"), ("@pagefind/default-ui", "@pagefind/default-ui")):
        expected = f"{label} {packages['node_modules/' + package]['version']}"
        if not re.search(r"(?<![\w@/-])" + re.escape(expected) + r"(?![\w.+-])", notices):
            raise ValueError(f"Check third-party notices for {expected}")

    english = entry["languages"]["en"]
    if type(english["page_count"]) is not int or english["page_count"] <= 0:
        raise ValueError("Expected a non-empty English search index")
    if not re.fullmatch(r"en_[a-zA-Z0-9_-]+", english["hash"]):
        raise ValueError("Invalid English search metadata identifier")
    required(f"pagefind/pagefind.{english['hash']}.pf_meta")
    for asset in ("pagefind.js", "pagefind-worker.js", "wasm.en.pagefind", "wasm.unknown.pagefind"):
        required("pagefind/" + asset)
    indexes = list((dist / "pagefind/index").glob("en_*.pf_index"))
    fragments = list((dist / "pagefind/fragment").glob("en_*.pf_fragment"))
    if not indexes or len(fragments) != english["page_count"]:
        raise ValueError("Expected English indexes and one fragment per indexed page")
    for path in indexes + fragments:
        required(path.relative_to(dist))


def manifest(dist):
    for path in sorted(dist.rglob("*")):
        name = path.relative_to(dist)
        # upload-pages-artifact excludes hidden files by default.
        if not path.is_file() or any(part.startswith(".") for part in name.parts):
            continue
        if any(ch in name.as_posix() for ch in "\\\r\n"):
            raise ValueError("Unsupported checksum filename")
        yield f"{hashlib.sha256(path.read_bytes()).hexdigest()}  {name.as_posix()}"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("website", type=Path)
    site = parser.parse_args().website
    verify(site)
    for record in manifest(site / "dist"):
        print(record)
