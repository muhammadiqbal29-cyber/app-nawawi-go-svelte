#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKUP_ROOT="${BACKUP_ROOT:-$HOME/siakad-backups}"
SNAPSHOT_DIR="$BACKUP_ROOT/snapshots"
STATE_DIR="$BACKUP_ROOT/state"
LOG_DIR="$BACKUP_ROOT/logs"
LOCK_FILE="${HOME}/.cache/siakad-pull-backup.lock"

VPS_SSH_TARGET="${VPS_SSH_TARGET:-iqbalmahad4039@210.79.190.11}"
VPS_ENV_PATH="${VPS_ENV_PATH:-/var/www/siakad-nawawi-be-fe-terbaru/.env}"
KEEP_SNAPSHOTS="${KEEP_SNAPSHOTS:-30}"

FORCE=0
if [[ "${1:-}" == "--force" ]]; then
  FORCE=1
fi

mkdir -p "$SNAPSHOT_DIR" "$STATE_DIR" "$LOG_DIR" "$(dirname "$LOCK_FILE")"
LOG_FILE="$LOG_DIR/pull-backup.log"
WATERMARK_FILE="$STATE_DIR/last_quran_watermark.txt"
RESTORED_FILE="$STATE_DIR/last_restored_snapshot.txt"

log() {
  local line
  line="[$(date '+%Y-%m-%d %H:%M:%S %z')] $*"
  echo "$line"
  echo "$line" >> "$LOG_FILE"
  if [[ -f "$LOG_FILE" ]] && [[ "$(wc -l < "$LOG_FILE")" -gt 2000 ]]; then
    tail -n 1000 "$LOG_FILE" > "${LOG_FILE}.tmp" && mv "${LOG_FILE}.tmp" "$LOG_FILE"
  fi
}

exec 9>"$LOCK_FILE"
if ! flock -n 9; then
  log "[SKIP] Proses pull backup lain masih berjalan."
  exit 0
fi

SSH_OPTS=(
  -o BatchMode=yes
  -o ConnectTimeout=6
  -o ServerAliveInterval=5
  -o ServerAliveCountMax=2
  -T
)

WATERMARK_SQL="SELECT CONCAT_WS('|',
  GREATEST(
    COALESCE((SELECT MAX(updated_at) FROM nilai_tahfizs), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tahfiz_details), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tahfiz_v2), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tahfiz_detail_v2), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tahfiz_sambung_ayat_v2), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tasmis), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tasmi_details), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tasmi_v2), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tasmi_detail_v2), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tahsins), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tahsin_details), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tahsin_v2), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM nilai_tahsin_detail_v2), '1970-01-01 00:00:00'),
    COALESCE((SELECT MAX(updated_at) FROM setoran_tahfiz_harians), '1970-01-01 00:00:00')
  ),
  (SELECT COUNT(*) FROM nilai_tahfizs)
  + (SELECT COUNT(*) FROM nilai_tahfiz_details)
  + (SELECT COUNT(*) FROM nilai_tahfiz_v2)
  + (SELECT COUNT(*) FROM nilai_tahfiz_detail_v2)
  + (SELECT COUNT(*) FROM nilai_tahfiz_sambung_ayat_v2)
  + (SELECT COUNT(*) FROM nilai_tasmis)
  + (SELECT COUNT(*) FROM nilai_tasmi_details)
  + (SELECT COUNT(*) FROM nilai_tasmi_v2)
  + (SELECT COUNT(*) FROM nilai_tasmi_detail_v2)
  + (SELECT COUNT(*) FROM nilai_tahsins)
  + (SELECT COUNT(*) FROM nilai_tahsin_details)
  + (SELECT COUNT(*) FROM nilai_tahsin_v2)
  + (SELECT COUNT(*) FROM nilai_tahsin_detail_v2)
  + (SELECT COUNT(*) FROM setoran_tahfiz_harians)
);"

REMOTE_WM=""
if ! REMOTE_WM="$(ssh "${SSH_OPTS[@]}" "$VPS_SSH_TARGET" "bash -s" <<EOF 2>/dev/null
set -euo pipefail
set -a
source "$VPS_ENV_PATH"
set +a
MYSQL_PWD="\$DB_PASS" mysql -h "\$DB_HOST" -P "\${DB_PORT:-3306}" -u "\$DB_USER" -D "\$DB_NAME" -N -e "$(echo "$WATERMARK_SQL" | tr '\n' ' ')"
EOF
)"; then
  log "[OFFLINE] VPS tidak terjangkau atau SSH gagal; lewati siklus ini tanpa error."
  exit 0
