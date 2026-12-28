#!/usr/bin/env python3
"""Run a disposable local backend for Apple UI tests, with no host data mounts."""
import argparse
import base64
import json
import os
from pathlib import Path
import re
import secrets
import signal
import socket
import subprocess
import tempfile
import time

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
LABEL = "askxuan.native-test"
CONTAINERS = {
    "mysql": ("mysql:8.4", ["35306:3306"], [
        "--default-time-zone=+08:00", "--max-connections=400",
        "--innodb-flush-log-at-trx-commit=2", "--skip-log-bin"]),
    "redis": ("redis:7-alpine", ["35379:6379"], ["redis-server", "--appendonly", "no", "--save", ""]),
    "rabbit": ("rabbitmq:4-alpine", ["35672:5672"], []),
    "mail": ("registry-1.docker.io/axllent/mailpit:v1.27.8", ["35825:8025", "35125:1025"], []),
    "s3": ("pgsty/minio:RELEASE.2026-08-04T00-00-00Z", ["35900:9000"], ["server", "/data"]),
}


def docker(*args):
    return subprocess.check_output(["docker", *args], text=True).strip()


def owned(work, name):
    cid = (work / (name + ".cid")).read_text().strip()
    if not re.fullmatch("[0-9a-f]{64}", cid):
        raise RuntimeError("Invalid test container ID")
    tag = (work / "run.id").read_text()
    meta = docker("inspect", "-f", '{{.Name}} {{.HostConfig.AutoRemove}} {{index .Config.Labels "' + LABEL + '"}}', cid)
    if meta != f"/wx-native-{tag}-{name} true {tag}":
        raise RuntimeError("Unexpected test container identity")
    return cid


def launch_databases(work, keys):
    tag = secrets.token_hex(8)
    (work / "run.id").write_text(tag)
    opts = {
        "mysql": dict(MYSQL_ROOT_PASSWORD=keys["mysql"], MYSQL_DATABASE="askxuan"),
        "rabbit": dict(RABBITMQ_DEFAULT_USER="dev", RABBITMQ_DEFAULT_PASS=keys["mq"],
                       RABBITMQ_SERVER_ADDITIONAL_ERL_ARGS="+S 2:2"),
        "s3": dict(MINIO_ROOT_USER="localtester", MINIO_ROOT_PASSWORD=keys["s3"]),
    }
    for name, (image, ports, command) in CONTAINERS.items():
        args = ["run", "--pull=never", "--rm", "-d", "--name", f"wx-native-{tag}-{name}",
                "--label", LABEL + "=" + tag, "--cidfile", str(work / (name + ".cid"))]
        for port in ports:
            args.extend(["-p", "127.0.0.1:" + port])
        if name in opts:
            path = work / (name + ".env")
            path.write_text("".join(f"{k}={v}\n" for k, v in opts[name].items()))
            args.extend(["--env-file", str(path)])
        docker(*args, image, *command)
        owned(work, name)


def migrations(password):
    """Apply the checked-in schema and forward migrations for an empty DB only."""
    directory = ROOT / "scripts/db"
    files = [ROOT / "db/init.sql", directory / "microservice-migration.sql", directory / "outbox.sql",
             *sorted(directory.glob("20*.sql"))]
    roles = directory / "20261022_admin_rbac.sql"
    files.remove(roles)
    files.insert(files.index(directory / "20261022_account_state_permissions.sql"), roles)
    for file in files:
        # Use the small seed directory with its taxonomy, without the large external photo catalogue.
        if file.stem in {"20261014_directory_media", "20261014_directory_example_names"}:
            continue
        raw = file.read_text()
        if file.stem == "20261014_directory_examples":
            raw = "\n".join(line for line in raw.splitlines()
                            if line.startswith("INSERT IGNORE INTO askxuan_temple.directory_tag("))
        # These older one-time alterations are already reflected in db/init.sql.
        if file.stem == "20260816_dual_track_master":
            raw = re.sub(r"ALTER TABLE `master`\s+ADD COLUMN `manage_by`[^;]*;", "", raw)
        if file.stem == "20260911_catalog_experience":
            raw = "\n".join(line for line in raw.splitlines() if "ADD COLUMN is_experience" not in line)
        if file.stem == "20261022_temple_lifecycle":
            raw = raw[raw.index("UPDATE askxuan_temple.temple SET"):]
        raw = re.sub(r"https?://[\w.-]+(?::\d+)?/", "http://127.0.0.1:35900/", raw)
        raw = re.sub(r"(?i)IDENTIFIED BY '[^']+'", "IDENTIFIED BY '" + password + "'", raw)
        # Older agent checkpoints, memory and index migrations rely on the active schema.
        database = "askxuan_ai" if "_ai_" in file.stem else "askxuan"
        yield f"\nUSE {database};\n" + raw + "\n"
    yield (HERE / "test-grants.sql").read_text()


