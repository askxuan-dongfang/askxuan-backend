#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
fixture="$(mktemp -d)"
fixture_id="$(basename "$fixture" | tr '[:upper:]' '[:lower:]' | tr -cd '[:alnum:]')"
project="weknora-storage-$fixture_id"
suffix="v091-drill"
old=paradedb/paradedb:v0.22.6-pg17
compose=(docker compose -p "$project" -f "$fixture/compose.yaml")
prepare=(python3 "$root/deploy/weknora/prepare_upgrade.py" --project "$project" --suffix "$suffix")
cleanup() {
    docker rm -f "$project-target" >/dev/null 2>&1 || true
    "${compose[@]}" down --volumes >/dev/null
    docker volume rm "$project"_postgres-"$suffix" "$project"_files-"$suffix" \
        "$project"_redis-"$suffix" >/dev/null 2>&1 || true
    rm -rf "$fixture"
}
trap cleanup EXIT

cat > "$fixture/compose.yaml" <<YAML
services:
  postgres:
    image: $old
    network_mode: none
    environment:
      POSTGRES_USER: weknora
      POSTGRES_PASSWORD: isolated-storage-drill
      POSTGRES_DB: weknora
    volumes: [postgres:/var/lib/postgresql/data]
  app:
    image: $old
    network_mode: none
    entrypoint: [sh, -ec, 'printf storage-fixture > /data/files/document.txt; exec sleep infinity']
    volumes: [files:/data/files]
  redis:
    image: $old
    network_mode: none
    entrypoint: [sh, -ec, 'printf redis-fixture > /data/appendonly.aof; exec sleep infinity']
    volumes: [redis:/data]
volumes:
  postgres:
  files:
  redis:
YAML

wait_postgres() {
    for _ in {1..90}; do
        if docker exec "$1" pg_isready -q -h 127.0.0.1 -U weknora -d weknora; then return; fi
        sleep 1
    done
    docker logs --tail 25 "$1" >&2
    return 1
}
sql() { docker exec -i "$1" psql -XqAt -v ON_ERROR_STOP=1 -U weknora -d "$2" -f -; }

"${compose[@]}" up -d --pull never
source_pg="$("${compose[@]}" ps -q postgres)"
wait_postgres "$source_pg"
sql "$source_pg" weknora <<'SQL'
CREATE EXTENSION IF NOT EXISTS pg_search;
CREATE EXTENSION IF NOT EXISTS vector;
CREATE TABLE articles (id bigint PRIMARY KEY, body text, embedding vector(3));
INSERT INTO articles VALUES (1, 'afternoon temple booking', '[1,0,0]'), (2, 'morning visit', '[0,1,0]');
CREATE INDEX articles_bm25 ON articles USING bm25 (id, body) WITH (key_field='id');
CREATE INDEX articles_vector ON articles USING hnsw (embedding vector_cosine_ops);
CREATE DATABASE "secondary knowledge" TEMPLATE template0;
CREATE DATABASE plain TEMPLATE template0;
SQL
printf 'CREATE EXTENSION vector;\n' | sql "$source_pg" 'secondary knowledge'
target_image="$("${prepare[@]}" | python3 -c 'import json,sys; p=json.load(sys.stdin); assert set(p["volumes"]) == {"postgres","redis","files"} and not p["prepared"]; print(p["postgres_image"])')"
if "${prepare[@]}" --prepare >"$fixture/unexpected" 2>"$fixture/refused"; then
    printf 'Preparation accepted a running source\n' >&2
    exit 1
fi
grep -q 'before cloning it' "$fixture/refused"
test -z "$(docker volume ls -q --filter "name=$project.*-$suffix")"

"${compose[@]}" stop
"${prepare[@]}" --prepare >"$fixture/receipt.json"
python3 - "$fixture/receipt.json" <<'PY'
import json
import sys

with open(sys.argv[1]) as source:
    receipt = json.load(source)
assert receipt['prepared']
assert receipt['databases']['weknora'] == {'pg_search': '0.25.11', 'vector': '0.8.4'}
assert receipt['databases']['secondary knowledge'] == {'vector': '0.8.4'}
assert receipt['databases']['plain'] == {}
print('PASS: cloned volumes, all installed extensions verified, missing extensions preserved')
PY
if "${prepare[@]}" --prepare >"$fixture/unexpected" 2>"$fixture/refused"; then
    printf 'Preparation reused existing clone names\n' >&2
    exit 1
fi
grep -q 'Destination volume already exists' "$fixture/refused"

docker run -d --name "$project-target" --network none --pull never \
    --mount "type=volume,source=${project}_postgres-$suffix,target=/var/lib/postgresql/data" \
    "$target_image" >/dev/null
wait_postgres "$project-target"
check_queries() {
    sql "$1" weknora <<'SQL'
SELECT id FROM articles WHERE body ||| 'afternoon' ORDER BY id;
SELECT id FROM articles ORDER BY embedding <=> '[1,0,0]'::vector LIMIT 1;
SQL
}
test "$(check_queries "$project-target")" = $'1\n1'
test "$(printf "SELECT version FROM paradedb.version_info();\n" | sql "$project-target" weknora)" = 0.25.11
test "$(docker run --rm --network none --pull never --entrypoint cat \
    --mount "type=volume,source=${project}_files-$suffix,target=/data,readonly" "$old" /data/document.txt)" = storage-fixture
test "$(docker run --rm --network none --pull never --entrypoint cat \
    --mount "type=volume,source=${project}_redis-$suffix,target=/data,readonly" "$old" /data/appendonly.aof)" = redis-fixture
"${compose[@]}" start postgres
wait_postgres "$source_pg"
test "$(check_queries "$source_pg")" = $'1\n1'
test "$(printf "SELECT extversion FROM pg_extension WHERE extname='pg_search';\n" | sql "$source_pg" weknora)" = 0.22.6
printf 'PASS: the clone survives restart with BM25/vector results and files intact, and the original still boots on 0.22.6\n'
