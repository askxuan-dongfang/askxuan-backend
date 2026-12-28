#!/usr/bin/env python3
"""Read only the pinned Git objects. Exercise SQL in a fresh offline database."""
import argparse
import os
from pathlib import Path
import re
import secrets
import subprocess
import tempfile
import time

HERE = Path(__file__).resolve().parent
COMPOSE = HERE.parents[2] / "deploy/weknora/compose.yaml"
REV = "71c32af9273482e0dad013d0e3bea2f4d719516c"
IMAGE = "paradedb/paradedb@sha256:78d65750f0f88a56548526201bcab9910f83b90fe929cdbf979890f3f80b0f95"
REPOSITORY = "internal/application/repository/retriever/postgres/repository.go"
OLD = "source_id <> chunk_id AND substr(source_id, 1, length(chunk_id) + 1) = chunk_id || '-'"
NEW = "starts_with(source_id, concat(chunk_id, '-'))"


def check_source(repo):
    """Check applicability in an empty temporary tree without changing any checkout."""
    with tempfile.TemporaryDirectory() as tmp:
        for name, blob in [
            (REPOSITORY, "cc66e61470766d94090b114e8fdda69774d07a29"),
            ("internal/types/generated_question_retrieval.go", "2d6acdd773aed15ee0968995f7e8f05369d30cbb"),
        ]:
            git = ["git", "-C", repo]
            if subprocess.check_output([*git, "rev-parse", REV + ":" + name], text=True).strip() != blob:
                raise SystemExit("Pinned source mismatch")
            target = Path(tmp) / name
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(subprocess.check_output([*git, "cat-file", "blob", blob]))
        subprocess.run(["git", "apply", "--whitespace=error", HERE / "keyword-v0.9.1.patch"], cwd=tmp, check=True)
        subprocess.run(["gofmt", "-l", REPOSITORY], cwd=tmp, check=True)
        code = (Path(tmp) / REPOSITORY).read_text()
        if NEW not in code or code.count('types.GeneratedQuestionRowPredicate("")') != 1:
            raise SystemExit("Patch must affect only the keyword branch")
        print("PASS WeKnora v0.9.1 original source and optional patch", REV, flush=True)


def docker(*args):
    return subprocess.check_output(["docker", *args], text=True).strip()


def query(cid, sql, expect_error=False):
    # Connect only inside the dedicated networkless container, with no external database arguments.
    run = subprocess.run(
        ["docker", "exec", "-i", cid, "psql", "-XAt", "-U", "postgres", "-d", "postgres",
         "-v", "ON_ERROR_STOP=1", "-v", "VERBOSITY=verbose"],
        text=True, input=sql, capture_output=True, timeout=60)
    if expect_error:
        if run.returncode == 0 or "XX000" not in run.stderr or "Unsupported query shape" not in run.stderr:
            raise RuntimeError("Expected original query to fail with XX000, got " + run.stderr[:300])
        print("PASS original predicate reproduced XX000 Unsupported query shape")
    elif run.returncode:
        raise RuntimeError(run.stderr[:500])
    return run.stdout.strip().splitlines()


