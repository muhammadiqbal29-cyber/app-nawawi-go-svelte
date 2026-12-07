#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
BACKUP_ROOT="${BACKUP_ROOT:-$HOME/siakad-backups}"
STATE_DIR="$BACKUP_ROOT/state"
PID_DIR="$BACKUP_ROOT/pids"
LOG_DIR="$BACKUP_ROOT/logs"
FAILOVER_ENV="$BACKUP_ROOT/failover.env"

VPS_SSH_TARGET="${VPS_SSH_TARGET:-iqbalmahad4039@210.79.190.11}"
VPS_ENV_PATH="${VPS_ENV_PATH:-/var/www/siakad-nawawi-be-fe-terbaru/.env}"

CLOUDFLARED_BIN="${CLOUDFLARED_BIN:-$HOME/.local/bin/cloudflared}"
TUNNEL_NAME="${TUNNEL_NAME:-siakad-laptop-standby}"
CF_DIR="$HOME/.cloudflared"
CF_CRED="$CF_DIR/${TUNNEL_NAME}.json"
CF_CONFIG="$CF_DIR/config-siakad-failover.yml"

mkdir -p "$STATE_DIR" "$PID_DIR" "$LOG_DIR" "$CF_DIR"

prepare_env() {
  local tmp_env="${FAILOVER_ENV}.tmp"
  if ssh -o BatchMode=yes -o ConnectTimeout=5 "$VPS_SSH_TARGET" "test -r '$VPS_ENV_PATH'" 2>/dev/null; then
    ssh -o BatchMode=yes -o ConnectTimeout=5 "$VPS_SSH_TARGET" "cat '$VPS_ENV_PATH'" \
      | grep -vE '^(APP_ENV|PORT|ALLOWED_ORIGIN|FRONTEND_URL|DB_USER|DB_PASS|DB_HOST|DB_PORT|DB_NAME|REDIS_URL)=' \
      > "$tmp_env" || true
  elif [[ -f "$REPO_ROOT/.env" ]]; then
    grep -vE '^(MYSQL_ROOT_PASSWORD|MYSQL_DATABASE|APP_ENV|PORT|ALLOWED_ORIGIN|FRONTEND_URL|DB_USER|DB_PASS|DB_HOST|DB_PORT|DB_NAME|REDIS_URL)=' "$REPO_ROOT/.env" > "$tmp_env" || true
  else
    : > "$tmp_env"
  fi

  cat >> "$tmp_env" <<'EOF'
APP_ENV=production
PORT=8080
ALLOWED_ORIGIN=https://web.islamimamnawawi.sch.id
FRONTEND_URL=https://web.islamimamnawawi.sch.id
DB_USER=root
DB_PASS=password
DB_HOST=127.0.0.1
DB_PORT=3307
DB_NAME=siakad
REDIS_URL=redis://127.0.0.1:6379
EOF

  chmod 600 "$tmp_env"
  mv "$tmp_env" "$FAILOVER_ENV"
  echo "OK: Failover env tersimpan aman di $FAILOVER_ENV (mode 600)"
}

prepare_tunnel() {
  if [[ ! -x "$CLOUDFLARED_BIN" ]]; then
    echo "WARN: cloudflared tidak ditemukan di $CLOUDFLARED_BIN" >&2
    return 1
  fi

  if [[ ! -f "$CF_CRED" ]]; then
    if "$CLOUDFLARED_BIN" tunnel info "$TUNNEL_NAME" >/dev/null 2>&1; then
      local tid
      tid="$("$CLOUDFLARED_BIN" tunnel list 2>/dev/null | awk -v n="$TUNNEL_NAME" '$2 == n {print $1; exit}')"
      if [[ -n "$tid" && -f "$CF_DIR/${tid}.json" ]]; then
        ln -sfn "$CF_DIR/${tid}.json" "$CF_CRED"
      else
        echo "ERROR: Tunnel '$TUNNEL_NAME' sudah ada di akun Cloudflare tanpa kredensial lokal; hapus atau ganti TUNNEL_NAME." >&2
        return 1
      fi
    else
      "$CLOUDFLARED_BIN" tunnel create --credentials-file "$CF_CRED" "$TUNNEL_NAME"
      chmod 600 "$CF_CRED"
    fi
  fi

  cat > "$CF_CONFIG" <<EOF
tunnel: $TUNNEL_NAME
credentials-file: $CF_CRED

ingress:
  - hostname: web.islamimamnawawi.sch.id
    service: http://127.0.0.1:3000
  - hostname: api.islamimamnawawi.sch.id
    service: http://127.0.0.1:8080
  - service: http_status:404
EOF
  chmod 600 "$CF_CONFIG"
  echo "OK: Konfigurasi cloudflared siap di $CF_CONFIG (DNS produksi TIDAK diubah sampai Anda menjalankan 'start --switch-dns')"
}

