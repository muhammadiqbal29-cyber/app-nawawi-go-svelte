# Panduan Praktis Backup & Server Darurat (Dari Buka Sampai Tutup Laptop)

Pilih bagian sesuai kondisi Anda:
* **Kondisi A:** Hari-hari biasa saat website sekolah normal -> **ikuti Bagian 1 saja**.
* **Kondisi B:** Keadaan darurat saat VPS mati / website tidak bisa diakses guru -> **ikuti Bagian 2, lalu Bagian 3 saat sudah selesai**.

---

## Bagian 1: Hari-Hari Biasa (Website Sekolah Normal)

### 1. Saat menyalakan laptop
1. Nyalakan laptop seperti biasa dan sambungkan ke WiFi / hotspot.
2. **Tidak perlu membuka aplikasi apa pun.** Backup berjalan otomatis diam-diam tiap **5 menit** hanya ketika ada guru yang menginput/mengubah nilai Tahfiz, Tasmi, atau Tahsin.

### 2. Jika ingin mengecek apakah backup berjalan
1. Buka **Terminal** (tekan `Ctrl + Alt + T`).
2. Copy-paste perintah ini lalu tekan `Enter`:
   ```bash
   ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/failover_laptop.sh status
   ```
3. Pastikan tertulis:
   * `Latest snapshot`: ada file tanggal hari ini.
   * `siakad_mysql    : running` dan `tables=56`.
4. Jika ingin lihat riwayat kapan saja laptop menarik atau melewati backup, ketik:
   ```bash
   tail -n 10 ~/siakad-backups/logs/pull-backup.log
   ```
   *(Tulisan `[SKIP]` artinya tidak ada input baru Tahfiz/Tahsin -> kuota aman. Tulisan `[PULL]` dan `[RESTORE] OK` artinya data baru berhasil ditarik.)*

### 3. Sebelum menutup / mematikan laptop
1. **Jika hari itu hanya ada input Tahfiz / Tasmi / Tahsin:** langsung tutup semua jendela seperti biasa lalu matikan laptop (**Shut Down**). Tidak ada yang perlu dimatikan manual.
2. **Jika baru saja ada input Diniyah, Keseharian, atau ubah konfigurasi** dan Anda ingin datanya langsung ikut tersimpan ke laptop sebelum laptop dimatikan, buka Terminal (`Ctrl + Alt + T`) lalu jalankan:
   ```bash
   ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/pull_backup_if_quran_active.sh --force
   ```
   Tunggu sampai muncul tulisan `[RESTORE] OK: Restore selesai ke siakad_mysql:siakad`, lalu baru tutup Terminal dan matikan laptop.

---

## Bagian 2: Keadaan Darurat (Saat VPS Mati Total & Web Error)

Ikuti langkah ini berurutan dari atas ke bawah:

### Langkah 1 — Buka Terminal
Tekan `Ctrl + Alt + T` di keyboard.

### Langkah 2 — Cek data terbaru ada di Laptop atau di Google Drive
1. Cek tanggal/jam backup terakhir di laptop:
   ```bash
   ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/failover_laptop.sh status
   ```
   *(Lihat angka jam di nama file `Latest snapshot`, formatnya `siakad_TANGGAL_JAM.sql.gz`.)*
2. Cek tanggal/jam backup terakhir di Google Drive:
   ```bash
   ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/pull_gdrive_backup.sh list
   ```
3. **Jika jam di Google Drive lebih baru** daripada di laptop, tarik dan masukkan data Google Drive ke laptop dengan perintah ini:
   ```bash
   ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/pull_gdrive_backup.sh restore
   ```
   *(Jika laptop lebih baru, lewati langkah 3 ini.)*

### Langkah 3 — Nyalakan aplikasi SIAKAD dari laptop
Jalankan perintah ini di Terminal:
```bash
~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/failover_laptop.sh start --switch-dns
```
Tunggu beberapa detik sampai muncul tulisan **`OK: Mode failover laptop AKTIF!`**.

* Sekarang guru dan admin bisa membuka `https://web.islamimamnawawi.sch.id` seperti biasa (termasuk data `localStorage` di HP guru tetap utuh).
* **PENTING:** Selama mode darurat dipakai guru, **jangan matikan laptop dan jangan putuskan internet** (jendela Terminal boleh di-minimize, jangan dicabut WiFi/hotspot).

---

## Bagian 3: Menutup Mode Darurat & Mematikan Laptop Setelah Selesai

Jika VPS utama (`210.79.190.11`) sudah hidup normal kembali, atau Anda sudah selesai memakai mode darurat:

### Langkah 1 — Amankan data inputan selama mode darurat (jika tadi ada guru yang input saat VPS mati)
Jalankan perintah ini sebelum mematikan server laptop, agar ada file cadangan terbaru dari laptop untuk dipindahkan ke VPS:
```bash
docker exec siakad_mysql mariadb-dump -uroot -ppassword --single-transaction --quick siakad | gzip -9 > ~/siakad-backups/archive/data_selama_darurat_$(date +%Y%m%d_%H%M%S).sql.gz
```
*(Pulihkan file `.sql.gz` tersebut ke database VPS jika tadi ada guru yang sempat menyimpan nilai saat VPS masih mati.)*

### Langkah 2 — Matikan aplikasi SIAKAD cadangan di laptop
Jalankan perintah ini di Terminal:
```bash
~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops/failover_laptop.sh stop
```
Pastikan muncul tulisan **`OK: Proses failover laptop dihentikan.`**

### Langkah 3 — Kembalikan DNS Cloudflare ke VPS utama
1. Buka dashboard **Cloudflare** di browser -> pilih domain `islamimamnawawi.sch.id` -> buka menu **DNS**.
2. Ubah record `web` dan `api` (hapus CNAME tunnel sementara atau ubah kembali menjadi record **`A`**) mengarah ke IP VPS: **`210.79.190.11`**.

### Langkah 4 — Selesai
Tutup browser, tutup Terminal (`exit`), lalu matikan laptop seperti biasa.

---

## Catatan Tambahan untuk Guru (Jika Web Mendadak Mati Saat Input Nilai)

1. **Jangan klik Logout** dan **jangan hapus cache browser**.
2. Di HP/laptop guru, klik tombol **ikon Unduh** kecil di sebelah tulisan `Offline` / `Antrean` pada bagian atas halaman, **atau** buka menu **Profil Saya -> Brankas Data HP (Darurat) -> Unduh Cadangan Nilai HP (`.json`)**.
3. Simpan file `.json` tersebut. Saat server sudah normal kembali, jika ada nilai di HP yang belum masuk ke server, guru bisa memulihkannya lewat tombol **Dorong Ulang Cache HP ke Server** di menu **Profil Saya**.
