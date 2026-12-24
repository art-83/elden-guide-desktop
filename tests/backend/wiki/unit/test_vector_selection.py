import unittest

from src.core.ai.embeddings import encoder, server
import numpy as np


class VectorSelectionTest(unittest.TestCase):
    def test_streamed_index_validates_every_block(self):
        vector = np.eye(1, encoder.DIM, dtype="<f4").tobytes()
        matrix, ids, paths = server.load_index(iter([(2, vector, "a")]))
        self.assertEqual(matrix.shape, (1, encoder.DIM))
        self.assertEqual((ids, paths), ([2], ["a"]))
        for invalid in (b"", bytes(len(vector)), np.full(encoder.DIM, np.nan, "<f4").tobytes()):
            with self.assertRaises(ValueError):
                server.load_index(iter([(2, vector, "a")] * 2048 + [(3, invalid, "b")]))

    def test_partial_selection_matches_full_stable_sort(self):
        random = np.random.default_rng(42)
        for size in (0, 1, 90, 181, 5000):
            scores = random.integers(0, 50, size).astype(np.float32)
            ids = [i // 4 for i in range(size)]
            paths = ["weapons/bow" if i % 13 == 0 else "weaponsmith" for i in range(size)]
            for category in ("", "weapons", "weapons/bow", "unknown"):
                expected = {}
                for i in np.argsort(-scores, kind="stable"):
                    if not category or paths[i] == category or paths[i].startswith(category + "/"):
                        expected.setdefault(ids[i], float(scores[i]))
                actual = server.nearest(scores, ids, paths, category)
                self.assertEqual(
                    [(h["id"], h["score"]) for h in actual], list(expected.items())[:90]
                )

    def test_ties_and_repeated_windows_at_cutoff(self):
        scores = np.repeat([1.0, 0.5], [200, 300])
        ids = [0] * 200 + list(range(1, 301))
        hits = server.nearest(scores, ids, [""] * len(ids), "")
        self.assertEqual([hit["id"] for hit in hits], list(range(90)))
