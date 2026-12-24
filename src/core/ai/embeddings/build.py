import argparse
from contextlib import closing
import hashlib
from pathlib import Path
import sqlite3
import time

from . import encoder
from .map_index import build_map


def reuse_index(db, previous, config):
    if not previous.is_file():
        return
    with closing(encoder.connect(previous)) as old:
        try:
            _, status, count, prior_config = encoder.metadata(old)
            if status != "ready" or prior_config != config:
                return
            encoder.validate(old, count)
        except (ValueError, sqlite3.DatabaseError):
            return
    db.execute("ATTACH DATABASE ? AS prior", (previous.resolve().as_uri() + "?mode=ro",))
    db.create_function("digest", 1, lambda value: hashlib.sha256(value.encode()).digest())
    db.execute("""INSERT INTO main.embeddings
        SELECT e.* FROM prior.embeddings e JOIN main.search_content c USING(chunk_id)
        WHERE e.input_hash=digest(c.title || char(10) || c.heading || char(10) || c.content)
    """)


def publish(candidate, gpu, force=False):
    target = encoder.WIKI
    if candidate.resolve() == target.resolve():
        raise ValueError("The staging database must differ from the active wiki")
    build(gpu, candidate, force)
    build_map(candidate,gpu,force)
    for suffix in ("-wal", "-shm", "-journal"):
        if Path(str(target) + suffix).exists():
            raise RuntimeError("Close wiki database readers before publishing")
    candidate.replace(target)
    print("Published", target)


def build(gpu, candidate=None, force=False):
    with closing(encoder.connect(candidate or encoder.WIKI, write=True)) as db:
        db.execute("PRAGMA foreign_keys=ON")
        db.execute("PRAGMA locking_mode=EXCLUSIVE")
        db.execute("BEGIN EXCLUSIVE")
        _, status, count, previous = encoder.metadata(db)
        config = encoder.settings()
        if not force and status == "ready" and previous == config:
            try:
                encoder.validate(db, count)
                print("Index matches current wiki and model")
                return
            except ValueError:
                print("Rebuilding invalid index")
        with db:
            if force or previous != config or status != "building":
                db.execute("DELETE FROM embeddings")
                if candidate is not None and not force:
                    reuse_index(db, encoder.WIKI, config)
            db.execute(
                """UPDATE wiki_metadata SET embedding_status='building',vector_count=0,
                protocol=?, model_hash=?, tokenizer_hash=? WHERE id=1""",
                config,
            )
        encode_batches(db, gpu)
        with db:
            count = db.execute("SELECT count(*) FROM embeddings").fetchone()[0]
            encoder.validate(db, count)
            if (
                db.execute("PRAGMA foreign_key_check").fetchone()
                or db.execute("PRAGMA integrity_check").fetchone()[0] != "ok"
                or encoder.settings() != config
            ):
                raise ValueError("Index verification failed")
            db.execute(
                "UPDATE wiki_metadata SET embedding_status='ready',vector_count=? WHERE id=1",
                (count,),
            )


def encode_batches(db, gpu):
    model = None
    total = db.execute("SELECT count(*) FROM chunks").fetchone()[0]
    done = dict(
        db.execute("SELECT chunk_id,input_hash FROM embeddings WHERE start_token=0")
    )
    cursor = db.execute("""SELECT chunk_id,title || char(10) || heading || char(10) || content
        FROM search_content ORDER BY chunk_id""")
    print("Building", total, "chunks, resuming", len(done), flush=True)
    started = time.monotonic()
    while batch := cursor.fetchmany(2048):
        batch = [
            (key, text, hashlib.sha256(text.encode()).digest()) for key, text in batch
        ]
        batch = [row for row in batch if done.get(row[0]) != row[2]]
        if not batch:
            continue
        if model is None:
            model = encoder.Encoder(gpu)
        encodings = model.tokenizer.encode_batch(
            [row[1] for row in batch], add_special_tokens=False
        )
        jobs = []
        for (key, _, fingerprint), tokens in zip(batch, encodings, strict=True):
            for start, end, ids in model.windows(tokens.ids, "passage"):
                jobs.append((ids, (key, start, end, fingerprint)))
        jobs.sort(key=lambda pair: len(pair[0]))
        i = 0
        with db:
            db.executemany(
                "DELETE FROM embeddings WHERE chunk_id=?",
                [(row[0],) for row in batch if row[0] in done],
            )
            while i < len(jobs):
                size = min(
                    128, max(1, 8192 // len(jobs[min(i + 127, len(jobs) - 1)][0]))
                )
                part = jobs[i : i + size]
                embeddings = model.encode([j[0] for j in part])
                db.executemany(
                    "INSERT INTO embeddings VALUES(?,?,?,?,?)",
                    [(*job[1], vec.tobytes()) for job, vec in zip(part, embeddings)],
                )
                i += size
        print(
            batch[-1][0],
            "/",
            total,
            round(time.monotonic() - started, 1),
            "seconds",
            flush=True,
        )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Build the local wiki vector index")
    parser.add_argument("--gpu", action="store_true")
    parser.add_argument("--publish-from", type=Path, help="Index a staged dump and replace the active wiki")
    parser.add_argument("--database", type=Path, help="Index this database instead of the active wiki")
    parser.add_argument("--force", action="store_true", help="Recompute every vector")
    args = parser.parse_args()
    if args.publish_from is None:
        build(args.gpu, args.database, args.force)
        build_map(args.database, gpu=args.gpu, force=args.force)
    else:
        publish(args.publish_from, args.gpu, args.force)
