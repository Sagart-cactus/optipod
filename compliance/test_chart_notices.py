from pathlib import Path
import tarfile
import unittest


class ChartNotices(unittest.TestCase):
    def test_bundled_postgresql(self):
        root = Path(__file__).resolve().parents[1]
        source = root / "charts/optipod-postgresql"
        archive = root / "charts/optipod-console/charts/postgresql-0.1.0.tgz"
        self.assertEqual((source / "LICENSE").read_bytes(), (root / "LICENSE").read_bytes())
        with tarfile.open(archive, "r:gz") as chart:
            # Helm rewrites Chart.yaml during packaging. The other files must match exactly.
            files = ["LICENSE", "values.yaml", "templates/postgres.yaml"]
            self.assertCountEqual(chart.getnames(),
                                  ["postgresql/" + name for name in files + ["Chart.yaml"]])
            for name in files:
                with self.subTest(name=name):
                    member = chart.getmember("postgresql/" + name)
                    self.assertTrue(member.isfile())
                    self.assertEqual(chart.extractfile(member).read(), (source / name).read_bytes())
