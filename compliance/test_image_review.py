import csv
import json
from pathlib import Path
import tempfile
import unittest
from urllib.parse import quote

from image_review import REVIEWED, audit, review


def fixture(binary="manager", arch="amd64"):
    packages = []
    for name, (version, declared) in REVIEWED.items():
        platform = arch if name == "base-files" else "all"
        url = f"pkg:deb/debian/{name}@{quote(version)}?arch={platform}&distro=debian-13.8"
        if name == "tzdata-legacy":
            url += "&upstream=tzdata"
        packages.append({
            "name": name, "versionInfo": version, "licenseDeclared": declared,
            "licenseConcluded": "NOASSERTION", "SPDXID": "SPDXRef-Package-deb-" + name,
            "externalRefs": [{"referenceType": "purl", "referenceLocator": url}],
        })
    packages.append({"name": "example.org/go-module", "versionInfo": "v1.0.0"})
    application = {"fileName": binary, "fileTypes": ["APPLICATION", "BINARY"],
                   "checksums": [{"algorithm": "SHA256", "checksumValue": "a" * 64}]}
    return {"SPDXID": "SPDXRef-DOCUMENT", "spdxVersion": "SPDX-2.3",
            "files": [application], "packages": packages}


class ImageReview(unittest.TestCase):
    def test_reviewed_records_match_inventory(self):
        rows = {}
        with Path(__file__).with_name("v1.6.4-inventory.csv").open(newline="") as stream:
            for row in csv.DictReader(stream):
                name = row["component or lock path"]
                if row["ecosystem"] == "OCI SPDX" and name in REVIEWED:
                    rows.setdefault(row["evidence"], {})[name] = (row["version"], row["license signal"])
        self.assertEqual(len(rows), 6)
        for baseline in rows.values():
            self.assertEqual(baseline, REVIEWED)

    def test_six_documents(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            for arch in ("amd64", "arm64"):
                for role, binary in (("", "manager"), ("agent-", "optipod-agent"),
                                     ("console-", "optipod-console")):
                    file = root / f"sbom-{role}{arch}.json"
                    file.write_text(json.dumps(fixture(binary, arch)))
            self.assertEqual(list(audit(root)), [])
            (root / "sbom-arm64.json").unlink()
            (root / "sbom-agent-amd64.json").write_text("{")
            (root / "sbom-console-arm64.json").write_text("{}")
            issues = list(audit(root))
            self.assertEqual(len(issues), 3)
            self.assertIn("sbom-arm64.json: missing document", issues)

    def test_changed_signals(self):
        for field, value in (("versionInfo", "next"), ("licenseDeclared", "NOASSERTION"),
                             ("licenseConcluded", "MIT")):
            with self.subTest(field=field):
                doc = fixture()
                doc["packages"][0][field] = value
                self.assertIn(field, " ".join(review(doc, "manager", "amd64")))

    def test_package_inventory(self):
        doc = fixture()
        packages = doc["packages"]
        packages[0]["externalRefs"] = []
        packages[1]["name"] = "unexpected"
        packages.append(packages[2])
        findings = " ".join(review(doc, "manager", "amd64"))
        for expected in ("base-files expected one", "new Debian package unexpected",
                         "missing Debian package ca-certificates", "duplicate Debian package media-types"):
            self.assertIn(expected, findings)

    def test_swapped_documents(self):
        self.assertTrue(list(review(fixture(), "optipod-agent", "amd64")))
        self.assertTrue(list(review(fixture(), "manager", "arm64")))

    def test_unidentified_debian_packages(self):
        for evidence in ({"sourceInfo": "acquired from /var/lib/dpkg/status.d/extra"},
                         {"sourceInfo": "dPkG DB"}, {"SPDXID": "SPDXRef-Package-dpkg-extra"},
                         {"externalRefs": [{"referenceType": "purl",
                                            "referenceLocator": "pkg:DEB/debian/extra@1"}]}):
            with self.subTest(evidence=evidence):
                doc = fixture()
                doc["packages"].append({"name": "extra", "licenseDeclared": "GPL-3.0-only", **evidence})
                self.assertIn("new Debian package extra", " ".join(review(doc, "manager", "amd64")))

    def test_debian_qualifiers(self):
        for name, suffix in (("base-files", "arch=amd64&distro=ubuntu-22.04"),
                             ("base-files", "arch=amd64&distro=debian-13.8&arch="),
                             ("base-files", "arch=amd64&distro=debian-13.8&bad"),
                             ("base-files", "arch=amd64"),
                             ("netbase", "arch=all&distro=debian-13.8&upstream=extra"),
                             ("tzdata-legacy", "arch=all&distro=debian-13.8")):
            with self.subTest(name=name, suffix=suffix):
                doc = fixture()
                package = next(p for p in doc["packages"] if p["name"] == name)
                ref = package["externalRefs"][0]
                ref["referenceLocator"] = ref["referenceLocator"].partition("?")[0] + "?" + suffix
                self.assertIn("package URL", " ".join(review(doc, "manager", "amd64")))

    def test_spdx_version_and_application(self):
        doc = fixture()
        doc["spdxVersion"] = "SPDX-2.weird"
        with self.assertRaisesRegex(ValueError, "SPDX 2.3"):
            list(review(doc, "manager", "amd64"))
        for change in ({"fileTypes": ["TEXT"]}, {"checksums": []},
                       {"checksums": [{"algorithm": "SHA256", "checksumValue": "g" * 64}]}):
            with self.subTest(change=change):
                doc = fixture()
                doc["files"][0].update(change)
                self.assertTrue(list(review(doc, "manager", "amd64")))
        doc = fixture()
        doc["files"].extend(fixture("optipod-agent")["files"])
        self.assertTrue(list(review(doc, "manager", "amd64")))
