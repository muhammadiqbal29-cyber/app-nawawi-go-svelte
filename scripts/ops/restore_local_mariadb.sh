#!/usr/bin/env bash
set -euo pipefail

BACKUP_ROOT="${BACKUP_ROOT:-$HOME/siakad-backups}"
GZ_FILE="${1:-$BACKUP_ROOT/latest.sql.gz}"
MYSQL_CONTAINER="${MYSQL_CONTAINER:-siakad_mysql}"
MYSQL_USER="${LOCAL_DB_USER:-root}"
MYSQL_PASS="${LOCAL_DB_PASS:-password}"
MYSQL_DB="${LOCAL_DB_NAME:-siakad}"
START_IF_STOPPED="${RESTORE_AUTO_START:-0}"

if [[ ! -f "$GZ_FILE" ]]; then
  echo "ERROR: File backup tidak ditemukan: $GZ_FILE" >&2
  exit 1
fi

if ! gzip -t "$GZ_FILE" 2>/dev/null; then
  echo "ERROR: File gzip korup atau tidak lengkap: $GZ_FILE" >&2
  exit 1
fi

RUNNING="$(docker inspect -f '{{.State.Running}}' "$MYSQL_CONTAINER" 2>/dev/null || echo "missing")"
if [[ "$RUNNING" == "missing" ]]; then
  echo "ERROR: Container Docker '$MYSQL_CONTAINER' tidak ditemukan." >&2
  exit 1
fi

if [[ "$RUNNING" != "true" ]]; then
  if [[ "$START_IF_STOPPED" == "1" ]]; then
    docker start "$MYSQL_CONTAINER" >/dev/null
    for _ in $(seq 1 20); do
      if docker exec "$MYSQL_CONTAINER" mariadb-admin -u"$MYSQL_USER" -p"$MYSQL_PASS" ping --silent >/dev/null 2>&1; then
        RUNNING="true"
        break
      fi
      sleep 1
    done
  fi
fi

if [[ "$RUNNING" != "true" ]]; then
  echo "WARN: Container '$MYSQL_CONTAINER' sedang tidak berjalan; restore ditunda." >&2
  exit 2
fi

{
  printf "DROP DATABASE IF EXISTS \`%s\`;\n" "$MYSQL_DB"
  printf "CREATE DATABASE \`%s\` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;\n" "$MYSQL_DB"
  printf "USE \`%s\`;\n" "$MYSQL_DB"
  printf "SET FOREIGN_KEY_CHECKS=0;\n"
  gzip -dc "$GZ_FILE" | sed -E \
    -e 's/utf8mb4_0900_ai_ci/utf8mb4_unicode_ci/g' \
    -e 's/utf8mb4_uca1400_ai_ci/utf8mb4_unicode_ci/g' \
    -e "s/'&\{([0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2})[^}]*\}'/'\1'/g"
  printf "\nSET FOREIGN_KEY_CHECKS=1;\n"
} | docker exec -i "$MYSQL_CONTAINER" mariadb -u"$MYSQL_USER" -p"$MYSQL_PASS"

TABLE_COUNT="$(docker exec "$MYSQL_CONTAINER" mariadb -u"$MYSQL_USER" -p"$MYSQL_PASS" -N -e "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = '${MYSQL_DB}';")"
echo "OK: Restore selesai ke ${MYSQL_CONTAINER}:${MYSQL_DB} (${TABLE_COUNT} tabel) dari $(basename "$GZ_FILE")"
