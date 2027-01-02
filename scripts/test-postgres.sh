# The Postgres of the tests, for the scripts that source this file. One container serves every checkout on the machine:
# it is started when it is not running and stays. Each run makes its own databases in it (test/testdb) and drops them.

# use_test_postgres exports where the Postgres is and what this run is called. With a name and options of Postgres it
# starts a container of its own instead, which the caller stops.
use_test_postgres() {
	local name="${1:-kam-test-pg}"
	[ $# -eq 0 ] || shift
	# Nothing here has to outlive a crash, so it does not wait for the disk.
	[ "$(docker container inspect -f '{{.State.Running}}' "$name" 2>/dev/null)" = true ] ||
		docker start "$name" >/dev/null 2>&1 ||
		docker run -d --name "$name" -e POSTGRES_PASSWORD=x -p 127.0.0.1::5432 --shm-size 256m postgres:16 \
			-c max_connections=1000 -c fsync=off -c synchronous_commit=off -c full_page_writes=off "$@" >/dev/null ||
		# Another run may have made it at the same moment.
		docker container inspect "$name" >/dev/null || return 1
	local ready=
	for _ in $(seq 60); do
		docker exec "$name" psql -h 127.0.0.1 -U postgres -c 'select 1' >/dev/null 2>&1 && ready=1 && break
		sleep 0.5
	done
	[ -n "$ready" ] || { echo "The Postgres of the tests, the container $name, does not answer. Look at docker logs $name, or remove it with docker rm -fv $name." >&2; return 1; }
	# Docker picks a free port, because Windows reserves ranges of them that change with every start.
	local port
	port=$(docker port "$name" 5432/tcp | head -1 | sed 's/.*://')
	export KAM_TEST_DATABASE_URL="postgres://postgres:x@127.0.0.1:$port/postgres"
	export KAM_TEST_PG_CONTAINER="$name"
	KAM_TEST_RUN="$(date +%s)_$$"
	export KAM_TEST_RUN
	remove_old_test_databases
}

# remove_old_test_databases removes what killed runs left more than a day ago and the templates that no run used for a
# day, and never a database someone is connected to. It leaves them for the next run while a template is being copied.
remove_old_test_databases() {
	docker exec -i "$KAM_TEST_PG_CONTAINER" psql -U postgres -qAt >/dev/null <<'SQL'
SELECT pg_try_advisory_lock(15409, 2) AS free \gset
\if :free
SELECT format('DROP DATABASE IF EXISTS %I', datname) FROM (
  SELECT d.datname, CASE WHEN d.datname ~ '^run_[0-9]+_' THEN split_part(d.datname, '_', 2)::bigint
    ELSE coalesce(shobj_description(d.oid, 'pg_database')::bigint, 0) END AS used
  FROM pg_database d WHERE d.datname ~ '^(run_[0-9]+|template_[0-9a-f]{16}(_unfinished)?)'
) test WHERE used < extract(epoch FROM now()) - 86400
  AND NOT EXISTS (SELECT FROM pg_stat_activity a WHERE a.datname = test.datname) \gexec
\endif
SQL
}

# drop_run_databases removes what this run left, also when its tests were stopped.
drop_run_databases() {
	docker exec -i "$KAM_TEST_PG_CONTAINER" psql -U postgres -qAt >/dev/null <<SQL
SET client_min_messages = warning;
SELECT format('DROP DATABASE IF EXISTS %I WITH (FORCE)', datname) FROM pg_database
WHERE starts_with(datname, 'run_${KAM_TEST_RUN}_') \gexec
SQL
}
