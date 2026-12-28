"""Standalone WeKnora test network. Read-only image cache, no shared volumes."""
from pathlib import Path
import json
import os
import secrets
import shutil
import subprocess
import sys
import time
import urllib.error
import urllib.request

HERE = Path(__file__).resolve().parent
TEMPLATE = HERE.parents[3] / "deploy/weknora"
WORK = Path(os.environ["NATIVE_FLOW_LAB"]) / "kb"
SPOOL = WORK / "spool"
LABEL = "askxuan.native-knowledge"
LOCAL = "http://127.0.0.1:35805/api/v1"
os.umask(0o077)
urllib.request.install_opener(urllib.request.build_opener(urllib.request.ProxyHandler({})))


def docker(*args, env=None):
    return subprocess.check_output(["docker", *args], env=env, text=True).strip()


def capacity():
    return shutil.disk_usage(WORK.parent).free / (1024 ** 3)


def prepare(workers):
    """Only called under run.py when the operator explicitly selected --knowledge."""
    if capacity() < 7.8:
        raise RuntimeError("Insufficient disk reserve")
    SPOOL.mkdir(mode=0o700, parents=True)
    encoder = WORK / "encoder"
    subprocess.run(["xcrun", "swiftc", "-j", "1", HERE / "Embedding.swift", "-o", encoder], check=True)
    workers["embedding"] = subprocess.Popen([encoder, SPOOL])
    for _ in range(300):
        if (SPOOL / "dimension").is_file():
            break
        if workers["embedding"].poll() is not None:
            raise RuntimeError("A local Apple Chinese sentence embedding is required")
        time.sleep(0.1)
    else:
        raise RuntimeError("Local sentence embedding startup timeout")
    setup()
    return json.loads((WORK / "client.json").read_text())


def names():
    tag = (WORK / "tag").read_text()
    return tag, "wx-kb-" + tag


def stop_service(service):
    tag, prefix = names()
    name = prefix + "-" + service
    entries = docker("ps", "-aq", "--filter", "label=" + LABEL + "=" + tag,
                     "--filter", "name=^/" + name + "$")
    if not entries:
        return
    identity = docker("inspect", "--format", '{{.Name}} {{.HostConfig.AutoRemove}}', entries)
    if identity != "/" + name + " true":
        raise RuntimeError("Unexpected container identity")
    docker("stop", "--time", "10", entries)


def stop():
    tag, prefix = names()
    for service in ("bridge", "knowledge", "reader", "cache", "db"):
        stop_service(service)
    for network in (prefix + "-entry", prefix + "-private"):
        current = docker("network", "ls", "--filter", "label=" + LABEL + "=" + tag, "--format", "{{.Name}}")
        if network in current.splitlines():
            docker("network", "rm", network)
    for kind in ("container", "network", "volume"):
        args = ["--all"] if kind == "container" else []
        result = docker(kind, "ls", *args, "--filter", "label=" + LABEL + "=" + tag, "-q")
        if result:
            raise RuntimeError("Unexpected remaining resources " + kind)
    (SPOOL / "stop").touch()
    print("PASS no remaining containers, networks or named volumes", flush=True)


def start(service, image, mb, args, values=None, cmd=None):
    tag, prefix = names()
    if capacity() < 7.2:
        raise RuntimeError("Insufficient disk reserve")
    net = prefix + ("-entry" if service == "bridge" else "-private")
    opts = ["run", "--rm", "--pull=never", "-d", "--network", net, "--network-alias", service,
            "--name", prefix + "-" + service, "--label", LABEL + "=" + tag,
            "--memory", str(mb) + "m", "--cpus", "1", "--log-opt", "max-size=2m", "--log-opt", "max-file=1"]
    if values:
        for k in values:
            opts.extend(["--env", k])
    docker(*opts, *args, image, *(cmd or []), env={**os.environ, **(values or {})})
    print("started", service, flush=True)


def engine(closed):
    values = json.loads((WORK / "engine.env.json").read_text())
    values["DISABLE_REGISTRATION"] = "true" if closed else "false"
    app = "wechatopenai/weknora-app@sha256:66f26e5349b41acb7c683c32c3bd066121b6b931008b66c2f92304f51d84b426"
    start("knowledge", app, 960,
          ["-v", f"{WORK}/config.yaml:/app/config/config.yaml:ro",
           "-v", f"{WORK}/builtin_models.yaml:/app/config/builtin_models.yaml:ro",
           "--tmpfs", "/data/files:rw,size=96m"], values)
    for _ in range(120):
        try:
            with urllib.request.urlopen(LOCAL.removesuffix("/api/v1") + "/health", timeout=4) as result:
                if result.status == 200:
                    print("PASS knowledge health, registration disabled =", closed, flush=True)
                    return
        except (OSError, ValueError):
            pass
        if capacity() < 7:
            raise RuntimeError("Disk reserve")
        time.sleep(1)
    raise RuntimeError("WeKnora startup failed")


