"""Fetch only pinned offline inputs. No downloads are performed at service startup."""
from concurrent.futures import ThreadPoolExecutor
from hashlib import sha256
import json
from pathlib import Path
import subprocess
import sys
from urllib.parse import quote

if len(sys.argv) != 2:
    raise SystemExit("usage: python3 prepare.py /path/to/cache")
cache = Path(sys.argv[1]).resolve()
lock = json.loads(Path(__file__).with_name("sources.json").read_text())


def get_file(job):
    key, path, digest = job
    target = cache / key / path
    if not target.exists():
        repo, rev = lock[key]["repo"], lock[key]["commit"]
        url = f"https://raw.githubusercontent.com/{repo}/{rev}/{quote(path)}"
        if path == "mingyu.mjs":
            url = f"https://github.com/{repo}/releases/download/v2.2.0/mingyu.mjs"
        target.parent.mkdir(parents=True, exist_ok=True)
        data = subprocess.check_output(["curl", "-fsSL", "--retry", "2", "--max-time", "180", url])
        if sha256(data).hexdigest() != digest:
            raise SystemExit(f"unexpected source hash for {path}")
        target.write_bytes(data)
    if sha256(target.read_bytes()).hexdigest() != digest:
        raise SystemExit(f"cached source changed: {path}")


jobs = [(k, p, d) for k, meta in lock.items() for p, d in meta["files"].items()]
with ThreadPoolExecutor(4) as pool:
    list(pool.map(get_file, jobs))
print(f"{len(jobs)} files verified")
