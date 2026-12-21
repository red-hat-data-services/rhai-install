# /// script
# requires-python = ">=3.11"
# dependencies = ["PyYAML>=6,<7", "jsonschema>=4.23,<5"]
# ///
"""Exercise inventory validation against temporary copies of the real records."""

import runpy
import shutil
import tempfile
import unittest
from pathlib import Path


SCRIPTS = Path(__file__).resolve().parent
validate_inventory = runpy.run_path(str(SCRIPTS / "validate-repo-data.py"))["validate_inventory"]


class InventoryTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = shutil.copytree(SCRIPTS.parents[1] / "docs/inventory", Path(temp.name) / "inventory")
        self.operand = self.root / "operators/llmisvc-controller.yaml"
        self.doc = self.operand.with_suffix(".md")

    def replace(self, path, old, new):
        text = path.read_text(encoding="utf-8")
        self.assertIn(old, text)
        path.write_text(text.replace(old, new, 1), encoding="utf-8")

    def test_wrong_existing_component(self):
        self.replace(self.operand, "component: kserve", "component: local-model-cache")
        with self.assertRaisesRegex(ValueError, "expected frontmatter"):
            validate_inventory(self.root)

    def test_stale_component_link(self):
        self.replace(self.doc, "kserve/kserve.yaml", "kserve/local-model-cache.yaml")
        with self.assertRaisesRegex(ValueError, "expected a link to ../components/kserve/kserve.yaml"):
            validate_inventory(self.root)

    def test_unknown_component(self):
        self.replace(self.operand, "component: kserve", "component: missing")
        with self.assertRaisesRegex(ValueError, "unknown component kserve/missing"):
            validate_inventory(self.root)

    def test_unknown_dependency(self):
        self.replace(self.root / "modules/kueue.yaml", "cert-manager:", "absent-provider:")
        with self.assertRaisesRegex(ValueError, "unknown dependency absent-provider"):
            validate_inventory(self.root)

    def test_duplicate_key(self):
        self.replace(self.operand, "module: kserve", "module: kserve\nmodule: kserve")
        with self.assertRaisesRegex(ValueError, "duplicate YAML key"):
            validate_inventory(self.root)


if __name__ == "__main__":
    unittest.main()