def request(path, data, token=None):
    keys = json.loads((WORK / "bridge.env.json").read_text())
    headers = {"Content-Type": "application/json", "X-Lab-Boot": keys["LOCAL_BOOT"]}
    if token:
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request(LOCAL + path, data=json.dumps(data).encode(), headers=headers)
    with urllib.request.urlopen(req, timeout=40) as r:
        out = json.load(r)
    if not out.get("success"):
        raise RuntimeError("Local test service bootstrap failed")
    return out


def setup():
    if capacity() < 7.8:
        raise RuntimeError("Insufficient disk reserve")
    dimension = int((SPOOL / "dimension").read_text())
    if (WORK / "tag").exists():
        raise RuntimeError("Already initialized")
    (WORK / "tag").write_text(secrets.token_hex(8))
    tag, prefix = names()
    for net, args in [("private", ["--internal"]), ("entry", ["--opt", "com.docker.network.bridge.enable_ip_masquerade=false"])]:
        docker("network", "create", "--label", LABEL + "=" + tag, *args, prefix + "-" + net)
    db = secrets.token_hex(18)
    redis = secrets.token_hex(18)
    bridge = dict(LOCAL_BOOT=secrets.token_hex(24), DIMENSION=str(dimension), LOCAL_EMBEDDING=secrets.token_hex(24))
    values = dict(DB_DRIVER="postgres", DB_HOST="db", DB_PORT="5432", DB_USER="weknora", DB_NAME="weknora",
                  DB_PASSWORD=db, REDIS_ADDR="cache:6379", REDIS_PASSWORD=redis, JWT_SECRET=secrets.token_hex(32),
                  SYSTEM_AES_KEY=secrets.token_hex(16), RETRIEVE_DRIVER="postgres", STORAGE_TYPE="local",
                  STORAGE_ALLOW_LIST="local", LOCAL_STORAGE_BASE_DIR="/data/files", DOCREADER_ADDR="reader:50051",
                  BUILTIN_MODELS_CONFIG="/app/config/builtin_models.yaml", AI_EMBEDDING_KEY=bridge["LOCAL_EMBEDDING"],
                  SSRF_WHITELIST="embedding", SSRF_DNS_WHITELIST_ONLY="true", NEO4J_ENABLE="false",
                  WEKNORA_SANDBOX_DOCKER_ENABLED="false", WEKNORA_MODEL_MAX_CONCURRENCY="1",
                  LOG_LEVEL="error", MAX_FILE_SIZE_MB="20", GOMAXPROCS="2")
    (WORK / "engine.env.json").write_text(json.dumps(values))
    (WORK / "bridge.env.json").write_text(json.dumps(bridge))
    models = (TEMPLATE / "builtin_models.yaml").read_text().split("  - id: askxuan-rerank")[0]
    models = models.replace("BAAI/bge-small-zh-v1.5", "apple-chinese-local").replace("dimension: 512", f"dimension: {dimension}")
    (WORK / "builtin_models.yaml").write_text(models)
    cfg = (TEMPLATE / "config.yaml").read_text().replace('host: "127.0.0.1"', 'host: "0.0.0.0"', 1)
    (WORK / "config.yaml").write_text(cfg)
    for name in ("builtin_models.yaml", "config.yaml"):
        (WORK / name).chmod(0o644)
    start("db", "paradedb/paradedb@sha256:78d65750f0f88a56548526201bcab9910f83b90fe929cdbf979890f3f80b0f95",
          1200, ["--shm-size=192m", "--tmpfs", "/var/lib/postgresql/data:rw,size=512m"],
          dict(POSTGRES_USER="weknora", POSTGRES_DB="weknora", POSTGRES_PASSWORD=db))
    start("cache", "redis:7.0-alpine", 100, [], dict(KB_REDIS_PASSWORD=redis),
          ["sh", "-c", 'exec redis-server --save "" --appendonly no --requirepass "$KB_REDIS_PASSWORD"'])
    start("reader", "wechatopenai/weknora-docreader@sha256:809d0201da937f8f5acc5fc8d7a3b5aec5b0eaab2ddae76b53f71dd140e08b88",
          896, ["--tmpfs", "/tmp/docreader:rw,size=64m"], dict(LOG_LEVEL="error", DOCREADER_GRPC_MAX_WORKERS="1",
          DOCREADER_GRPC_MAX_FILE_SIZE_MB="20", DOCREADER_IMAGE_OUTPUT_DIR="/tmp/docreader", SSRF_DNS_WHITELIST_ONLY="true"))
    start("bridge", "node:24.23.0-bookworm-slim", 96,
          ["-p", "127.0.0.1:35805:8080", "-p", "127.0.0.1:35806:9981",
           "-v", f"{SPOOL}:/spool", "-v", f"{HERE}/bridge.mjs:/bridge.mjs:ro"], bridge, ["node", "/bridge.mjs"])
    docker("network", "connect", "--alias", "embedding", prefix + "-private", prefix + "-bridge")
    for _ in range(120):
        try:
            if "accepting connections" in docker("exec", prefix + "-db", "pg_isready", "-h", "127.0.0.1", "-U", "weknora"):
                break
        except subprocess.CalledProcessError:
            pass
        time.sleep(1)
    engine(False)
    bootstrap()


