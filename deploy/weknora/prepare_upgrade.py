#!/usr/bin/env python3
"""Prepare stopped WeKnora stores for v0.9.1 without switching the running stack."""
import argparse
from contextlib import ExitStack
import json
import os
from pathlib import Path
import re
import subprocess
import time


STORES = {
    'postgres': ('postgres', '/var/lib/postgresql/data'),
    'redis': ('redis', '/data'),
    'files': ('app', '/data/files'),
    'neo4j': ('neo4j', '/data'),
}
EXTENSIONS = {'pg_search': '0.25.11', 'vector': '0.8.4'}
EXTENSION_VERSIONS = """SELECT coalesce(json_object_agg(extname, extversion), '{}'::json)
                         FROM pg_extension WHERE extname IN ('pg_search', 'vector');"""


def docker(*args, **kwargs):
    return subprocess.check_output(['docker', *args], universal_newlines=True, **kwargs).strip()


def upgrade_extensions(container, user, database):
    for _ in range(90):
        ready = subprocess.run(
            ['docker', 'exec', container, 'pg_isready', '-q', '-h', '127.0.0.1', '-U', user, '-d', database],
            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=5,
        )
        if ready.returncode == 0:
            break
        time.sleep(1)
    else:
        raise RuntimeError('The isolated ParadeDB container did not become ready')

    def psql(db, sql):
        return docker('exec', '-i', '-e', 'PGDATABASE=' + db, container,
                      'psql', '-XqAt', '-v', 'ON_ERROR_STOP=1', '-U', user, '-f', '-',
                      input=sql, timeout=600)

    databases = json.loads(psql(database, 'SELECT json_agg(datname ORDER BY datname) FROM pg_database WHERE datallowconn;'))
    verified = {}
    for db in databases:
        before = json.loads(psql(db, EXTENSION_VERSIONS))
        expected = {name: EXTENSIONS[name] for name in before}
        updates = [f"ALTER EXTENSION {name} UPDATE TO '{version}';"
                   for name, version in expected.items() if before[name] != version]
        if updates:
            psql(db, 'BEGIN;\n' + '\n'.join(updates) + '\nCOMMIT;\n')
        if json.loads(psql(db, EXTENSION_VERSIONS)) != expected:
            raise RuntimeError(f'Extension versions could not be verified in database {db!r}')
        if 'pg_search' in expected and psql(db, 'SELECT version FROM paradedb.version_info();') != expected['pg_search']:
            raise RuntimeError(f'ParadeDB binary and catalog versions differ in database {db!r}')
        verified[db] = expected
    return verified


