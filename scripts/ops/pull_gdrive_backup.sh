#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/backup_common.sh"

REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
BACKUP_ROOT="${BACKUP_ROOT:-$HOME/siakad-backups}"
GDRIVE_DIR="$BACKUP_ROOT/gdrive"
KEEP_GDRIVE_FILES="${KEEP_GDRIVE_FILES:-20}"

export PATH="$HOME/.local/go/bin:$PATH"

CMD="${1:-list}"
case "$CMD" in
  list)
    (cd "$REPO_ROOT/backend" && go run ./cmd/gdrive-sync list)
    ;;
  pull)
    (cd "$REPO_ROOT/backend" && go run ./cmd/gdrive-sync pull-latest --out "$GDRIVE_DIR")
    rotate_keep_latest "$GDRIVE_DIR" "siakad_backup_*.sql.gz.enc" "$KEEP_GDRIVE_FILES" >/dev/null
    ;;
  restore)
    OUT="$(cd "$REPO_ROOT/backend" && go run ./cmd/gdrive-sync pull-latest --out "$GDRIVE_DIR")"
    echo "$OUT"
    rotate_keep_latest "$GDRIVE_DIR" "siakad_backup_*.sql.gz.enc" "$KEEP_GDRIVE_FILES" >/dev/null
    GZ_PATH="$(echo "$OUT" | awk -F= '/^GZ_PATH=/{print $2}')"
    RESTORE_AUTO_START=1 "$SCRIPT_DIR/restore_local_mariadb.sh" "$GZ_PATH"
    ;;
  *)
    echo "Usage: $0 {list|pull|restore}" >&2
    exit 2
    ;;
esac
