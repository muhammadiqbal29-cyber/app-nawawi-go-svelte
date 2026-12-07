# SOP Backup Otomatis Laptop, Google Drive & Failover SIAKAD

Panduan ini merangkum cara kerja backup otomatis ke laptop, tarik backup manual dari VPS atau Google Drive, hingga langkah darurat menyalakan SIAKAD langsung dari laptop saat VPS (`210.79.190.11`) bermasalah.

---

## 1. Ringkasan Sistem yang Berjalan Otomatis

| Komponen | Lokasi / Nama | Fungsi |
| :--- | :--- | :--- |
| Timer Laptop | `~/.config/systemd/user/siakad-pull-backup.timer` | Jalan otomatis ~45 detik setelah laptop menyala, lalu tiap **5 menit**. |
| Script Pull Pintar | `scripts/ops/pull_backup_if_quran_active.sh` | Mengecek perubahan nilai pada 14 tabel Tahfiz, Tasmi, Tahsin (V1 & V2), serta setoran harian. Jika ada perubahan, menarik `mysqldump` terkompresi (`--single-transaction --quick --no-tablespaces`), menyimpan maksimal **20 file terbaru**, dan me-restore DB lokal. Jika tidak ada perubahan, di-skip (**0 dump**). |
| Restore DB Lokal | `scripts/ops/restore_local_mariadb.sh` | Menormalkan collation MySQL 8 -> MariaDB 11.4 lalu me-restore snapshot ke container Docker `siakad_mysql` (database `siakad`, port `3307`). |
| Rotasi File | `scripts/ops/backup_common.sh` | Menyimpan maksimal **20 file terbaru** pada folder snapshot laptop & unduhan GDrive (`KEEP_SNAPSHOTS=20`, `KEEP_GDRIVE_FILES=20`). |
| Penarik Google Drive | `scripts/ops/pull_gdrive_backup.sh` | Mengunduh & mendekripsi file `.sql.gz.enc` dari Google Drive (backup otomatis VPS tiap 3 jam, maksimal 10 file di Google Drive). |
| Failover Laptop | `scripts/ops/failover_laptop.sh` | Menyalakan backend (`:8080`), frontend (`:3000`), dan Cloudflare Tunnel (`siakad-laptop-standby`) memakai domain produksi (`web.islamimamnawawi.sch.id` & `api.islamimamnawawi.sch.id`). |
| Folder Penyimpanan | `~/siakad-backups/` | `snapshots/` (20 snapshot `.sql.gz` terbaru), `gdrive/` (unduhan GDrive), `logs/pull-backup.log`, `state/`, `archive/`, `failover.env`. |

---

## 2. SOP Harian: Cek Kondisi Backup di Laptop

```bash
# 1. Cek jadwal timer 5 menit
systemctl --user list-timers siakad-pull-backup.timer

# 2. Lihat log proses tarik / skip terakhir
tail -n 20 ~/siakad-backups/logs/pull-backup.log

# 3. Cek snapshot terbaru, isi database MariaDB lokal, & status service failover
~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/failover_laptop.sh status
```

**Arti status di `pull-backup.log`:**
* `[SKIP]`: tidak ada input nilai baru pada Tahfiz / Tasmi / Tahsin — aman, hemat kuota.
* `[PULL]` -> `[OK]` -> `[RESTORE] OK`: ada nilai baru masuk di VPS, snapshot berhasil ditarik dan langsung dimasukkan ke database `siakad` di Docker laptop.
* `[OFFLINE]`: laptop tidak terkoneksi internet atau VPS sedang tidak bisa dijangkau.

---

## 3. SOP Tarik Backup Manual dari VPS

```bash
# Tarik hanya jika ada perubahan nilai Tahfiz/Tasmi/Tahsin sejak sync terakhir
~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/pull_backup_if_quran_active.sh

# Tarik PAKSA sekarang (berguna sehabis input Diniyah/Presensi/Konfigurasi) & langsung restore ke MariaDB laptop
~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/pull_backup_if_quran_active.sh --force
```

