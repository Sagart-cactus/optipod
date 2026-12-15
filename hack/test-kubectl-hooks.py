"""Run with python3 hack/test-kubectl-hooks.py. Requires Helm and sha256sum."""

import hashlib
from pathlib import Path
import re
import subprocess
import tempfile
import textwrap
import unittest


CHART = Path(__file__).resolve().parents[1] / "charts/optipod"


class KubectlHooks(unittest.TestCase):
    def test_downloads(self):
        for hook, version in (("bootstrap", "v1.31.0"), ("cleanup", "v1.34.1")):
            manifest = subprocess.check_output([
                "helm", "template", "test", CHART,
                "--show-only", f"templates/cert-manager-{hook}.yaml",
            ], text=True)
            self.assertRegex(manifest, r"image: curlimages/curl:8\.10\.1@sha256:[a-f0-9]{64}\n")
            # Extract only the download step. Never execute kubectl or contact a cluster.
            start = manifest.index("          set -e\n")
            stop = manifest.index("\n", manifest.index("chmod +x /tmp/kubectl", start))
            script = textwrap.dedent(manifest[start:stop]).replace("/tmp/kubectl", "./kubectl")
            for machine, arch in (("x86_64", "amd64"), ("amd64", "amd64"),
                                  ("aarch64", "arm64"), ("arm64", "arm64"), ("unknown", None)):
                for outcome in ("valid", "tampered", "offline") if arch else ("unsupported",):
                    with self.subTest(hook=hook, machine=machine, outcome=outcome):
                        self.check_download(script, version, machine, arch, outcome)

    def check_download(self, script, version, machine, arch, outcome):
        # Substitute only the expected architecture's pin. Use real sha256sum
        # and chmod, with a local curl stub writing a harmless test payload.
        fixture = f"{version}-{arch}"
        digest = hashlib.sha256(fixture.encode()).hexdigest()
        script = re.sub(f"sha_{arch}=[a-f0-9]{{64}}", f"sha_{arch}={digest}", script)
        payload = fixture if outcome != "tampered" else "corrupted"
        stub = f"""
uname() {{ echo {machine}; }}
curl() {{
  for arg in "$@"; do echo "$arg" >> args; done
  printf '%s' '{payload}' > kubectl
  return {1 if outcome == "offline" else 0}
}}
"""
        with tempfile.TemporaryDirectory() as directory:
            result = subprocess.run(["/bin/sh", "-c", stub + script], cwd=directory,
                                    capture_output=True, text=True, check=False)
            args = Path(directory, "args")
            target = Path(directory, "kubectl")
            if arch:
                expected = f"https://dl.k8s.io/release/{version}/bin/linux/{arch}/kubectl"
                self.assertIn(expected, args.read_text().splitlines())
            else:
                self.assertFalse(args.exists())
            self.assertEqual(result.returncode == 0, outcome == "valid", result.stderr)
            self.assertEqual(target.exists() and bool(target.stat().st_mode & 0o111), outcome == "valid")


if __name__ == "__main__":
    unittest.main()
