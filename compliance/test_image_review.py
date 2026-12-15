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
        url = f"pkg:deb/debian/{name}@{quote(version)}?arch={platform}"
        packages.append({
            "name": name, "versionInfo": version, "licenseDeclared": declared,
            "licenseConcluded": "NOASSERTION", "SPDXID": "SPDXRef-Package-deb-" + name,
            "externalRefs": [{"referenceType": "purl", "referenceLocator": url}],
        })
    packages.append({"name": "example.org/go-module", "versionInfo": "v1.0.0"})
    return {"SPDXID": "SPDXRef-DOCUMENT", "spdxVersion": "SPDX-2.3",
            "files": [{"fileName": binary}], "packages": packages}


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