fi

REMOTE_WM="$(echo "$REMOTE_WM" | tail -n 1 | tr -d '\r\n')"
if [[ -z "$REMOTE_WM" || "$REMOTE_WM" != *"|"* ]]; then
  log "[WARN] Watermark tidak valid dari VPS ('$REMOTE_WM'); lewati."
  exit 0
fi

LOCAL_WM=""
if [[ -f "$WATERMARK_FILE" ]]; then
  LOCAL_WM="$(cat "$WATERMARK_FILE" 2>/dev/null || true)"
fi

try_restore_latest() {
  local gz_path="$1"
  local msg
  if msg="$("$SCRIPT_DIR/restore_local_mariadb.sh" "$gz_path" 2>&1)"; then
    basename "$gz_path" > "$RESTORED_FILE"
    log "[RESTORE] $msg"
  else
    log "[RESTORE-WARN] $msg"
  fi
}

if [[ "$FORCE" -eq 0 && "$REMOTE_WM" == "$LOCAL_WM" ]]; then
  log "[SKIP] Tidak ada aktivitas input baru Tahfiz/Tasmi/Tahsin (watermark=$REMOTE_WM)."
  if [[ -L "$BACKUP_ROOT/latest.sql.gz" || -f "$BACKUP_ROOT/latest.sql.gz" ]]; then
    latest_target="$(readlink -f "$BACKUP_ROOT/latest.sql.gz" 2>/dev/null || true)"
    last_restored="$(cat "$RESTORED_FILE" 2>/dev/null || true)"
    if [[ -n "$latest_target" && -f "$latest_target" && "$(basename "$latest_target")" != "$last_restored" ]]; then
      try_restore_latest "$latest_target"
    fi
  fi
  exit 0
fi

TS="$(date '+%Y%m%d_%H%M%S')"
OUT_FILE="$SNAPSHOT_DIR/siakad_${TS}.sql.gz"
TMP_FILE="${OUT_FILE}.tmp"
trap 'rm -f "$TMP_FILE"' EXIT

log "[PULL] Perubahan nilai Tahfiz/Tasmi/Tahsin terdeteksi ($LOCAL_WM -> $REMOTE_WM). Menarik snapshot..."

if ! ssh "${SSH_OPTS[@]}" "$VPS_SSH_TARGET" "bash -s" <<EOF > "$TMP_FILE"
set -euo pipefail
set -a
source "$VPS_ENV_PATH"
set +a
MYSQL_PWD="\$DB_PASS" mysqldump -h "\$DB_HOST" -P "\${DB_PORT:-3306}" -u "\$DB_USER" \
  --single-transaction --quick --no-tablespaces --set-gtid-purged=OFF "\$DB_NAME" | gzip -9
EOF
then
  rm -f "$TMP_FILE"
  log "[WARN] Gagal streaming mysqldump dari VPS; akan dicoba lagi pada siklus berikutnya."
  exit 0
fi

if [[ ! -s "$TMP_FILE" ]] || ! gzip -t "$TMP_FILE" 2>/dev/null; then
  rm -f "$TMP_FILE"
  log "[ERROR] Snapshot terkompresi tidak valid atau kosong."
  exit 1
fi

mv "$TMP_FILE" "$OUT_FILE"
ln -sfn "$OUT_FILE" "$BACKUP_ROOT/latest.sql.gz"
printf "%s\n" "$REMOTE_WM" > "$WATERMARK_FILE"

BYTES="$(wc -c < "$OUT_FILE")"
log "[OK] Snapshot tersimpan: $OUT_FILE ($BYTES bytes, watermark=$REMOTE_WM)"

# Rotasi snapshot agar penyimpanan laptop tetap hemat
mapfile -t ALL_SNAPS < <(ls -1t "$SNAPSHOT_DIR"/siakad_*.sql.gz 2>/dev/null || true)
if [[ "${#ALL_SNAPS[@]}" -gt "$KEEP_SNAPSHOTS" ]]; then
  for old_file in "${ALL_SNAPS[@]:$KEEP_SNAPSHOTS}"; do
    rm -f "$old_file"
  done
  log "[ROTATE] Menghapus $((${#ALL_SNAPS[@]} - KEEP_SNAPSHOTS)) snapshot lama (simpan $KEEP_SNAPSHOTS terbaru)."
fi

try_restore_latest "$OUT_FILE"