def initialize(work, password):
    # The client reads its own container's password. No host MySQL credentials are used.
    mysql = ["docker", "exec", "-i", owned(work, "mysql"), "sh", "-c",
             'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" exec mysql -h 127.0.0.1 -uroot -N -B --default-character-set=utf8mb4 askxuan']
    for _ in range(240):
        probe = subprocess.run(mysql, input="SHOW TABLES;", capture_output=True, text=True)
        if probe.returncode == 0:
            if probe.stdout.strip():
                raise RuntimeError("Test database must be empty")
            break
        time.sleep(1)
    else:
        raise RuntimeError("MySQL startup timeout")

    def sql(script):
        result = subprocess.run(mysql, input=script, text=True, capture_output=True)
        if result.returncode:
            raise RuntimeError("MySQL " + str(re.findall(r"ERROR \d+.*?line \d+", result.stderr)))
        return result.stdout.strip()

    sql("".join(migrations(password)))
    return sql


def configure(work, keys):
    # Ruby's YAML library ships with the macOS development environment.
    files = sorted(ROOT.glob("services/*/*-service/etc/*.yaml"))
    data = subprocess.check_output(["ruby", "-rjson", "-ryaml", "-e",
                                    "puts JSON.generate(ARGV.map{|f| YAML.load_file(f)})", *files])
    configs = json.loads(data)
    endpoints = {key: "127.0.0.1:" + str(20000 + int(val["ListenOn"].split(":")[1]))
                 for config in configs for key, val in config.items()
                 if key.endswith("Rpc") and val.get("ListenOn")}
    services = {}
    for src, cfg in zip(files, configs):
        role = src.stem
        port = int(cfg["Port"]) + 20000
        services[role] = (src.parent.parent, port)
        cfg.update(Host="127.0.0.1", Port=port, DevServer=dict(Enabled=False),
                   Log=dict(Level="error", Mode="console"), Middlewares=dict(Log=False))
        cfg.pop("Telemetry", None)
        if "Etcd" in cfg:
            cfg["Etcd"]["Hosts"] = []
        if "AuthSecret" in cfg:
            cfg["AuthSecret"] = keys["jwt"]
        if "Auth" in cfg:
            cfg["Auth"]["AccessSecret"] = keys["jwt"]
        if "Redis" in cfg:
            cfg["Redis"]["Host"] = "127.0.0.1:35379"
        if "IM" in cfg:
            cfg["IM"].update(APIURL="", Secret=keys["jwt"])
        if "RabbitMQ" in cfg:
            cfg["RabbitMQ"].update(Host="127.0.0.1", Port=35672, User="dev", Password=keys["mq"])
        if "MinIO" in cfg:
            storage = cfg["MinIO"]
            storage.update(AccessKey="localtester", SecretKey=keys["s3"], Endpoint="127.0.0.1:35900")
            if "PresignEndpoint" in storage:
                storage["PresignEndpoint"] = storage["Endpoint"]
            storage["PublicBaseURL"] = storage["PublicBaseURL"].replace("localhost:9000", storage["Endpoint"])
        if "Backup" in cfg:
            cfg["Backup"].update(Enabled=False, RestoreEnabled=False, MySQLPassword="", MySQLPort=35306)
        ds = cfg.get("MySQL", cfg)
        if "DataSource" in ds:
            ds["DataSource"], count = re.subn(r":[^@]+@tcp\(127\.0\.0\.1:3306\)",
                                              ":" + keys["db"] + "@tcp(127.0.0.1:35306)", ds["DataSource"])
            if count != 1:
                raise RuntimeError("Unexpected database source for " + role)
        for key in ["PaymentGateway", "GatewayBaseURL"]:
            if key in cfg:
                cfg[key] = "http://127.0.0.1:28080"
        if "AuthServiceURL" in cfg:
            cfg["AuthServiceURL"] = "http://127.0.0.1:28081"
        for upstream in cfg.get("Upstreams", []):
            target = int(upstream["Target"].split(":")[-1])
            upstream["Target"] = "127.0.0.1:" + str(20000 + target)
            upstream.pop("ServiceName", None)
        for key, addr in endpoints.items():
            if key in cfg:
                if "ListenOn" in cfg[key]:
                    cfg[key] = dict(Name=cfg[key]["Name"], ListenOn=addr, DevServer=dict(Enabled=False),
                                    Log=dict(Level="error"))
                else:
                    cfg[key] = dict(Endpoints=[addr], NonBlock=True, Timeout=10000)
        if role == "payment" and (cfg["Provider"] != "mock" or cfg["Stripe"]["Enabled"]):
            raise RuntimeError("Requires mock-only payment")
        if role == "payment":
            cfg["GrowthEnabled"] = True
        if role == "media" and cfg["Live"]["Enabled"]:
            raise RuntimeError("Test fixture cannot start a broadcast")
        if role == "ai" and cfg["AI"]["Provider"] != "mock":
            raise RuntimeError("Use the development AI configuration")
        (work / (role + ".json")).write_text(json.dumps(cfg))
    return services


def listening(port):
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.settimeout(0.25)
        return sock.connect_ex(("127.0.0.1", port)) == 0


