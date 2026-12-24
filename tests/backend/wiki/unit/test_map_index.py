from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest.mock import patch

import numpy as np
from src.core.ai.embeddings import encoder, map_index


class MapIndexTest(unittest.TestCase):
    def test_deduplicates_reuses_and_rolls_back(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "wiki.sqlite"
            db = sqlite3.connect(path)
            db.executescript("""
                CREATE TABLE map_points(point_id TEXT PRIMARY KEY);
                INSERT INTO map_points VALUES('a'),('b');
            """)
            settings = ("v", "m", "t")
            with (
                patch.object(
                    encoder, "metadata", return_value=("build", "ready", 1, settings)
                ),
                patch.object(encoder, "settings", return_value=settings),
                patch.object(map_index, "Tokenizer") as tokenizer,
                patch.object(
                    map_index,
                    "documents",
                    return_value=[("a", "stone"), ("b", "stone")],
                ) as docs,
                patch.object(encoder, "Encoder") as model,
            ):
                tokenizer.from_file.return_value.encode.return_value.ids = [1]
                model.return_value.tokenizer.encode_batch.return_value = [
                    unittest.mock.Mock(ids=[1])
                ]
                model.return_value.windows.return_value = [(0, 1, [1]), (1, 2, [2])]
                model.return_value.encode.return_value = np.eye(
                    2, 384, dtype=np.float32
                )
                map_index.build_map(path)
                map_index.build_map(path)
                self.assertEqual(model.call_count, 1)
                self.assertEqual(
                    db.execute("SELECT count(*) FROM map_documents").fetchone()[0], 2
                )
                (vector,) = db.execute("SELECT vector FROM map_embeddings").fetchone()
                np.testing.assert_allclose(
                    np.frombuffer(vector, dtype="<f4")[:2], [2**-0.5] * 2
                )
                docs.return_value = [("a", "stone"), ("b", "different")]
                model.return_value.encode.side_effect = ValueError("Interrupted")
                with self.assertRaises(ValueError):
                    map_index.build_map(path)
                self.assertEqual(
                    db.execute("SELECT count(*) FROM map_embeddings").fetchone()[0], 1
                )
            db.close()