build_apps() {
  echo "Building backend failover binary..."
  export PATH="$HOME/.local/go/bin:$PATH"
  (cd "$REPO_ROOT/backend" && go build -o "$BACKUP_ROOT/siakad-backend-failover" .)
  echo "Building frontend production bundle (VITE_API_URL=https://api.islamimamnawawi.sch.id)..."
  (cd "$REPO_ROOT/frontend" && npx vite build --mode production)
  echo "OK: Build backend + frontend selesai."
}

start_failover() {
  local switch_dns=0
  if [[ "${1:-}" == "--switch-dns" ]]; then
    switch_dns=1
  fi

  if [[ ! -f "$FAILOVER_ENV" ]]; then
    prepare_env
  fi
  if [[ ! -x "$BACKUP_ROOT/siakad-backend-failover" || ! -f "$REPO_ROOT/frontend/build/index.js" ]]; then
    build_apps
  fi
  if [[ ! -f "$CF_CONFIG" || ! -f "$CF_CRED" ]]; then
    prepare_tunnel
  fi

  docker start siakad_mysql >/dev/null 2>&1 || true
  docker start redis-siakad >/dev/null 2>&1 || true
  for _ in $(seq 1 20); do
    if docker exec siakad_mysql mariadb-admin -uroot -ppassword ping --silent >/dev/null 2>&1; then
      break
    fi
    sleep 1
  done

  stop_proc "backend"
  stop_proc "frontend"
  stop_proc "cloudflared"

  (
    set -a
    source "$FAILOVER_ENV"
    set +a
    cd "$REPO_ROOT/backend"
    nohup "$BACKUP_ROOT/siakad-backend-failover" > "$LOG_DIR/failover-backend.log" 2>&1 &
    echo $! > "$PID_DIR/backend.pid"
  )

  (
    cd "$REPO_ROOT/frontend"
    PORT=3000 NODE_ENV=production ORIGIN=https://web.islamimamnawawi.sch.id \
      nohup node build/index.js > "$LOG_DIR/failover-frontend.log" 2>&1 &
    echo $! > "$PID_DIR/frontend.pid"
  )

  sleep 2
  curl -fsS -o /dev/null http://127.0.0.1:8080/api/system/status || {
    echo "ERROR: Backend gagal merespons di http://127.0.0.1:8080/api/system/status (cek $LOG_DIR/failover-backend.log)" >&2
    exit 1
  }
  curl -fsS -o /dev/null http://127.0.0.1:3000/login || {
    echo "ERROR: Frontend gagal merespons di http://127.0.0.1:3000/login (cek $LOG_DIR/failover-frontend.log)" >&2
    exit 1
  }

  if [[ "$switch_dns" -eq 1 ]]; then
    "$CLOUDFLARED_BIN" tunnel route dns -f "$TUNNEL_NAME" web.islamimamnawawi.sch.id
    "$CLOUDFLARED_BIN" tunnel route dns -f "$TUNNEL_NAME" api.islamimamnawawi.sch.id
  fi

  nohup "$CLOUDFLARED_BIN" tunnel --config "$CF_CONFIG" run > "$LOG_DIR/failover-cloudflared.log" 2>&1 &
  echo $! > "$PID_DIR/cloudflared.pid"

  echo "OK: Mode failover laptop AKTIF!"
  echo "    Backend  : http://127.0.0.1:8080 (PID $(cat "$PID_DIR/backend.pid"))"
  echo "    Frontend : http://127.0.0.1:3000 (PID $(cat "$PID_DIR/frontend.pid"))"
  echo "    Tunnel   : PID $(cat "$PID_DIR/cloudflared.pid") (switch_dns=$switch_dns)"
}

stop_proc() {
  local name="$1"
  local pf="$PID_DIR/${name}.pid"
  if [[ -f "$pf" ]]; then
    local pid
    pid="$(cat "$pf" 2>/dev/null || true)"
    if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
      kill "$pid" 2>/dev/null || true
      sleep 1
      kill -9 "$pid" 2>/dev/null || true
    fi
    rm -f "$pf"
  fi
}

