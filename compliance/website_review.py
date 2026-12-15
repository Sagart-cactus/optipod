"""Verify built Pages output and print a sorted SHA-256 manifest outside the site."""

import argparse
import hashlib
from html.parser import HTMLParser
import json
from pathlib import Path
import re
from urllib.parse import unquote


class Page(HTMLParser):
    def __init__(self):
        super().__init__()
        self.hrefs = set()
        self.ids = set()
        self.has_title = False
        self.redirect = False
        self.in_script = False

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "a":
            self.hrefs.add(attrs.get("href"))
        if tag == "script":
            self.in_script = True
        if tag == "h1":
            self.has_title = True
        if tag in ("h2", "h3", "h4", "h5", "h6") and attrs.get("id"):
            self.ids.add(attrs["id"])
        if tag == "meta" and (attrs.get("http-equiv") or "").lower() == "refresh":
            self.redirect = bool(re.match(r"\s*0\s*;\s*url\s*=\s*\S+", attrs.get("content") or "", re.I))

    def handle_endtag(self, tag):
        if tag == "script":
            self.in_script = False

    def handle_data(self, data):
        if self.in_script and "minicbor" in data.lower():
            raise ValueError("Unexpected minicbor in inline script")


def document_routes(dist):
    pages = {}
    docs = dist / "docs"
    files = list(docs.rglob("index.html"))
    readme = dist / "readme/index.html"
    if readme.exists():
        files.append(readme)
    for path in files:
        page = Page()
        page.feed(path.read_text(encoding="utf-8"))
        page.close()
        if path == docs / "index.html" and page.redirect:
            continue
        if not page.has_title:
            raise ValueError(f"Missing document heading in {path}")
        pages[f"/optipod/{path.parent.relative_to(dist).as_posix()}/"] = page.ids
    if not any(url.startswith("/optipod/docs/") for url in pages):
        raise ValueError("No documentation pages found")
    return pages


def verify_search(records, routes):
    if not isinstance(records, list) or not records:
        raise ValueError("Expected a nonempty search.json array")
    indexed = set()
    for record in records:
        if not isinstance(record, dict) or set(record) != {"url", "title", "sections"}:
            raise ValueError("Malformed search document")
        url, title, sections = record["url"], record["title"], record["sections"]
        if not isinstance(url, str) or url not in routes or url in indexed:
            raise ValueError(f"Unexpected or duplicate search URL: {url!r}")
        indexed.add(url)
        if not isinstance(title, str) or not title.strip() or not isinstance(sections, list) or not sections:
            raise ValueError(f"Missing search title or sections for {url}")
        seen = set()
        for section in sections:
            if (not isinstance(section, dict) or set(section) != {"id", "heading", "text"}
                    or not all(isinstance(value, str) for value in section.values())):
                raise ValueError(f"Malformed search section for {url}")
            anchor = section["id"]
            heading = section["heading"].strip()
            if anchor in seen or (anchor and (anchor not in routes[url] or not heading)):
                raise ValueError(f"Invalid or duplicate section anchor for {url}: {anchor!r}")
            if not anchor and (section["heading"] or not section["text"].strip()):
                raise ValueError(f"Malformed search introduction for {url}")
            seen.add(anchor)
    missing = routes.keys() - indexed
    if missing:
        raise ValueError(f"Missing search URLs: {sorted(missing)}")


def check_assets(dist):
    for path in dist.rglob("*"):
        name = path.name.lower()
        if (name == "pagefind" or ".wasm." in name or name.startswith(("pagefind.", "pagefind-"))
                or name.endswith((".pagefind", ".pf_meta", ".pf_index", ".pf_fragment", ".wasm"))):
            raise ValueError(f"Unexpected Pagefind or WASM asset: {path}")
        if not path.is_file():
            continue
        content = path.read_bytes()
        if b"\x00asm" in content:
            raise ValueError(f"Unexpected WASM bytes in {path}")
        if name.endswith((".js", ".cjs", ".mjs")) and b"minicbor" in content.lower():
            raise ValueError(f"Unexpected minicbor in {path}")
        if name.endswith(".html") and b"minicbor" in content.lower():
            page = Page()
            page.feed(content.decode("utf-8"))
            page.close()


def verify_pagefind_guard(website, packages):
    target = "vendor/disabled-pagefind"
    manifest = json.loads((website / "package.json").read_bytes())
    if manifest.get("overrides", {}).get("pagefind") != "$pagefind":
        raise ValueError("Missing Pagefind override in package.json")
    for root in (manifest, packages.get("", {})):
        if root.get("dependencies", {}).get("pagefind") != f"file:{target}":
            raise ValueError("Expected the local Pagefind dependency in package.json and npm lock")

    link = packages.get("node_modules/pagefind", {})
    if link.get("link") is not True or link.get("resolved") != target:
        raise ValueError("Expected the local Pagefind link in the npm lock")
    guard = json.loads((website / target / "package.json").read_bytes())
    for package in (guard, packages.get(target, {})):
        if package.get("name") != "@optipod/disabled-pagefind" or package.get("version") != "1.0.0":
            raise ValueError("Unexpected local Pagefind guard name or version")

    # Include nested installs and npm aliases. Starlight still pulls in its JS-only UI.
    for path, package in packages.items():
        if path == "node_modules/pagefind":
            continue
        names = [path.rsplit("node_modules/", 1)[-1], package.get("name", "")]
        source = re.search(r"/(pagefind|@pagefind/[^/]+)/-/", unquote(package.get("resolved", "")))
        if source:
            names.append(source[1])
        for name in names:
            if name == "pagefind" or (name.startswith("@pagefind/") and name != "@pagefind/default-ui"):
                raise ValueError(f"Unexpected native Pagefind dependency in the npm lock: {path}")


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
    links = Page()
    links.feed(required("terms/index.html").read_text(encoding="utf-8"))
    for name, source in (("astrowind-license.txt", "LICENSE.md"),
                         ("third-party-notices.txt", "public/third-party-notices.txt")):
        if required(name).read_bytes() != (website / source).read_bytes():
            raise ValueError(f"Published notice differs from {source}")
        if f"/optipod/{name}" not in links.hrefs:
            raise ValueError(f"Terms must link to {name}")

    lock = json.loads((website / "package-lock.json").read_bytes())
    notices = (dist / "third-party-notices.txt").read_text(encoding="utf-8").splitlines()
    for name, version in (("MiniSearch", "7.2.0"), ("stemmer", "2.0.1")):
        key = "node_modules/" + name.lower()
        package = lock.get("packages", {}).get(key)
        if not isinstance(package, dict) or package.get("version") != version:
            raise ValueError(f"Expected {name} {version} in the npm lock")
        if f"{name} {version} (MIT)" not in notices:
            raise ValueError(f"Check third-party notices for {name} {version} (MIT)")

    verify_pagefind_guard(website, lock["packages"])
    check_assets(dist)
    verify_search(json.loads(required("search.json").read_text(encoding="utf-8")), document_routes(dist))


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
