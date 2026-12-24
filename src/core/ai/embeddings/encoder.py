import hashlib
import os
import sqlite3

from .assets import CHECKSUMS, MODELS, ROOT, digest

os.environ.setdefault("OPENBLAS_NUM_THREADS", "2")
os.environ.setdefault("RAYON_NUM_THREADS", "4")
import numpy as np
import onnxruntime as ort
from tokenizers import Tokenizer

DIM = 384
PROTOCOL = "e5-v1:query/passage:mean-l2:512:64:float32-le"
WIKI = ROOT / "data/sqlite/wiki.sqlite"


def settings():
    for name in ("model.onnx", "tokenizer.json"):
        if digest(MODELS / name) != CHECKSUMS[name]:
            raise ValueError("Unexpected encoder asset")
    return PROTOCOL, CHECKSUMS["model.onnx"], CHECKSUMS["tokenizer.json"]


def connect(path, write=False):
    mode = "rw" if write else "ro"
    return sqlite3.connect(path.resolve().as_uri() + "?mode=" + mode, uri=True)


class Encoder:
    def __init__(self, gpu=False):
        self.tokenizer = Tokenizer.from_file(str(MODELS / "tokenizer.json"))
        self.tokenizer.no_padding()
        self.tokenizer.no_truncation()
        self.prefix = {k: self.tokens(k + ":") for k in ("query", "passage")}
        options = ort.SessionOptions()
        options.intra_op_num_threads = 4
        providers = ["CPUExecutionProvider"]
        if gpu:
            ort.preload_dlls(directory="")
            providers.insert(0, "CUDAExecutionProvider")
        self.session = ort.InferenceSession(
            str(MODELS / "model.onnx"), options, providers=providers
        )
        if gpu and self.session.get_providers()[0] != "CUDAExecutionProvider":
            raise RuntimeError("GPU provider unavailable. Use the default CPU builder.")
        self.inputs = {i.name for i in self.session.get_inputs()}

    def tokens(self, text):
        return self.tokenizer.encode(text, add_special_tokens=False).ids

    def windows(self, ids, kind):
        prefix = self.prefix[kind]
        width = 510 - len(prefix)
        for start in range(0, len(ids), width - 64):
            end = min(start + width, len(ids))
            yield start, end, [0, *prefix, *ids[start:end], 2]
            if end == len(ids):
                break

    def encode(self, rows):
        tokens = np.full((len(rows), max(map(len, rows))), 1, dtype=np.int64)
        for i, row in enumerate(rows):
            tokens[i, : len(row)] = row
        mask = (tokens != 1).astype(np.int64)
        feeds = {"input_ids": tokens, "attention_mask": mask}
        if "token_type_ids" in self.inputs:
            feeds["token_type_ids"] = np.zeros_like(tokens)
        hidden = self.session.run(None, feeds)[0]
        pooled = np.einsum("ijk,ij->ik", hidden, mask.astype(np.float32))
        norm = np.linalg.norm(pooled, axis=1, keepdims=True)
        if (
            pooled.shape != (len(rows), DIM)
            or not np.isfinite(norm).all()
            or (norm <= 0).any()
        ):
            raise ValueError("Invalid model output")
        return (pooled / norm).astype("<f4")


def metadata(db):
    if db.execute("PRAGMA user_version").fetchone()[0] != 3:
        raise ValueError("Rebuild the wiki with make wiki-dump")
    row = db.execute("""SELECT build_id,embedding_status,vector_count,protocol,model_hash,tokenizer_hash
                         FROM wiki_metadata WHERE id=1""").fetchone()
    if row is None:
        raise ValueError("Missing wiki metadata")
    return row[0], row[1], row[2], row[3:]


def validate(db, expected):
    chunks = db.execute("SELECT count(*) FROM chunks").fetchone()[0]
    count, first = db.execute(
        "SELECT count(*),sum(start_token=0) FROM embeddings"
    ).fetchone()
    if not chunks or count != expected or first != chunks:
        raise ValueError("Incomplete vector index")
    db.create_function(
        "input_digest", 1, lambda text: hashlib.sha256(text.encode()).digest()
    )
    matched = db.execute("""SELECT count(*) FROM embeddings e JOIN search_content c USING(chunk_id)
        WHERE e.input_hash=input_digest(c.title || char(10) || c.heading || char(10) || c.content)
        """).fetchone()[0]
    if matched != expected:
        raise ValueError("Stale embedding input")
