#!/usr/bin/env python3
"""Compare the pinned WeKnora Go retriever and the candidate patch against pg_search."""
import argparse
import os
from pathlib import Path
import re
import secrets
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.request

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from paradedb import check_source, docker, query, COMPOSE, HERE, IMAGE, REV

TEST_REV = "c0578c52f43494bd5a023d05954455b9b47cfc2c"
PACKAGE = "internal/application/repository/retriever/postgres"
TEST = "TestKeywordsRetrieveWithQuestionGenerationOff"


def offline_cache(src, work, env, fetch_metadata):
    # Existing package trees remain in place. All generated module metadata
    # and build files live only in the new test directory.
    original = Path(subprocess.check_output(["go", "env", "GOMODCACHE"], env=env, text=True).strip())
    modules = work / "modules"
    proxy = work / "metadata"
    proxy.mkdir()
    env["GOMODCACHE"] = str(modules)
    env["GOPROXY"] = proxy.as_uri()
    mod = (src / "go.mod").read_text()
    checksums = (src / "go.sum").read_text()
    downloads = 0
    for module, version in re.findall(r"^(?:require )?\s*([^\s]+)\s+(v[^\s]+)", mod, re.M):
        if module == "github.com/firecrawl/anydoc/go":
            continue  # Provided by third_party at the pinned revision.
        if module.endswith("/otelgrpc"):
            version = "v0.59.0"
        name = re.sub(r"[A-Z]", lambda m: "!" + m.group(0).lower(), module)
        folder = name + "@" + version
        if (original / folder).is_dir() and not (modules / folder).exists():
            (modules / folder).parent.mkdir(parents=True, exist_ok=True)
            (modules / folder).symlink_to(original / folder, target_is_directory=True)
        for suffix in [".info", ".mod", ".ziphash"]:
            rel = name + "/@v/" + version + suffix
            cached = original / "cache/download" / rel
            if cached.is_file():
                destination = modules / "cache/download" / rel
                destination.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(cached, destination)
            elif suffix == ".mod" and fetch_metadata and module + " " + version + "/go.mod h1:" in checksums:
                with urllib.request.urlopen("https://proxy.golang.org/" + rel, timeout=25) as response:
                    data = response.read(128 * 1024 + 1)
                downloads += len(data)
                if len(data) > 128 * 1024 or downloads > 1024 * 1024:
                    raise RuntimeError("Metadata download limit exceeded")
                destination = proxy / rel
                destination.parent.mkdir(parents=True, exist_ok=True)
                destination.write_bytes(data)
    print("Pinned .mod bytes fetched", downloads, flush=True)


def build(repo, work, fetch_metadata):
    check_source(repo)
    src = work / "src"
    src.mkdir()
    with subprocess.Popen(["git", "-C", repo, "archive", REV, "go.mod", "go.sum", "third_party", "internal",
                           "cmd/server", "client", "config", "migrations"], stdout=subprocess.PIPE) as archive:
        subprocess.run(["tar", "-C", src, "-xf", "-"], stdin=archive.stdout, check=True)
        if archive.wait():
            raise RuntimeError("Could not extract pinned sources")
    case = PACKAGE + "/keyword_retrieval_integration_test.go"
    (src / case).write_bytes(subprocess.check_output(["git", "-C", repo, "show", TEST_REV + ":" + case]))
    env = {**os.environ, "GOFLAGS": "-mod=readonly -p=1", "GOMAXPROCS": "1",
           "GOWORK": "off", "GOPROXY": "off", "GONOPROXY": "none", "GOCACHE": str(work / "gocache")}
    offline_cache(src, work, env, fetch_metadata)
    for version in ("baseline", "patched"):
        if version == "patched":
            subprocess.run(["git", "apply", "--whitespace=error", HERE / "keyword-v0.9.1.patch"], cwd=src, check=True)
        subprocess.run(["nice", "-n", "15", "go", "test", "-c", "-vet=off", "-ldflags=-s -w",
                        "-o", work / version, "./" + PACKAGE], env=env, cwd=src, check=True)
        print("PASS compiled", version, flush=True)


