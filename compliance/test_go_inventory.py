import base64
import csv
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import go_inventory as inventory
from image_review import COMPONENTS, audit
from test_image_review import fixture

MODULE = "github.com/jackc/pgpassfile"
VERSION = "v1.0.0"
CHECKSUM = "ab" * 32
SUM = "h1:" + base64.b64encode(bytes.fromhex(CHECKSUM)).decode()
EXPECTED = {MODULE: (VERSION, CHECKSUM)}


def package(binary="optipod-console"):
    return {
        "name": MODULE, "versionInfo": VERSION,
        "sourceInfo": f"acquired package info from go module information: /{binary}",
        "checksums": [{"algorithm": "SHA256", "checksumValue": CHECKSUM}],
        "externalRefs": [{"referenceType": "purl",
                          "referenceLocator": f"pkg:golang/{MODULE}@{VERSION}"}],
    }


def build(binary, arch):
    return {
        "Path": inventory.TARGETS[binary],
        "Settings": [{"Key": key, "Value": value} for key, value in
                     (("GOOS", "linux"), ("GOARCH", arch), ("CGO_ENABLED", "0"))],
        "Deps": [{"Path": MODULE, "Version": VERSION, "Sum": SUM}],
    }


class GoInventory(unittest.TestCase):
    def test_current_scope(self):
        # Exercise the checked-in CSV without turning lockfile drift into a PR gate.
        path = inventory.HERE / "image-modules.csv"
        with path.open(newline="") as stream:
            sums = {(row["module"], row["version"]): CHECKSUM for row in csv.DictReader(stream)}
        with patch.object(inventory, "sums", return_value=sums):
            targets = inventory.baseline()
        self.assertEqual(set(targets), set(COMPONENTS.values()))
        self.assertEqual([binary for binary in targets if MODULE in targets[binary]],
                         ["optipod-console"])
        self.assertEqual(targets["optipod-console"][MODULE][0], VERSION)

    def test_six_documents_and_legacy_agent(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            targets = {name: {} for name in inventory.TARGETS}
            targets["optipod-console"] = EXPECTED
            for arch in ("amd64", "arm64"):
                for prefix, binary in COMPONENTS.items():
                    doc = fixture(binary, arch)
                    if binary == "optipod-console":
                        doc["packages"].append(package())
                    path = root / f"sbom-{prefix}{arch}.json"
                    path.write_text(json.dumps(doc))
            self.assertEqual(list(audit(root, targets)), [])
            path = root / "sbom-agent-arm64.json"
            doc = json.loads(path.read_text())
            doc["packages"].append(package("optipod-agent"))
            path.write_text(json.dumps(doc))
            self.assertEqual(list(audit(root, targets)),
                             [f"{path.name}: unexpected Go module {MODULE} {VERSION}"])
            self.assertEqual(list(audit(root)), [])  # Original Debian-only mode

    def test_incomplete_or_changed_spdx(self):
        def findings(packages):
            return " ".join(inventory.compare(packages, "optipod-console", EXPECTED))

        self.assertIn("missing Go module", findings([]))
        self.assertIn("duplicate", findings([package(), package()]))
        for key, value in (("versionInfo", "v1.1.0"), ("sourceInfo", "another binary"),
                           ("externalRefs", []), ("checksums", []),
                           ("checksums", package()["checksums"] * 2),
                           ("checksums", [{"algorithm": "SHA256", "checksumValue": "0" * 64}])):
            with self.subTest(key=key, value=value):
                self.assertTrue(findings([{**package(), key: value}]))

    def test_inventory_rejects_bad_data(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            sums = root / "go.sum"
            sums.write_text(f"{MODULE} {VERSION}/go.mod {SUM}\n{MODULE} {VERSION} {SUM}\n")
            baseline = root / "modules.csv"
            header = "module,version,binaries\n"
            row = f"{MODULE},{VERSION},manager optipod-agent optipod-console\n"
            baseline.write_text(header + row)
            self.assertEqual(inventory.baseline(baseline, sums)["manager"], EXPECTED)
            for entry in (row * 2, row.replace(VERSION, "v2"), row.replace("manager", "other"),
                          row.replace("manager", "manager manager"), row.replace("manager", "")):
                with self.subTest(entry=entry), self.assertRaises(ValueError):
                    baseline.write_text(header + entry)
                    inventory.baseline(baseline, sums)

    def test_binary_validation(self):
        sums = {(MODULE, VERSION): CHECKSUM}
        info = build("manager", "amd64")
        info["Deps"].append({"Path": inventory.ROOT, "Version": "(devel)"})
        self.assertEqual(inventory.inspect(info, "manager", "amd64", sums), {MODULE: VERSION})
        for binary, arch in (("optipod-agent", "amd64"), ("manager", "arm64")):
            with self.assertRaises(ValueError):
                inventory.inspect(info, binary, arch, sums)
        for change in ({"Sum": ""}, {"Replace": {"Path": "./local"}}):
            with self.assertRaises(ValueError):
                info = build("manager", "amd64")
                info["Deps"][0].update(change)
                inventory.inspect(info, "manager", "amd64", sums)

    def test_generation_checks_architecture_parity(self):
        sums = {(MODULE, VERSION): CHECKSUM, ("other", VERSION): CHECKSUM}
        with patch.object(inventory, "sums", return_value=sums), \
             patch.object(inventory.subprocess, "check_output") as read:
            def metadata(cmd):
                path = Path(cmd[-1])
                info = build(path.name, path.parent.name)
                if path.parent.name == "arm64":
                    info["Deps"][0]["Path"] = "other"
                return json.dumps(info)

            read.side_effect = metadata
            with self.assertRaisesRegex(ValueError, "architectures differ"):
                inventory.generate(Path("inputs"), io.StringIO())

    def test_generation_and_version_conflicts(self):
        sums = {(MODULE, VERSION): CHECKSUM, (MODULE, "v2.0.0"): CHECKSUM}
        with patch.object(inventory, "sums", return_value=sums), \
             patch.object(inventory.subprocess, "check_output") as read:
            def metadata(cmd):
                path = Path(cmd[-1])
                info = build(path.name, path.parent.name)
                if path.name == "optipod-agent":
                    info["Deps"][0]["Version"] = agent_version
                return json.dumps(info)

            read.side_effect = metadata
            agent_version = VERSION
            output = io.StringIO()
            inventory.generate(Path("inputs"), output)
            self.assertEqual(output.getvalue(), "module,version,binaries\n"
                             f"{MODULE},{VERSION},manager optipod-agent optipod-console\n")
            agent_version = "v2.0.0"
            with self.assertRaisesRegex(ValueError, "versions differ"):
                inventory.generate(Path("inputs"), io.StringIO())
