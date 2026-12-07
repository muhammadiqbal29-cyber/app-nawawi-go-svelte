#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
BACKUP_ROOT="${BACKUP_ROOT:-$HOME/siakad-backups}"
GDRIVE_DIR="$BACKUP_ROOT/gdrive"

export PATH="$HOME/.local/go/bin:$PATH"

CMD="${1:-list}"
case "$CMD" in
  list)
    (cd "$REPO_ROOT/backend" && go run ./cmd/gdrive-sync list)
    ;;
  pull)
    (cd "$REPO_ROOT/backend" && go run ./cmd/gdrive-sync pull-latest --out "$GDRIVE_DIR")
    ;;
  restore)
    OUT="$(cd "$REPO_ROOT/backend" && go run ./cmd/gdrive-sync pull-latest --out "$GDRIVE_DIR")"
    echo "$OUT"
    GZ_PATH="$(echo "$OUT" | awk -F= '/^GZ_PATH=/{print $2}')"
    RESTORE_AUTO_START=1 "$SCRIPT_DIR/restore_local_mariadb.sh" "$GZ_PATH"
    ;;
  *)
    echo "Usage: $0 {list|pull|restore}" >&2
    exit 2
    ;;
esac