show_status() {
  echo "=== SIAKAD Laptop Standby Status ==="
  if [[ -L "$BACKUP_ROOT/latest.sql.gz" ]]; then
    echo "Latest snapshot : $(readlink -f "$BACKUP_ROOT/latest.sql.gz")"
  else
    echo "Latest snapshot : (belum ada)"
  fi
  echo "Watermark lokal : $(cat "$STATE_DIR/last_quran_watermark.txt" 2>/dev/null || echo '-')"
  echo "Last restored   : $(cat "$STATE_DIR/last_restored_snapshot.txt" 2>/dev/null || echo '-')"
  echo "siakad_mysql    : $(docker inspect -f '{{.State.Status}}' siakad_mysql 2>/dev/null || echo 'not-found')"
  docker exec siakad_mysql mariadb -uroot -ppassword -N -e "SELECT CONCAT('tables=', COUNT(*)) FROM information_schema.TABLES WHERE TABLE_SCHEMA='siakad';" 2>/dev/null || true
  for p in backend frontend cloudflared; do
    if [[ -f "$PID_DIR/${p}.pid" ]] && kill -0 "$(cat "$PID_DIR/${p}.pid" 2>/dev/null || echo 0)" 2>/dev/null; then
      echo "Process $p : RUNNING (PID $(cat "$PID_DIR/${p}.pid"))"
    else
      echo "Process $p : STOPPED"
    fi
  done
  if [[ -f "$CF_DIR/cert.pem" ]]; then
    python3 "$SCRIPT_DIR/cloudflare_dns.py" status 2>/dev/null || echo "DNS Cloudflare  : (gagal cek / offline)"
  fi
}

get_standby_tunnel_uuid() {
  if [[ -f "$CF_CRED" ]]; then
    python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["TunnelID"])' "$CF_CRED" 2>/dev/null || true
  fi
}

dns_status() {
  python3 "$SCRIPT_DIR/cloudflare_dns.py" status
}

restore_dns() {
  local only_if_tunnel="${1:-}"
  if [[ -n "$only_if_tunnel" ]]; then
    python3 "$SCRIPT_DIR/cloudflare_dns.py" restore-vps --if-tunnel-uuid "$only_if_tunnel"
  else
    python3 "$SCRIPT_DIR/cloudflare_dns.py" restore-vps
  fi
}

show_logs() {
  local lf="$LOG_DIR/pull-backup.log"
  if [[ -f "$lf" ]]; then
    tail -n 15 "$lf"
  else
    echo "Belum ada file log di $lf"
  fi
}

dump_darurat() {
  mkdir -p "$BACKUP_ROOT/archive"
  local ts out_file
  ts="$(date '+%Y%m%d_%H%M%S')"
  out_file="$BACKUP_ROOT/archive/data_selama_darurat_${ts}.sql.gz"
  docker exec siakad_mysql mariadb-dump -uroot -ppassword --single-transaction --quick siakad | gzip -9 > "$out_file"
  gzip -t "$out_file"
  echo "OK: Data darurat tersimpan di $out_file ($(wc -c < "$out_file") bytes)"
}

case "${1:-status}" in
  prepare)
    prepare_env
    prepare_tunnel
    build_apps
    ;;
  prepare-tunnel)
    prepare_tunnel
    ;;
  status)
    show_status
    ;;
  dns-status)
    dns_status
    ;;
  restore-dns)
    restore_dns
    ;;
  logs)
    show_logs
    ;;
  dump-darurat)
    dump_darurat
    ;;
  start)
    start_failover "${2:-}"
    ;;
  stop)
    stop_proc "cloudflared"
    stop_proc "frontend"
    stop_proc "backend"
    local_tid="$(get_standby_tunnel_uuid)"
    if [[ -n "$local_tid" && -f "$CF_DIR/cert.pem" ]]; then
      restore_dns "$local_tid" || echo "WARN: Gagal memulihkan DNS otomatis; jalankan 'bash failover_laptop.sh restore-dns' saat internet normal."
    fi
    echo "OK: Proses failover laptop dihentikan."
    ;;
  *)
    echo "Usage: $0 {prepare|status|dns-status|restore-dns|logs|dump-darurat|start [--switch-dns]|stop}" >&2
    exit 2
    ;;
esac