def run(work, workers, seed, knowledge):
    keys = {key: secrets.token_hex(20) + "Qa1" for key in ("mysql", "db", "jwt", "mq", "s3", "pw")}
    (work / "local.pw").write_text(keys["pw"])
    (work / "jwt.secret").write_text(keys["jwt"])
    services = configure(work, keys)
    if any(listening(port) for _, port in services.values()):
        raise RuntimeError("A local port in the requested range is already in use")
    build_env = {**os.environ, "GOPROXY": "off", "GOMAXPROCS": "1", "GOFLAGS": "-p=1"}
    for name, source in [("provision", HERE / "provision.go"), *[(n, s) for n, (s, _) in services.items()]]:
        subprocess.run(["go", "build", "-ldflags=-s -w", "-o", work / name, source],
                       check=True, env=build_env, cwd=ROOT)
        print("built", name, flush=True)
    launch_databases(work, keys)
    sql = initialize(work, keys["db"])
    os.environ["NATIVE_FLOW_LAB"] = str(work)
    knowledge_env = {}
    if knowledge:
        from knowledge import stack
        knowledge_env = stack.prepare(workers)
    env = {key: os.environ[key] for key in ("HOME", "USER", "LANG", "PATH", "TMPDIR") if key in os.environ}
    env.update(CHAT_FILES_DIR=str(work / "private-chat"), TZ="Asia/Shanghai", GOMAXPROCS="2",
               AUTH_SMTP_HOST="127.0.0.1", AUTH_SMTP_PORT="35125", AUTH_SMTP_FROM="no-reply@local.askxuan.test",
               AUTH_SMTP_LOCAL_TEST="true", AUTH_REDIS_HOST="127.0.0.1:35379",
               ASKXUAN_GATEWAY_URL="http://127.0.0.1:28080", HTTP_PROXY="http://127.0.0.1:1",
               HTTPS_PROXY="http://127.0.0.1:1", NO_PROXY="127.0.0.1,localhost")
    (work / "ai-settings").mkdir(mode=0o700)
    for name in services:
        process_env = env.copy()
        if name == "ai":
            process_env.update(knowledge_env)
            process_env.update(AI_AGENT_OPERATIONS_ENABLED="true", AI_SETTINGS_DIR=str(work / "ai-settings"),
                               AI_SETTINGS_ENCRYPTION_KEY=base64.b64encode(secrets.token_bytes(32)).decode())
        with (work / (name + ".log")).open("w") as log:
            workers[name] = subprocess.Popen([work / name, "-f", work / (name + ".json")],
                                             cwd=work, env=process_env, stdout=log, stderr=log)
    for _ in range(120):
        dead = [n for n, handle in workers.items() if handle.poll() is not None]
        if dead:
            raise RuntimeError("Unexpected exit " + ", ".join(dead))
        if all(listening(port) for _, port in services.values()):
            break
        time.sleep(1)
    else:
        raise RuntimeError("Service startup timeout")

    import lab
    lab.initialize(sql)
    if seed:
        import access
        import finance
        import flows
        import gallery
        import marketing
        import onboarding
        flows.seed()
        onboarding.verify_all()
        marketing.verify_all(sql)
        access.verify()
        finance.verify_sandbox()
        gallery.publish()
        gallery.fulfill()
    print("Ready http://127.0.0.1:28080/api/v1", flush=True)
    print("NATIVE_FLOW_LAB=" + str(work), flush=True)
    while not (work / "stop").exists():
        if knowledge and stack.capacity() < 7.0:
            raise RuntimeError("Disk reserve reached")
        for name, worker in workers.items():
            if worker.poll() is not None:
                raise RuntimeError("Unexpected exit of " + name)
        time.sleep(1)


def stop(work, workers):
    for worker in workers.values():
        if worker.poll() is None:
            worker.terminate()
    for worker in workers.values():
        try:
            worker.wait(timeout=6)
        except subprocess.TimeoutExpired:
            worker.kill()
            worker.wait()
    for name in CONTAINERS:
        if (work / (name + ".cid")).is_file():
            docker("stop", "--time", "10", owned(work, name))
    if (work / "kb/tag").is_file():
        from knowledge import stack
        stack.stop()


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--seed", action="store_true", help="Create mock operations and verify onboarding")
    parser.add_argument("--knowledge", action="store_true", help="Start a private WeKnora and use a local Apple embedding")
    options = parser.parse_args()
    if not __debug__:
        parser.error("Assertions must be enabled")
    if os.getenv("DOCKER_HOST") or not docker("context", "inspect", "--format", "{{.Endpoints.docker.Host}}").startswith("unix://"):
        parser.error("Requires a local Docker socket")
    os.umask(0o077)
    signal.signal(signal.SIGTERM, signal.default_int_handler)
    with tempfile.TemporaryDirectory(prefix="askxuan-native-") as directory:
        workers = {}
        try:
            run(Path(directory), workers, options.seed, options.knowledge)
        except KeyboardInterrupt:
            pass
        finally:
            stop(Path(directory), workers)
