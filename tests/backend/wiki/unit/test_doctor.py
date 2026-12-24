import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


@unittest.skipUnless(shutil.which("sh"), "The Makefile requires a POSIX shell")
class DoctorTest(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name)
        for name in ("go.mod", "src/views/package.json"):
            path = self.root / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text("fixture")

    def check_mode(self, mode, **options):
        env = dict(os.environ, OS="Windows_NT", RAG_PYTHON="missing/python",
                   PYTHON=sys.executable, GO=sys.executable, ELDEN_GUIDE_ROOT=".")
        env.update(options)
        return subprocess.run([shutil.which("sh"), str(Path("scripts/doctor.sh").resolve()), mode],
                              cwd=self.root, env=env, capture_output=True, text=True)

    def test_optional_features_do_not_block_desktop(self):
        result = self.check_mode("dev")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Wiki unavailable", result.stderr)
        self.assertIn("make rag-install", result.stderr)
        self.assertNotIn("manifest.jsonl", result.stderr)

    def test_full_setup_reports_all_missing_inputs(self):
        result = self.check_mode("full-setup", PYTHON="missing-python")
        self.assertNotEqual(result.returncode, 0)
        for item in ("Python", "scripts/wiki/", "static/wiki/en/", "static/wiki/pt/"):
            self.assertIn(item, result.stderr)
        result = self.check_mode("doctor")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotIn("scripts/wiki/", result.stderr)
        (self.root / "scripts/wiki").mkdir(parents=True)
        result = self.check_mode("doctor")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("full_setup.py", result.stderr)

    def test_install_blocks_missing_go_without_requiring_wiki(self):
        result = self.check_mode("install", GO="missing-go")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Install Go", result.stderr)
        self.assertNotIn("Wiki unavailable", result.stderr)