def compare(work):
    if REV not in COMPOSE.read_text() or IMAGE not in COMPOSE.read_text():
        raise RuntimeError("Deployment baseline changed")
    if os.getenv("DOCKER_HOST") or not docker("context", "inspect", "--format", "{{.Endpoints.docker.Host}}").startswith("unix://"):
        raise RuntimeError("A local Docker context is required")
    if shutil.disk_usage(work).free < 7 * 1024**3:
        raise RuntimeError("Disk reserve")
    nonce = secrets.token_hex(8)
    label = "askxuan.pg-retriever"
    network = docker("network", "create", "--label", label + "=" + nonce, "--opt",
                     "com.docker.network.bridge.enable_ip_masquerade=false", "wx-retriever-" + nonce)
    cid = ""
    password = secrets.token_hex(20)
    try:
        cid = subprocess.check_output([
            "docker", "run", "--rm", "--pull=never", "-d", "--network", network, "--cpus=1",
            "--memory=864m", "--shm-size=160m", "--tmpfs", "/var/lib/postgresql/data:rw,size=448m",
            "--label", label + "=" + nonce, "-p", "127.0.0.1:35812:5432", "--env", "POSTGRES_PASSWORD", IMAGE],
            text=True, env={**os.environ, "POSTGRES_PASSWORD": password}).strip()
        for _ in range(120):
            if subprocess.run(["docker", "exec", cid, "pg_isready", "-h", "127.0.0.1", "-U", "postgres"],
                              capture_output=True).returncode == 0:
                break
            time.sleep(1)
        else:
            raise RuntimeError("Test database did not start")
        query(cid, "CREATE EXTENSION IF NOT EXISTS pg_search;")
        if query(cid, "SELECT extversion FROM pg_extension WHERE extname='pg_search'") != ["0.25.11"]:
            raise RuntimeError("Unexpected extension version")
        dsn = "postgres://postgres:" + password + "@127.0.0.1:35812/postgres?sslmode=disable"
        for version in ("baseline", "patched"):
            r = subprocess.run([work / version, "-test.v", "-test.count=1", "-test.run", "^" + TEST + "$"],
                               cwd=work, capture_output=True, text=True, timeout=90,
                               env={**os.environ, "WEKNORA_RETRIEVER_TEST_PARADEDB_DSN": dsn, "GOMAXPROCS": "1"})
            lines = (r.stdout + r.stderr).replace(password, "[hidden]").splitlines()
            summary = [line for line in lines if re.search("XX000|Unsupported query shape|^--- |^=== ", line)]
            print(version, *summary, sep="\n", flush=True)
            if version == "baseline":
                if not r.returncode or not any("XX000" in line for line in summary):
                    raise RuntimeError("Original regression did not reproduce")
            elif r.returncode or not any("--- PASS: " + TEST in line for line in summary):
                raise RuntimeError("Patched Go retrieval did not pass")
        print("PASS actual Go retrieval in both modes and mixed KB filtering")
    finally:
        if cid:
            if docker("inspect", "-f", '{{index .Config.Labels "' + label + '"}}', cid) != nonce:
                raise RuntimeError("Unknown test container")
            docker("stop", "--time", "10", cid)
        if docker("network", "inspect", "-f", '{{index .Labels "' + label + '"}}', network) != nonce:
            raise RuntimeError("Unknown test network")
        docker("network", "rm", network)
        print("PASS dedicated container and network removed")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--fetch-metadata", action="store_true", help="Fetch only missing go.sum-pinned .mod files from proxy.golang.org")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="askxuan-retriever-") as root:
        build(args.source, Path(root), args.fetch_metadata)
        compare(Path(root))