def test_queries(cid):
    query(cid, """CREATE EXTENSION IF NOT EXISTS pg_search;
        CREATE TABLE embeddings (
            id SERIAL PRIMARY KEY, source_id VARCHAR(64) NOT NULL, source_type INTEGER NOT NULL,
            chunk_id VARCHAR(64), knowledge_id VARCHAR(64), knowledge_base_id VARCHAR(64),
            tag_id VARCHAR(64), content TEXT, is_enabled BOOLEAN
        );
        CREATE INDEX search_idx ON embeddings USING bm25
            (id, knowledge_base_id, content, knowledge_id, chunk_id)
            WITH (key_field='id',text_fields='{"content":{"tokenizer":{"type":"chinese_lindera"}}}');
        INSERT INTO embeddings(source_id,source_type,chunk_id,knowledge_id,knowledge_base_id,content,is_enabled)
        VALUES ('body',0,'body','doc','off','禅修基础 禅修心得',true),
               ('body-q1',0,'body','doc','off','禅修 禅修 禅修 禅修 禅修',true),
               ('open',0,'open','doc2','on','禅修入门',true),
               ('open-q1',0,'open','doc2','on','禅修 问答',true),
               ('disabled',0,'disabled','doc','off','禅修测试',false),
               ('other',0,'other','unrelated','off','禅修资料',true),
               ('outside',0,'outside','unrelated','outside','禅修资料',true);""")
    if query(cid, """SELECT current_setting('server_version_num')::int/10000, extversion
                     FROM pg_extension WHERE extname='pg_search';""") != ["17|0.25.11"]:
        raise RuntimeError("Unexpected PostgreSQL or pg_search version")
    print("PASS PostgreSQL 17, pg_search 0.25.11, Chinese BM25 index")

    def search(condition, scope="knowledge_base_id IN ('off') AND knowledge_id IN ('doc')", limit=10):
        return f"""SELECT paradedb.score(id) AS score, source_id FROM embeddings WHERE {scope}
            AND content ||| '禅修' AND (is_enabled IS NULL OR is_enabled = true)
            AND NOT (knowledge_base_id IN ('off') AND source_type = 0 AND chunk_id <> '' AND {condition})
            ORDER BY score DESC LIMIT {limit};"""

    query(cid, search(OLD), expect_error=True)
    for sql, expected in [
        (search(NEW, limit=1), {"body"}),
        (search(NEW), {"body"}),
        (search(NEW, "knowledge_base_id IN ('off','on')"), {"body", "other", "open", "open-q1"}),
        (search(NEW, "knowledge_base_id IN ('off') AND knowledge_id IN ('missing')"), set()),
    ]:
        rows = [r.split("|") for r in query(cid, sql)]
        if {r[1] for r in rows} != expected or len(rows) != len(expected) or any(float(r[0]) <= 0 for r in rows):
            raise RuntimeError("Unexpected scoped retrieval " + repr(rows))
        print("PASS patched predicate returned", sorted(expected))


def run():
    source = COMPOSE.read_text()
    if REV not in source or "image: " + IMAGE not in source:
        raise SystemExit("Deployment baseline changed, re-evaluate this test")
    if os.getenv("DOCKER_HOST") or not docker("context", "inspect", "--format", "{{.Endpoints.docker.Host}}").startswith("unix://"):
        raise SystemExit("Use a local Docker context")
    label = "askxuan.keyword-test"
    nonce = secrets.token_hex(10)
    cid = subprocess.check_output([
        "docker", "run", "--rm", "-d", "--network=none", "--pull=never", "--cpus=1",
        "--memory=1250m", "--shm-size=192m", "--tmpfs", "/var/lib/postgresql/data:rw,size=512m",
        "--label", label + "=" + nonce, "--env", "POSTGRES_PASSWORD", IMAGE],
        text=True, env={**os.environ, "POSTGRES_PASSWORD": secrets.token_hex(24)}).strip()
    if not re.fullmatch("[0-9a-f]{64}", cid):
        raise RuntimeError("Unexpected container ID")
    try:
        for _ in range(120):
            ready = subprocess.run(["docker", "exec", cid, "pg_isready", "-h", "127.0.0.1",
                                    "-U", "postgres", "-d", "postgres"], capture_output=True)
            if ready.returncode == 0:
                break
            time.sleep(1)
        else:
            raise RuntimeError("Database did not start")
        test_queries(cid)
    finally:
        owner = docker("inspect", "-f", '{{index .Config.Labels "' + label + '"}}', cid)
        if owner != nonce:
            raise RuntimeError("Container ownership changed")
        docker("stop", "--time", "10", cid)
        if docker("ps", "-aq", "--filter", "label=" + label + "=" + nonce):
            raise RuntimeError("Test container still present")
        print("PASS disposable container removed")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", type=Path, help="Existing local WeKnora Git repository with the v0.9.1 objects")
    parser.add_argument("--source-only", action="store_true")
    args = parser.parse_args()
    if args.source:
        check_source(args.source)
    if args.source_only and not args.source:
        parser.error("--source-only requires --source")
    if not args.source_only:
        run()
