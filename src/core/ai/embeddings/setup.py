import argparse
import importlib.metadata
import platform
import shutil
import subprocess
import sys
import urllib.request

from .assets import CHECKSUMS, MODELS, digest

E5 = "https://huggingface.co/intfloat/multilingual-e5-small/resolve/614241f622f53c4eeff9890bdc4f31cfecc418b3/"
SOURCES = {"model.onnx": E5 + "onnx/model.onnx", "tokenizer.json": E5 + "tokenizer.json"}


def fetch(path, url, checksum, force=False):
    path.parent.mkdir(parents=True, exist_ok=True)
    if not force and path.exists() and digest(path) == checksum:
        return
    print("Downloading", path.name, flush=True)
    tmp = path.with_suffix(".download")
    with urllib.request.urlopen(url, timeout=120) as response, tmp.open("wb") as out:
        shutil.copyfileobj(response, out)
    if digest(tmp) != checksum:
        raise ValueError(f"Invalid checksum for {path.name}")
    tmp.replace(path)


def installed(dependency):
    package, version = dependency.split("==")
    try:
        return importlib.metadata.version(package) == version
    except importlib.metadata.PackageNotFoundError:
        return False


def install(force=False):
    windows = sys.platform == "win32"
    if platform.machine().lower() not in ("x86_64", "amd64") or not (
        windows or sys.platform == "linux"
    ):
        raise SystemExit("Embedding installer requires Linux or Windows x64")
    deps = ["tokenizers==0.22.2", "numpy==2.5.5"]
    if not installed("onnxruntime-gpu==1.24.4"):
        deps.append("onnxruntime==1.24.4")
    if force or not all(map(installed, deps)):
        subprocess.run([sys.executable, "-m", "pip", "install", *deps], check=True)
    else:
        print("Python dependencies are current")
    for name, url in SOURCES.items():
        fetch(MODELS / name, url, CHECKSUMS[name], force=force)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--force", action="store_true")
    install(parser.parse_args().force)
