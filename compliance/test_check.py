import json
import unittest

from check import inventory, issues


class DependencyReview(unittest.TestCase):
    def test_go(self):
        data = b"module example.com/test\nrequire example.com/x v1.2.3 // indirect\n"
        old = inventory({"go.mod": data})
        direct = inventory({"go.mod": data.split(b" //")[0] + b"\n"})
        self.assertEqual(len(list(issues(old, direct, {}))), 1)
        self.assertEqual(len(list(issues({}, inventory({
            "go.sum": b"example.com/y v1.0.1 h1:abcd\n"}), {}))), 1)

    def test_flags_and_origin(self):
        def package(**attrs):
            lock = {"lockfileVersion": 3, "packages": {
                "": {}, "node_modules/foo": dict(version="1", **attrs)}}
            return inventory({"package-lock.json": json.dumps(lock).encode()})
        old = package(dev=True, integrity="a")
        self.assertTrue(list(issues(old, package(integrity="a"), {})))
        self.assertTrue(list(issues(old, package(dev=True, integrity="b"), {})))
        self.assertFalse(list(issues(old, {}, {})))
        self.assertFalse(list(issues(old, old, {})))

    def test_licenses_require_evidence(self):
        for name in ["GPL-2.0-only", "AGPL-3.0-only", "SSPL-1.0", "BUSL-1.1",
                     "LGPL-3.0-only", "MIT OR GPL-3.0-only", "UNKNOWN"]:
            current = {"foo": name}
            evidence = {"license": name, "scope": "tool", "evidence": "upstream"}
            self.assertTrue(list(issues({}, current, {"foo": evidence})))
            evidence["disposition"] = "separate development tool, excluded from image"
            self.assertFalse(list(issues({}, current, {"foo": evidence})))
        self.assertTrue(list(issues({}, {"foo": "MIT"}, {})))

    def test_lock_required_and_nested_manifests(self):
        with self.assertRaisesRegex(ValueError, "Missing npm lock"):
            inventory({"nested/package.json": b"{}"})
        current = inventory({"nested/package.json": b"{}",
                             "nested/npm-shrinkwrap.json": b"{}",
                             "nested/go.mod": b"module example.com/x",
                             "go.work": b"go 1.26.0"})
        self.assertEqual(len(list(issues({}, current, {}))), 3)

    def test_chart_metadata_and_sources(self):
        def chart(version, repo):
            return inventory({"Chart.yaml": (
                f"version: {version}\ndependencies:\n- name: example\n  repository: {repo}\n"
            ).encode()})
        self.assertEqual(chart(1, "a"), chart(2, "a"))
        self.assertNotEqual(chart(1, "a"), chart(1, "b"))
        self.assertNotEqual(inventory({"a.tgz": b"A"}), inventory({"a.tgz": b"B"}))
