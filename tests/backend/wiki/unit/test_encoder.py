import os
import shutil
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import Mock, patch

from src.core.ai.embeddings import build, encoder, server, setup
import numpy as np


class EncoderTest(unittest.TestCase):
    def test_encoder_assets_are_separate_from_character_models(self):
        self.assertEqual(encoder.MODELS, encoder.ROOT / "data/models/embeddings")
        with patch.object(encoder, "digest", side_effect=lambda p: encoder.CHECKSUMS[p.name]) as digest:
            encoder.settings()
            self.assertEqual(
                {call.args[0] for call in digest.call_args_list},
                {encoder.MODELS / "model.onnx", encoder.MODELS / "tokenizer.json"},
            )

    def test_runtime_imports_without_maintenance_tools(self):
        with tempfile.TemporaryDirectory() as folder:
            target = Path(folder) / "src/core/ai/embeddings"
            target.mkdir(parents=True)
            for name in ("assets.py", "encoder.py", "server.py"):
                shutil.copyfile(encoder.ROOT / "src/core/ai/embeddings" / name, target / name)
            result = subprocess.run(
                [
                    sys.executable,
                    "-E",
                    "-B",
                    "-c",
                    "from src.core.ai.embeddings import server; print(server.encoder.ROOT)",
                ],
                cwd=folder,
                capture_output=True,
                text=True,
                check=True,
                timeout=30,
            )
            self.assertTrue(os.path.samefile(result.stdout.strip(), folder))

    def test_windows(self):
        model = encoder.Encoder.__new__(encoder.Encoder)
        model.prefix = {"passage": [4, 5]}
        ids = list(range(1300))
        windows = list(model.windows(ids, "passage"))
        self.assertEqual(windows[-1][1], len(ids))
        for i, (start, end, values) in enumerate(windows):
            self.assertLessEqual(len(values), 512)
            self.assertEqual(values[3:-1], ids[start:end])
            if i:
                self.assertEqual(windows[i - 1][1] - start, 64)

    def test_invalid_model(self):
        model = encoder.Encoder.__new__(encoder.Encoder)
        model.inputs = set()
        model.session = Mock()
        for hidden in [
            np.ones((1, 2, 10)),
            np.full((1, 2, 384), np.nan),
            np.zeros((1, 2, 384)),
        ]:
            model.session.run.return_value = [hidden]
            with self.assertRaises(ValueError):
                model.encode([[0, 2]])

    def seed_wiki(self, wiki):
        schema = Path(encoder.ROOT / "src/core/wiki/edition/schema.sql").read_text()
        db = sqlite3.connect(wiki)
        db.executescript(schema)
        db.executescript("""
        INSERT INTO pages VALUES(1,2,'test');
        INSERT INTO page_translations VALUES(1,'pt','Lâmina','items/1.html');
        INSERT INTO sections VALUES(1,'pt','p1-s1',1,1,'Teste');
        INSERT INTO chunks VALUES(1,1,'pt','p1-s1',1,'Texto');
        """)
        db.close()

    def mock_model(self):
        model = Mock()
        model.tokenizer.encode_batch.return_value = [Mock(ids=[1])]
        model.windows.return_value = [(0, 1, [1])]
        model.encode.return_value = np.ones((1, 384), dtype="<f4") / np.sqrt(
            np.float32(384)
        )
        return model

    def test_installation_matches_runtime(self):
        from src.core.ai.embeddings.assets import CHECKSUMS
        self.assertEqual(set(setup.SOURCES), set(CHECKSUMS))
        self.assertTrue(all(url.endswith("/" + key) for key, url in setup.SOURCES.items()))

    def test_verified_model_is_reused_unless_forced(self):
        with tempfile.TemporaryDirectory() as directory:
            model = Path(directory) / "model"
            model.write_bytes(b"original")
            expected = setup.digest(model)
            with patch.object(setup.urllib.request, "urlopen", side_effect=OSError) as request:
                setup.fetch(model, "unused", expected)
                request.assert_not_called()
                with self.assertRaises(OSError):
                    setup.fetch(model, "unused", expected, force=True)
                self.assertEqual(model.read_bytes(), b"original")

    def test_resume_and_stale_index(self):
        with tempfile.TemporaryDirectory() as folder:
            wiki = Path(folder) / "wiki.sqlite"
            self.seed_wiki(wiki)
            model = self.mock_model()
            with (
                patch.object(encoder, "WIKI", wiki),
                patch.object(
                    encoder, "settings", return_value=("v1", "test", "test")
                ) as settings,
                patch.object(encoder, "Encoder", return_value=model),
            ):
                build.build(False)
                self.assertEqual(list(Path(folder).iterdir()), [wiki])
                with sqlite3.connect(wiki) as db:
                    self.assertEqual(encoder.metadata(db)[1:3], ("ready", 1))
                    with self.assertRaises(sqlite3.IntegrityError):
                        db.execute("UPDATE embeddings SET vector=x'00'")
                    db.execute(
                        "UPDATE wiki_metadata SET embedding_status='building',vector_count=0"
                    )
                db.close()
                with self.assertRaises(ValueError):
                    server.serve()
                build.build(False)
                self.assertEqual(model.encode.call_count, 1)
                settings.return_value = ("v2", "test", "test")
                with self.assertRaises(ValueError):
                    server.serve()
                build.build(False)
                self.assertEqual(model.encode.call_count, 2)
                with sqlite3.connect(wiki) as db:
                    db.execute("UPDATE chunks SET content='Changed'")
                db.close()
                with self.assertRaises(ValueError):
                    server.serve()
                build.build(False)
                self.assertEqual(model.encode.call_count, 3)
                with sqlite3.connect(wiki) as db:
                    db.execute("PRAGMA foreign_keys=ON")
                    db.execute("DELETE FROM chunks")
                    self.assertEqual(
                        db.execute("SELECT count(*) FROM embeddings").fetchone()[0], 0
                    )
                db.close()

    def test_staged_index_reuses_matches_and_preserves_active_database_on_error(self):
        with tempfile.TemporaryDirectory() as folder:
            target = Path(folder) / "wiki.sqlite"
            stage = Path(folder) / "candidate.sqlite"
            model = self.mock_model()
            with (
                patch.object(encoder, "WIKI", target),
                patch.object(encoder, "settings", return_value=("v1", "model", "tokenizer")),
                patch.object(encoder, "Encoder", return_value=model),
            ):
                self.seed_wiki(stage)
                build.publish(stage, False)
                self.assertTrue(target.is_file())
                self.assertFalse(stage.exists())
                self.seed_wiki(stage)
                build.publish(stage, False)
                self.assertEqual(model.encode.call_count, 1)
                self.seed_wiki(stage)
                build.publish(stage, False, force=True)
                self.assertEqual(model.encode.call_count, 2)
                original = target.read_bytes()
                self.seed_wiki(stage)
                with sqlite3.connect(stage) as db:
                    db.execute("UPDATE chunks SET content='Changed'")
                db.close()
                model.encode.side_effect = RuntimeError("Interrupted")
                with self.assertRaisesRegex(RuntimeError, "Interrupted"):
                    build.publish(stage, False)
                self.assertEqual(target.read_bytes(), original)
                with self.assertRaises(ValueError):
                    build.publish(target, False)