def prepare(project, suffix, copy):
    ids = docker('ps', '-aq', '--filter', f'label=com.docker.compose.project={project}').split()
    inspected = json.loads(docker('inspect', '--type', 'container', *ids)) if ids else []
    volumes = set(docker('volume', 'ls', '-q').split())
    mapping = {}
    for store, (service, destination) in STORES.items():
        matches = [item for item in inspected if item['Config']['Labels'].get('com.docker.compose.service') == service]
        default = f'{project}_{store}'
        if not matches and store == 'neo4j':
            if default not in volumes:
                continue
            source = default
        else:
            if len(matches) != 1:
                raise RuntimeError(f'Expected one {service} container in Compose project {project}')
            mounts = [mount for mount in matches[0]['Mounts'] if mount['Destination'] == destination]
            if len(mounts) != 1 or mounts[0]['Type'] != 'volume':
                raise RuntimeError(f'Expected a named {service} volume at {destination}')
            source = mounts[0]['Name']
        mapping[store] = {'from': source, 'to': f'{default}-{suffix}'}

    compose = Path(__file__).with_name('compose.yaml').read_text()
    pins = re.findall(r'^    image: (paradedb/paradedb@sha256:[a-f0-9]{64})$', compose, re.MULTILINE)
    if len(pins) != 1:
        raise RuntimeError('Expected a pinned ParadeDB image in the candidate Compose file')
    report = {'project': project, 'volume_suffix': '-' + suffix, 'postgres_image': pins[0],
              'volumes': mapping, 'prepared': False}
    if not copy:
        return report

    for copy_spec in mapping.values():
        if copy_spec['to'] in volumes:
            raise RuntimeError(f"Destination volume already exists: {copy_spec['to']}")
        if docker('ps', '-q', '--filter', f"volume={copy_spec['from']}"):
            raise RuntimeError(f"Stop every container using {copy_spec['from']} before cloning it")

    postgres = next(item for item in inspected if item['Config']['Labels'].get('com.docker.compose.service') == 'postgres')
    env = dict(entry.split('=', 1) for entry in postgres['Config']['Env'])
    user, database = env['POSTGRES_USER'], env['POSTGRES_DB']
    docker('image', 'inspect', pins[0], '--format', '{{.Id}}')
    worker = ['run', '--rm', '--network', 'none', '--pull', 'never', '--user', '0:0', '--entrypoint', 'sh']
    sources = [arg for store, row in mapping.items() for arg in
               ('--mount', f"type=volume,source={row['from']},target=/source/{store},readonly")]
    space = docker(
        *worker, *sources, postgres['Image'], '-ec',
        'test "$(cat /source/postgres/PG_VERSION)" = 17; du -sk /source/*; df -Pk /source/postgres',
    ).splitlines()
    used = sum(int(line.split()[0]) for line in space[:-2])
    free = int(space[-1].split()[3])
    if free - used < 3 * 1024**2:
        raise RuntimeError('Volume copies would leave less than 3 GiB for release and rollback')

    with ExitStack() as failed:
        for store, row in mapping.items():
            docker('volume', 'create', '--label', f'com.docker.compose.project={project}',
                   '--label', f'com.docker.compose.volume={store}', row['to'])
            failed.callback(docker, 'volume', 'rm', row['to'])
            docker(*worker, '--mount', f"type=volume,source={row['from']},target=/old,readonly",
                   '--mount', f"type=volume,source={row['to']},target=/new", postgres['Image'], '-ec',
                   'test -z "$(ls -A /new)"; cp -a /old/. /new/; '
                   'chown --reference=/old /new; chmod --reference=/old /new')

        probe_env = dict(os.environ, POSTGRES_USER=user, POSTGRES_DB=database,
                         POSTGRES_PASSWORD=env.get('POSTGRES_PASSWORD', ''),
                         PGPASSWORD=env.get('POSTGRES_PASSWORD', ''))
        probe = docker('run', '-d', '--network', 'none', '--pull', 'never', '--shm-size', '256m',
                       '-e', 'POSTGRES_USER', '-e', 'POSTGRES_DB', '-e', 'POSTGRES_PASSWORD', '-e', 'PGPASSWORD',
                       '--mount', f"type=volume,source={mapping['postgres']['to']},target=/var/lib/postgresql/data",
                       pins[0], env=probe_env)
        with ExitStack() as temporary:
            temporary.callback(docker, 'rm', '-f', probe)
            report['databases'] = upgrade_extensions(probe, user, database)
            docker('stop', '-t', '60', probe)

        failed.pop_all()
    report['prepared'] = True
    return report


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--project', default='askxuan-knowledge')
    parser.add_argument('--suffix', required=True, help='New volume suffix such as v091-20261207')
    parser.add_argument('--prepare', action='store_true', help='Copy stopped stores and migrate the PostgreSQL copy')
    args = parser.parse_args()
    if not re.fullmatch(r'[a-z0-9][a-z0-9_-]*', args.project) or not re.fullmatch(r'v091-[a-z0-9][a-z0-9-]*', args.suffix):
        parser.error('Use a Compose project name and a new v091-* suffix')
    try:
        print(json.dumps(prepare(args.project, args.suffix, args.prepare), indent=2))
    except (RuntimeError, subprocess.SubprocessError) as error:
        parser.exit(1, str(error) + '\n')
