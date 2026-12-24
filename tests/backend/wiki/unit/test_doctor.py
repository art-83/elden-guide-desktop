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
        for mode in ("dev", "watch"):
            result = self.check_mode(mode)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIn("Wiki unavailable", result.stderr)
            self.assertIn("make rag-install", result.stderr)
            self.assertNotIn("manifest.jsonl", result.stderr)

    def test_full_setup_needs_python_but_no_wiki(self):
        result = self.check_mode("full-setup", PYTHON="missing-python")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Python", result.stderr)
        result = self.check_mode("full-setup")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotIn("manifest.jsonl", result.stderr)
        self.assertEqual(self.check_mode("doctor", PYTHON="missing-python").returncode, 0)

    @unittest.skipUnless(shutil.which("make"), "Make is not installed")
    def test_full_setup_never_creates_a_wiki(self):
        log = self.root / "calls"
        recorder = self.root / "record"
        recorder.write_text(f'#!/bin/sh\necho "$@" >> "{log}"\n')
        recorder.chmod(0o755)
        shutil.copy("Makefile", self.root)
        (self.root / "scripts").mkdir()
        (self.root / "scripts/doctor.sh").write_text("")
        wiki = self.root / "data/sqlite/wiki.sqlite"

        def steps():
            log.unlink(missing_ok=True)
            # Command goals run through the recorder instead of a nested Make.
            subprocess.run(["make", "full-setup", f"MAKE={recorder}"], cwd=self.root, check=True,
                           capture_output=True)
            return log.read_text().split()

        self.assertEqual(steps(), ["install", "rag-install"])
        self.assertFalse(wiki.exists())
        wiki.parent.mkdir(parents=True)
        wiki.write_text("imported")
        self.assertEqual(steps(), ["install", "rag-install", "wiki-embed"])
        self.assertEqual(wiki.read_text(), "imported")

    def test_install_blocks_missing_go_without_requiring_wiki(self):
        result = self.check_mode("install", GO="missing-go")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Install Go", result.stderr)
        self.assertNotIn("Wiki unavailable", result.stderr)
