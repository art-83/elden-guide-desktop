from contextlib import closing
import json
import sys

from . import encoder
import numpy as np


def serve():
    with closing(encoder.connect(encoder.WIKI)) as db:
        corpus, status, count, config = encoder.metadata(db)
        if status != "ready" or config != encoder.settings():
            raise ValueError("Embedding index unavailable or incompatible")
        encoder.validate(db, count)
        serve_queries(db, corpus)


def load_index(records):
    # Stream SQLite blobs into one buffer rather than retaining a second copy.
    data = bytearray()
    ids, paths = [], []
    for chunk, vector, path in records:
        if len(vector) != encoder.DIM * 4:
            raise ValueError("Invalid stored embeddings")
        data.extend(vector)
        ids.append(chunk)
        paths.append(sys.intern(path))
    matrix = np.frombuffer(data, dtype="<f4").reshape(len(ids), encoder.DIM)
    for start in range(0, len(ids), 2048):
        norms = np.linalg.norm(matrix[start : start + 2048], axis=1)
        if not np.isfinite(norms).all() or np.any(abs(norms - 1) > 0.001):
            raise ValueError("Invalid stored embeddings")
    return matrix, ids, paths


def nearest(scores, ids, paths, category, limit=90):
    # Include cutoff ties in source order. Multiple windows may share a chunk.
    size = min(len(scores), limit * 2)
    while size:
        if size == len(scores):
            ranked = np.argsort(-scores, kind="stable")
        else:
            cutoff = np.partition(scores, -size)[-size]
            candidates = np.flatnonzero(scores >= cutoff)
            ranked = candidates[np.argsort(-scores[candidates], kind="stable")]
        hits = []
        seen = set()
        for i in ranked:
            if category and not (
                paths[i] == category or paths[i].startswith(category + "/")
            ):
                continue
            if ids[i] not in seen:
                hits.append({"id": ids[i], "score": float(scores[i])})
                seen.add(ids[i])
                if len(hits) == limit:
                    return hits
        if len(ranked) == len(scores):
            return hits
        size = len(scores) if category else min(len(scores), size * 2)
    return []


def serve_queries(db, corpus):
    model = encoder.Encoder()
    cache = {}
    sys.stdin.reconfigure(encoding="utf-8")
    for line in sys.stdin:
        request = json.loads(line)
        lang = request["language"]
        if request["corpus"] != corpus:
            raise ValueError("Snapshot changed. Restart the application.")
        if request.get("map"):
            lang = "map"
        if lang not in cache:
            if lang == "map":
                if not db.execute(
                    "SELECT 1 FROM sqlite_master WHERE name='map_documents'"
                ).fetchone():
                    print("[]", flush=True)
                    continue
                records = db.execute(
                    "SELECT document_id,vector,'' FROM map_embeddings ORDER BY document_id"
                ).fetchall()
                if (
                    not records
                    or db.execute("SELECT count(*) FROM map_documents").fetchone()
                    != db.execute("SELECT count(*) FROM map_points").fetchone()
                ):
                    print("[]", flush=True)
                    continue
            else:
                records = db.execute(
                    """SELECT v.chunk_id,v.vector,pc.category_path
                    FROM embeddings v JOIN chunks c USING(chunk_id) JOIN page_categories pc USING(page_id)
                    WHERE c.language=? AND pc.category_path NOT LIKE '%wiki-drafts%'""",
                    (lang,),
                )
            cache[lang] = load_index(records)
            del records
        matrix, ids, paths = cache[lang]
        vectors = model.encode(
            [w[2] for w in model.windows(model.tokens(request["query"]), "query")]
        )
        scores = (matrix @ vectors.T).max(axis=1)
        category = request.get("category", "")
        hits = nearest(scores, ids, paths, category)
        print(json.dumps(hits), flush=True)


if __name__ == "__main__":
    serve()
