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
        for name in ("pagefind/fragment/en_x.pf_fragment",
                     "pagefind/index/en_x.pf_index", "pagefind/pagefind.en_x.pf_meta",
                     "pagefind/wasm.en.pagefind", "pagefind/wasm.unknown.pagefind",
                     "pagefind/pagefind.js", "pagefind/pagefind-worker.js", "index.html"):
            path = self.dist / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(b"fixture")
        (self.site / "public").mkdir()
        (self.dist / "terms").mkdir()
        self.terms = self.dist / "terms/index.html"
        self.terms.write_text('<a href="/optipod/astrowind-license.txt">MIT</a>'
                              '<a href="/optipod/third-party-notices.txt">Notices</a>')
        self.notices = self.dist / "third-party-notices.txt"
        for path in (self.site / "LICENSE.md", self.dist / "astrowind-license.txt"):
            path.write_text("Template license")
        for path in (self.notices, self.site / "public/third-party-notices.txt"):
            path.write_text("Pagefind 1.6.0, @pagefind/default-ui 1.6.0 (MIT)")
        packages = {"node_modules/" + name: {"version": "1.6.0"}
                    for name in ("pagefind", "@pagefind/default-ui")}
        self.lock = self.site / "package-lock.json"
        self.lock.write_text(json.dumps({"packages": packages}))
        self.entry = self.dist / "pagefind/pagefind-entry.json"
        self.entry.write_text(json.dumps({"version": "1.6.0", "languages": {
            "en": {"page_count": 1, "hash": "en_x"}}}))

    def test_valid_site_and_checksum_scope(self):
        verify(self.site)
        (self.dist / ".hidden").write_text("ignored")
        records = list(manifest(self.dist))
        self.assertEqual(len(records), 12)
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

    def test_versions_and_index(self):
        for path, old, new in ((self.lock, "1.6.0", "1.4.0"), (self.entry, "1.6.0", "1.7.0"),
                               (self.entry, '"page_count": 1', '"page_count": 0'),
                               (self.entry, "en_x", "en_wrong")):
            with self.subTest(value=new):
                before = path.read_text()
                path.write_text(before.replace(old, new))
                with self.assertRaises(ValueError):
                    verify(self.site)
                path.write_text(before)

    def test_stale_ui_attribution(self):
        for path in (self.notices, self.site / "public/third-party-notices.txt"):
            path.write_text("Pagefind 1.6.0, @pagefind/default-ui 1.6.01")
        with self.assertRaisesRegex(ValueError, "default-ui"):
            verify(self.site)

    def test_reject_symlinks(self):
        (self.dist / "linked").symlink_to(self.lock)
        with self.assertRaisesRegex(ValueError, "symlink"):
            verify(self.site)
        (self.dist / "linked").unlink()
        self.dist.rename(self.site / "elsewhere")
        self.dist.symlink_to(self.site / "elsewhere", target_is_directory=True)
        with self.assertRaisesRegex(ValueError, "symlink"):
            verify(self.site)

    def test_incomplete_search(self):
        (self.dist / "pagefind/fragment/en_x.pf_fragment").unlink()
        with self.assertRaisesRegex(ValueError, "fragment"):
            verify(self.site)

    def test_stemmer_credit_is_retained(self):
        source = Path(__file__).resolve().parents[1] / "website/public/third-party-notices.txt"
        notices = source.read_text(encoding="utf-8")
        self.assertIn("Copyright (c) 2017 Jakob Demler", notices)
        self.assertIn("Copyright (c) 2013, Yoshiki Shibukawa", notices)
