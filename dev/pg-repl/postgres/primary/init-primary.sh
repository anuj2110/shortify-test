#!/bin/sh
set -eu

REPL_USER="${REPLICATION_USER:-replica_user}"
REPL_PASSWORD="${REPLICATION_PASSWORD:-replica_password}"
REPL_SLOT="${REPLICATION_SLOT:-replica_slot}"

echo ">>> Configuring primary for replication..."

# Allow replication connections from anywhere in the docker network (tighten if you want)
cat >> "$PGDATA/pg_hba.conf" <<EOF
host    replication     ${REPL_USER}    0.0.0.0/0      md5
host    all             all            0.0.0.0/0      md5
EOF

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<EOSQL
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '${REPL_USER}') THEN
    CREATE ROLE ${REPL_USER} WITH REPLICATION LOGIN PASSWORD '${REPL_PASSWORD}';
  END IF;
END
\$\$;

GRANT USAGE ON SCHEMA public TO ${REPL_USER};
GRANT SELECT ON ALL TABLES IN SCHEMA public TO ${REPL_USER};
ALTER DEFAULT PRIVILEGES FOR ROLE ${POSTGRES_USER} IN SCHEMA public
  GRANT SELECT ON TABLES TO ${REPL_USER};

DO \$\$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_replication_slots WHERE slot_name = '${REPL_SLOT}') THEN
    PERFORM pg_create_physical_replication_slot('${REPL_SLOT}');
  END IF;
END
\$\$;
EOSQL

echo ">>> Primary init done."