def bootstrap():
    bridge = json.loads((WORK / "bridge.env.json").read_text())
    (SPOOL / "bootstrap").touch()
    try:
        account = dict(email="native@local.example", password=secrets.token_hex(10) + "Z9x!")
        request("/auth/register", dict(account, username="Local Native Flow"))
        result = request("/auth/login", account)
        tenant = result["active_tenant"]["id"]
        key = request(f"/tenants/{tenant}/api-keys", dict(name="Local test only", full_access=True), result["token"])
        data = dict(AI_WEKNORA_URL=LOCAL.removesuffix("/api/v1"), AI_WEKNORA_KEY=key["data"]["token"],
                    AI_WEKNORA_EMBEDDING_ID="askxuan-embedding", AI_EMBEDDING_URL="http://127.0.0.1:35806/v1",
                    AI_EMBEDDING_MODEL="apple-chinese-local", AI_EMBEDDING_KEY=bridge["LOCAL_EMBEDDING"])
        (WORK / "client.json").write_text(json.dumps(data))
    finally:
        (SPOOL / "bootstrap").unlink(missing_ok=True)
    stop_service("knowledge")
    engine(True)
    check()


def check():
    data = json.loads((WORK / "client.json").read_text())
    for endpoint, status in [("/auth/register", 404), ("/knowledge-bases", 401)]:
        try:
            urllib.request.urlopen(LOCAL + endpoint, timeout=5)
        except urllib.error.HTTPError as err:
            assert err.code == status
            print("PASS", endpoint, status, flush=True)
        else:
            raise RuntimeError("Unexpected unauthenticated access")
    req = urllib.request.Request(LOCAL + "/system/info", headers={"X-API-Key": data["AI_WEKNORA_KEY"]})
    with urllib.request.urlopen(req, timeout=10) as r:
        info = json.load(r)
        assert info["data"]["version"].lstrip("v") == "0.9.1"
        print("PASS isolated WeKnora 0.9.1 authenticated", flush=True)
    req = urllib.request.Request(LOCAL + "/models", headers={"X-API-Key": data["AI_WEKNORA_KEY"]})
    with urllib.request.urlopen(req, timeout=5) as r:
        body = json.load(r)
        assert body["success"] and any(m["id"] == "askxuan-embedding" for m in body["data"])
        print("PASS isolated embedding model listed", flush=True)
    req = urllib.request.Request(data["AI_EMBEDDING_URL"] + "/embeddings",
        data=json.dumps(dict(input=["松风亭入口", "另一处大殿"])).encode(),
        headers={"Content-Type": "application/json", "Authorization": "Bearer " + data["AI_EMBEDDING_KEY"]})
    with urllib.request.urlopen(req, timeout=12) as r:
        rows = json.load(r)["data"]
        assert len(rows) == 2 and rows[0]["embedding"] != rows[1]["embedding"]
        assert all(len(row["embedding"]) == int((SPOOL / "dimension").read_text()) for row in rows)
        print("PASS two independent local embeddings")


if __name__ == "__main__":
    if os.getenv("DOCKER_HOST") or not docker("context", "inspect", "--format", "{{.Endpoints.docker.Host}}").startswith("unix://"):
        raise SystemExit("Local Docker socket required")
    if sys.argv[1:] == ["up"]:
        setup()
    elif sys.argv[1:] == ["down"]:
        stop()
    elif sys.argv[1:] == ["check"]:
        check()
    else:
        raise SystemExit("Use up, down or check")
