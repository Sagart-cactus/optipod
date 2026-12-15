import hashlib
import json
from pathlib import Path
import tempfile
import unittest

from website_review import manifest, verify


class WebsiteReview(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.site = Path(temp.name)
        self.dist = self.site / "dist"
        self.dist.mkdir()
        (self.dist / "index.html").write_bytes(b"fixture")
        self.records = []
        for route in ("docs", "docs/guides/install", "readme"):
            page = self.dist / route / "index.html"
            page.parent.mkdir(parents=True, exist_ok=True)
            page.write_text('<h1>Guide</h1><p>Introduction</p><h2 id="setup">Setup</h2>')
            self.records.append({
                "url": f"/optipod/{route}/",
                "title": "Guide",
                "sections": [
                    {"id": "", "heading": "", "text": "Introduction"},
                    {"id": "setup", "heading": "Setup", "text": ""},
                ],
            })
        self.entry = self.dist / "search.json"
        self.entry.write_text(json.dumps(self.records))
        (self.site / "public").mkdir()
        (self.dist / "terms").mkdir()
        self.terms = self.dist / "terms/index.html"
        self.terms.write_text('<a href="/optipod/astrowind-license.txt">MIT</a>'
                              '<a href="/optipod/third-party-notices.txt">Notices</a>')
        self.notices = self.dist / "third-party-notices.txt"
        for path in (self.site / "LICENSE.md", self.dist / "astrowind-license.txt"):
            path.write_text("Template license")
        self.notice_source = self.site / "public/third-party-notices.txt"
        for path in (self.notices, self.notice_source):
            path.write_text("MiniSearch 7.2.0 (MIT)\nstemmer 2.0.1 (MIT)\nLegacy Pagefind and minicbor")
        target = "vendor/disabled-pagefind"
        dependencies = {"pagefind": f"file:{target}"}
        self.package = self.site / "package.json"
        self.package.write_text(json.dumps({"dependencies": dependencies, "overrides": {"pagefind": "$pagefind"}}))
        self.guard = self.site / target / "package.json"
        self.guard.parent.mkdir(parents=True)
        guard = {"name": "@optipod/disabled-pagefind", "version": "1.0.0"}
        self.guard.write_text(json.dumps(guard))
        packages = {
            "": {"dependencies": dependencies},
            "node_modules/minisearch": {"version": "7.2.0"},
            "node_modules/stemmer": {"version": "2.0.1"},
            "node_modules/@pagefind/default-ui": {"version": "1.6.0"},
            "node_modules/pagefind": {"resolved": target, "link": True},
            target: guard,
        }
        self.lock = self.site / "package-lock.json"
        self.lock.write_text(json.dumps({"packages": packages}))

    def test_valid_site_and_checksum_scope(self):
        verify(self.site)
        (self.dist / ".hidden").write_text("ignored")
        records = list(manifest(self.dist))
        self.assertEqual(len(records), 8)
        self.assertIn(hashlib.sha256(b"fixture").hexdigest() + "  index.html", records)
        self.assertEqual(records, list(manifest(self.dist)))
        self.assertFalse(any(".hidden" in line for line in records))

    def test_missing_or_empty_files(self):
        for path in self.dist.rglob("*"):
            if path.is_file():
                with self.subTest(path=path):
                    content = path.read_bytes()
                    path.write_bytes(b"")
                    with self.assertRaises(ValueError):
                        verify(self.site)
                    path.write_bytes(content)

    def test_stale_notice_or_broken_link(self):
        self.notices.write_text("different")
        with self.assertRaisesRegex(ValueError, "differs"):
            verify(self.site)
        self.notices.write_bytes((self.site / "public/third-party-notices.txt").read_bytes())
        self.terms.write_text(self.terms.read_text().replace("href", "data-href"))
        with self.assertRaisesRegex(ValueError, "Terms"):
            verify(self.site)

    def test_locked_search_versions_and_notices(self):
        for version in ("7.2.0", "2.0.1"):
            with self.subTest(version=version):
                before = self.lock.read_text()
                self.lock.write_text(before.replace(version, "0.0.1"))
                with self.assertRaisesRegex(ValueError, "npm lock"):
                    verify(self.site)
                self.lock.write_text(before)
                original = self.notice_source.read_text()
                for path in (self.notices, self.notice_source):
                    path.write_text(original.replace(version, version + "1"))
                with self.assertRaisesRegex(ValueError, "third-party notices"):
                    verify(self.site)
                for path in (self.notices, self.notice_source):
                    path.write_text(original)

    def test_missing_search_dependency_or_wrong_license(self):
        original = self.lock.read_bytes()
        self.lock.write_text('{"packages": {}}')
        with self.assertRaisesRegex(ValueError, "npm lock"):
            verify(self.site)
        self.lock.write_bytes(original)
        for path in (self.notices, self.notice_source):
            path.write_text(path.read_text().replace("stemmer 2.0.1 (MIT)", "stemmer 2.0.1 (ISC)"))
        with self.assertRaisesRegex(ValueError, "stemmer"):
            verify(self.site)

    def test_require_local_pagefind_override_and_guard(self):
        for path, old, new in (
            (self.package, "$pagefind", "1.6.0"),
            (self.package, "file:vendor/disabled-pagefind", "^1.6.0"),
            (self.lock, "file:vendor/disabled-pagefind", "1.6.0"),
            (self.lock, '"link": true', '"link": false'),
            (self.lock, '"resolved": "vendor/disabled-pagefind"', '"resolved": "vendor/other"'),
            (self.lock, "@optipod/disabled-pagefind", "pagefind"),
            (self.lock, "1.0.0", "1.0.1"),
            (self.guard, "1.0.0", "1.0.1"),
        ):
            with self.subTest(path=path, old=old):
                before = path.read_text()
                path.write_text(before.replace(old, new))
                with self.assertRaisesRegex(ValueError, "Pagefind"):
                    verify(self.site)
                path.write_text(before)

    def test_reject_nested_and_aliased_pagefind_packages(self):
        before = self.lock.read_text()
        for key, package in (
            ("node_modules/@pagefind/linux-x64", {"version": "1.6.0"}),
            ("node_modules/astro/node_modules/pagefind", {"version": "1.6.0"}),
            ("node_modules/astro/node_modules/@pagefind/darwin-arm64", {"optional": True}),
            ("node_modules/alias", {"name": "pagefind"}),
            ("node_modules/alias", {"resolved": "https://registry.npmjs.org/@pagefind/linux-x64/-/x.tgz"}),
        ):
            with self.subTest(key=key, package=package):
                lock = json.loads(before)
                lock["packages"][key] = package
                self.lock.write_text(json.dumps(lock))
                with self.assertRaisesRegex(ValueError, "native Pagefind"):
                    verify(self.site)

    def test_missing_or_malformed_search(self):
        self.entry.unlink()
        with self.assertRaisesRegex(ValueError, "search.json"):
            verify(self.site)
        for raw in ("", "{", "null", "{}", "[]", "[false]"):
            with self.subTest(raw=raw):
                self.entry.write_text(raw)
                with self.assertRaises(ValueError):
                    verify(self.site)

    def test_routes_must_match_all_built_documents(self):
        for missing in self.records:
            with self.subTest(missing=missing["url"]):
                self.entry.write_text(json.dumps([r for r in self.records if r != missing]))
                with self.assertRaisesRegex(ValueError, "Missing search URLs"):
                    verify(self.site)
        for url in (None, "/optipod/docs/", "/optipod/docs", "/optipod/docs/extra/",
                    "/docs/", "/optipod/docs/#setup", "https://example.org/"):
            with self.subTest(url=url):
                self.entry.write_text(json.dumps(self.records + [dict(self.records[0], url=url)]))
                with self.assertRaisesRegex(ValueError, "search URL"):
                    verify(self.site)

    def test_redirect_and_optional_readme(self):
        (self.dist / "docs/index.html").write_text(
            '<meta content="0;url=/optipod/docs/guides/install/" http-equiv="Refresh">')
        (self.dist / "readme/index.html").unlink()
        self.entry.write_text(json.dumps([self.records[1]]))
        verify(self.site)
        (self.dist / "docs/guides/install/index.html").unlink()
        with self.assertRaisesRegex(ValueError, "No documentation"):
            verify(self.site)

    def test_malformed_document(self):
        record = self.records[0]
        for changes in ({"title": None}, {"title": " "}, {"sections": []},
                        {"sections": {}}, {"sections": [None]}, {"sections": [{}]}):
            with self.subTest(changes=changes):
                self.entry.write_text(json.dumps([dict(record, **changes)] + self.records[1:]))
                with self.assertRaises(ValueError):
                    verify(self.site)

    def test_nested_document_headings(self):
        page = self.dist / "docs/guides/install/index.html"
        for level in range(3, 7):
            with self.subTest(level=level):
                page.write_text(f'<h1>Guide</h1><h{level} id="setup">Setup</h{level}>')
                verify(self.site)

    def test_sections_match_raw_anchors_and_intro(self):
        record = self.records[0]
        intro, heading = record["sections"]
        for sections in ([intro, intro], [heading, heading], [dict(heading, id="#setup")],
                         [dict(heading, id="missing")], [dict(heading, id=7)],
                         [dict(heading, heading="")], [dict(heading, text=False)],
                         [dict(intro, heading="Intro")], [dict(intro, text=" ")]):
            with self.subTest(sections=sections):
                self.entry.write_text(json.dumps([dict(record, sections=sections)] + self.records[1:]))
                with self.assertRaises(ValueError):
                    verify(self.site)

    def test_reject_stale_assets_and_binary_markers(self):
        for filename, data in (("pagefind", None), ("old.pf_index", b"x"), ("old.wasm.gz", b"x"),
                               ("old.pagefind", b"x"), ("old.wasm", b"x"),
                               ("old.bin", b"\0asm"), ("old.mjs", b"minicbor-2.3.1"),
                               ("old.js", b"MiniCBOR"), ("old.html", b"<script>minicbor</script>")):
            with self.subTest(filename=filename):
                path = self.dist / filename
                if data is None:
                    path.mkdir()
                else:
                    path.write_bytes(data)
                with self.assertRaisesRegex(ValueError, "Pagefind|WASM|minicbor"):
                    verify(self.site)
                if data is None:
                    path.rmdir()
                else:
                    path.unlink()

    def test_reject_symlinks(self):
        (self.dist / "linked").symlink_to(self.lock)
        with self.assertRaisesRegex(ValueError, "symlink"):
            verify(self.site)
        (self.dist / "linked").unlink()
        self.dist.rename(self.site / "elsewhere")
        self.dist.symlink_to(self.site / "elsewhere", target_is_directory=True)
        with self.assertRaisesRegex(ValueError, "symlink"):
            verify(self.site)

    def test_legacy_search_credits_are_retained(self):
        source = Path(__file__).resolve().parents[1] / "website/public/third-party-notices.txt"
        notices = source.read_text(encoding="utf-8")
        self.assertIn("Pagefind 1.6.0, @pagefind/default-ui 1.6.0", notices)
        self.assertIn("minicbor 2.3.1 (BlueOak-1.0.0)", notices)
        self.assertIn("Copyright (c) 2017 Jakob Demler", notices)
        self.assertIn("Copyright (c) 2013, Yoshiki Shibukawa", notices)
