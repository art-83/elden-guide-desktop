from contextlib import closing
import hashlib
import numpy as np
from tokenizers import Tokenizer

from . import encoder


def documents(db):
    rows = db.execute("""SELECT p.point_id,p.title,p.source,p.item_type,p.event_kind,
        m.category,m.title,t.title,m.description,t.description,a.title
        FROM map_points p LEFT JOIN map_points w ON w.linked_id=p.point_id
        LEFT JOIN map_markers m ON m.layer=p.layer AND m.marker_id=coalesce(p.marker_id,w.marker_id)
        LEFT JOIN map_pt t ON t.layer=m.layer AND t.marker_id=m.marker_id
        LEFT JOIN page_translations a ON a.page_id=m.page_id AND a.language='en'
        ORDER BY p.point_id""")
    for (
        point,
        title,
        source,
        item,
        event,
        category,
        name,
        pt,
        description,
        translation,
        article,
    ) in rows:
        parts = [
            title,
            name,
            pt,
            category,
            item,
            article,
            source,
            event,
            description,
            translation,
        ]
        yield point, "\n".join(dict.fromkeys(" ".join(v.split()) for v in parts if v))


def build_map(path=None, gpu=False, force=False):
    with closing(encoder.connect(path or encoder.WIKI, write=True)) as db:
        if not db.execute(
            "SELECT 1 FROM sqlite_master WHERE name='map_points'"
        ).fetchone():
            return
        config = encoder.settings()
        _, status, _, current = encoder.metadata(db)
        if status != "ready" or current != config:
            raise ValueError("Build the wiki index with the current encoder first")
        tokenizer = Tokenizer.from_file(str(encoder.MODELS / "tokenizer.json"))
        tokenizer.no_truncation()
        tokenizer.no_padding()
        capacity = 510 - len(tokenizer.encode("passage:", add_special_tokens=False).ids)
        texts = {}
        keys = {}
        links = []
        for point, text in documents(db):
            if text not in keys:
                chunks = (
                    len(tokenizer.encode(text, add_special_tokens=False).ids) > capacity
                )
                version = "mean-windows-v1:" if chunks else ""
                keys[text] = hashlib.sha256(
                    (version + "\n".join(config) + "\n" + text).encode()
                ).digest()
            digest = keys[text]
            index = texts.setdefault(digest, (len(texts) + 1, text))[0]
            links.append((point, index))
        if not texts:
            raise ValueError("Empty map index")
        cache = {}
        if (
            not force
            and db.execute(
                "SELECT 1 FROM sqlite_master WHERE name='map_embeddings'"
            ).fetchone()
        ):
            cache = dict(
                db.execute(
                    "SELECT digest,vector FROM map_embeddings WHERE length(vector)=1536"
                )
            )
            if (
                cache.keys() == texts.keys()
                and db.execute(
                    "SELECT point_id,document_id FROM map_documents ORDER BY point_id"
                ).fetchall()
                == links
            ):
                print("Map embeddings up to date")
                return
        jobs = [
            (digest, text) for digest, (_, text) in texts.items() if digest not in cache
        ]
        print(
            f"Map: {len(links)} points, {len(texts)} documents, {len(jobs)} to encode",
            flush=True,
        )
        if jobs:
            model = encoder.Encoder(gpu)
            tokens = model.tokenizer.encode_batch(
                [text for _, text in jobs], add_special_tokens=False
            )
            batches = [
                (ids, key)
                for (key, _), row in zip(jobs, tokens, strict=True)
                for _, _, ids in model.windows(row.ids, "passage")
            ]
            batches.sort(key=lambda pair: len(pair[0]))
            sums = {}
            for i in range(0, len(batches), 32):
                batch = batches[i : i + 32]
                vectors = model.encode([tokens for tokens, _ in batch])
                for (_, key), vector in zip(batch, vectors, strict=True):
                    sums[key] = sums.get(key, 0) + vector
                if i % 512 == 0:
                    print(i + len(batch), "/", len(batches), flush=True)
            for key, total in sums.items():
                norm = np.linalg.norm(total)
                if not np.isfinite(norm) or norm <= 0:
                    raise ValueError("Invalid map embedding")
                cache[key] = (total / norm).astype("<f4").tobytes()
        db.execute("PRAGMA foreign_keys=ON")
        with db:
            db.execute("BEGIN IMMEDIATE")
            db.execute("""CREATE TABLE IF NOT EXISTS map_embeddings(
                document_id INTEGER PRIMARY KEY,digest BLOB NOT NULL UNIQUE,content TEXT NOT NULL,
                vector BLOB NOT NULL CHECK(length(vector)=1536))""")
            db.execute("""CREATE TABLE IF NOT EXISTS map_documents(
                point_id TEXT PRIMARY KEY REFERENCES map_points(point_id) ON DELETE CASCADE,
                document_id INTEGER NOT NULL REFERENCES map_embeddings(document_id))""")
            db.execute(
                "CREATE INDEX IF NOT EXISTS map_document_id ON map_documents(document_id)"
            )
            db.execute("DELETE FROM map_documents")
            db.execute("DELETE FROM map_embeddings")
            db.executemany(
                "INSERT INTO map_embeddings VALUES(?,?,?,?)",
                (
                    (idx, digest, text, cache[digest])
                    for digest, (idx, text) in texts.items()
                ),
            )
            db.executemany("INSERT INTO map_documents VALUES(?,?)", links)
            if db.execute("SELECT count(*) FROM map_points").fetchone()[0] != len(
                links
            ):
                raise ValueError("Map changed during indexing")


if __name__ == "__main__":
    build_map()
