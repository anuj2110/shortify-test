#!/bin/sh
set -eu

PGDATA="${PGDATA:-/var/lib/postgresql/data}"

# If we're root, fix ownership+permissions, then re-run as postgres
if [ "$(id -u)" = "0" ]; then
  mkdir -p "$PGDATA"
  chown -R postgres:postgres "$PGDATA"
  chmod 0700 "$PGDATA"
  exec su-exec postgres sh "$0"
fi

PRIMARY_HOST="${PRIMARY_HOST:-primary}"
PRIMARY_PORT="${PRIMARY_PORT:-5432}"
REPL_USER="${REPLICATION_USER:-replica_user}"
REPL_PASSWORD="${REPLICATION_PASSWORD:-replica_password}"
REPL_SLOT="${REPLICATION_SLOT:-replica_slot}"

echo ">>> Starting replica bootstrap..."

# If already initialized (volume reused), just start postgres
if [ -s "$PGDATA/PG_VERSION" ]; then
  echo ">>> PGDATA already initialized; fixing perms and starting postgres."
  chmod 0700 "$PGDATA" || true
  exec postgres -c hot_standby=on
fi

echo ">>> Waiting for primary..."
export PGPASSWORD="$REPL_PASSWORD"
until pg_isready -h "$PRIMARY_HOST" -p "$PRIMARY_PORT" -U "$REPL_USER" >/dev/null 2>&1; do
  sleep 1
done

echo ">>> Cloning primary via pg_basebackup..."
rm -rf "$PGDATA"/*
pg_basebackup \
  -h "$PRIMARY_HOST" -p "$PRIMARY_PORT" \
  -U "$REPL_USER" \
  -D "$PGDATA" \
  -Fp -Xs -P \
  -R \
  --slot="$REPL_SLOT"

# Enforce strict perms after cloning
chmod 0700 "$PGDATA"

# Identify replica in pg_stat_replication
echo "primary_conninfo = 'host=$PRIMARY_HOST port=$PRIMARY_PORT user=$REPL_USER application_name=replica password=$REPL_PASSWORD'" >> "$PGDATA/postgresql.auto.conf"

echo ">>> Bootstrap done; starting replica."
exec postgres -c hot_standby=on