---

## 4. SOP Tarik Backup dari Google Drive (Jika VPS Mati Total)

```bash
# 1. Lihat daftar backup terenkripsi yang tersimpan di Google Drive
~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/pull_gdrive_backup.sh list

# 2a. Unduh & dekripsi saja menjadi ~/siakad-backups/gdrive/gdrive_latest.sql.gz
~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/pull_gdrive_backup.sh pull

# 2b. Unduh, dekripsi, dan LANGSUNG restore ke database lokal laptop (siakad)
~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/pull_gdrive_backup.sh restore
```

> **Tips:** Bandingkan jam file terbaru di Google Drive (`pull_gdrive_backup.sh list`) dengan jam `Last restored` di laptop (`failover_laptop.sh status`). Gunakan yang paling baru sebelum menyalakan failover.

---

## 5. SOP Darurat Saat VPS Mati: Menyalakan SIAKAD dari Laptop (`Failover`)

### A. Mengaktifkan Server Cadangan di Laptop
1. Pastikan data di MariaDB laptop sudah paling mutakhir (`failover_laptop.sh status`, atau jalankan `pull_gdrive_backup.sh restore` bila Google Drive lebih baru).
2. Jika baru saja menarik pembaruan kode aplikasi (`git pull`), perbarui build lokal dulu:
   ```bash
   ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/failover_laptop.sh prepare
   ```
3. Nyalakan SIAKAD lokal dan arahkan DNS domain utama (`web.islamimamnawawi.sch.id` & `api.islamimamnawawi.sch.id`) ke Cloudflare Tunnel laptop (`siakad-laptop-standby`):
   ```bash
   ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/failover_laptop.sh start --switch-dns
   ```
   > Karena domain di browser guru tetap sama (`web.islamimamnawawi.sch.id`), data `localStorage` dan antrean kirim ulang di HP guru **tidak hilang**.

### B. Mengembalikan ke VPS Setelah VPS Pulih
1. **PENTING:** Jika selama mode darurat ada guru yang sempat menginput nilai masuk ke server laptop, **export/dump database `siakad` dari laptop ke VPS dulu** sebelum memindahkan trafik balik ke VPS:
   ```bash
   # Contoh membuat dump dari database laptop sebelum balik ke VPS:
   docker exec siakad_mysql mariadb-dump -uroot -ppassword --single-transaction --quick siakad | gzip -9 > ~/siakad-backups/archive/failover_return_$(date +%Y%m%d_%H%M%S).sql.gz
   ```
2. Hentikan proses backend, frontend, dan tunnel failover di laptop:
   ```bash
   ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/failover_laptop.sh stop
   ```
3. Buka dashboard DNS Cloudflare, lalu kembalikan record `web.islamimamnawawi.sch.id` dan `api.islamimamnawawi.sch.id` ke record `A` -> IP VPS **`210.79.190.11`**.

---

## 6. SOP Jeda / Aktifkan Ulang Timer Otomatis

```bash
# Hentikan sementara (misal saat kuota internet sangat terbatas)
systemctl --user stop siakad-pull-backup.timer

# Aktifkan kembali
systemctl --user start siakad-pull-backup.timer
```

---

## 7. SOP Penyelamatan Data `localStorage` di HP Guru

1. Pesankan ke guru saat server error/mati: **JANGAN klik Logout** dan **JANGAN Clear Data/Cache browser**.
2. Guru dapat langsung mengunduh arsip lokal perangkat melalui:
   * Tombol **ikon Unduh** di samping badge sinkronisasi pada halaman input, atau
   * Menu **Profil Saya -> Brankas Data HP (Darurat) -> Unduh Cadangan Nilai HP (`.json`)**.
3. Jika server cadangan baru menyala dari backup yang tertinggal beberapa menit dari input terakhir guru, guru bisa memulihkan atau mendorong ulang nilai yang tersimpan di cache HP lewat **Profil Saya -> Brankas Data HP (Darurat) -> Dorong Ulang Cache HP ke Server**.
