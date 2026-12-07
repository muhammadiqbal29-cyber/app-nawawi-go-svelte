# Panduan Praktis Backup & Server Darurat (100% Dari Laptop)

> **Cara pakai semua perintah di bawah selalu sama:**
> 1. Buka Terminal (`Ctrl + Alt + T`)
> 2. Masuk dulu ke folder script:
>    `cd ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops`
> 3. Jalankan perintah `bash ...` sesuai langkah di bawah.
> *(Jangan ikut meng-copy garis pembatas ` ```bash ` atau ` ``` ` jika membuka file ini di editor teks biasa.)*

Pilih bagian sesuai kondisi Anda:
* **Kondisi A:** Hari-hari biasa saat website sekolah normal -> **ikuti Bagian 1 saja**.
* **Kondisi B:** Keadaan darurat saat VPS mati / website tidak bisa diakses guru -> **ikuti Bagian 2, lalu Bagian 3 saat VPS sudah menyala kembali**.

---

## Bagian 1: Hari-Hari Biasa (Website Sekolah Normal)

### 1. Saat menyalakan laptop
1. Nyalakan laptop seperti biasa dan sambungkan ke WiFi / hotspot.
2. **Tidak perlu membuka aplikasi apa pun.** Backup berjalan otomatis diam-diam tiap **5 menit** hanya ketika ada guru yang menginput/mengubah nilai Tahfiz, Tasmi, atau Tahsin.

### 2. Jika ingin mengecek apakah backup berjalan
1. Buka **Terminal** (`Ctrl + Alt + T`), lalu masuk ke folder script:
   ```bash
   cd ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops
   ```
2. Cek status backup, database lokal, & arah DNS domain sekolah:
   ```bash
   bash failover_laptop.sh status
   ```
   Pastikan tertulis:
   * `Latest snapshot`: ada file tanggal hari ini.
   * `siakad_mysql    : running` dan `tables=56`.
   * `Process backend / frontend / cloudflared : STOPPED` *(normal saat VPS masih sehat)*.
   * `web.islamimamnawawi.sch.id: A -> 210.79.190.11` *(mengalir ke VPS)*.
3. Cek riwayat log kapan saja backup menarik atau melewati proses:
   ```bash
   bash failover_laptop.sh logs
   ```
   *(Tulisan `[SKIP]` = tidak ada input baru Tahfiz/Tahsin, kuota aman. Tulisan `[PULL]` dan `[RESTORE] OK` = data baru berhasil ditarik.)*

### 3. Sebelum menutup / mematikan laptop
1. **Jika hari itu hanya ada input Tahfiz / Tasmi / Tahsin:** langsung tutup Terminal dan matikan laptop (**Shut Down**). Tidak ada yang perlu dimatikan manual.
2. **Jika baru saja ada input Diniyah, Keseharian, atau ubah konfigurasi** dan Anda ingin datanya langsung ikut tersimpan ke laptop sebelum laptop dimatikan:
   ```bash
   cd ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops
   bash pull_backup_if_quran_active.sh --force
   ```
   Tunggu sampai muncul `[RESTORE] OK: Restore selesai ke siakad_mysql:siakad`, lalu tutup Terminal dan matikan laptop.

---

## Bagian 2: Keadaan Darurat (Saat VPS Mati Total & Web Error)

### Langkah 1 — Buka Terminal dan masuk ke folder script
```bash
cd ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops
```

### Langkah 2 — Cek data terbaru ada di Laptop atau di Google Drive
1. Cek jam backup terakhir di laptop:
   ```bash
   bash failover_laptop.sh status
   ```
   *(Lihat angka jam di `Latest snapshot`, formatnya `siakad_TANGGAL_JAM.sql.gz`.)*
2. Cek jam backup terakhir di Google Drive:
   ```bash
   bash pull_gdrive_backup.sh list
   ```
3. **Jika jam di Google Drive lebih baru** daripada di laptop, tarik data Google Drive ke laptop:
   ```bash
   bash pull_gdrive_backup.sh restore
   ```
   *(Jika laptop lebih baru, lewati langkah 3 ini.)*

### Langkah 3 — Nyalakan aplikasi SIAKAD dari laptop (otomatis mengalihkan DNS ke laptop)
```bash
bash failover_laptop.sh start --switch-dns
```
Tunggu beberapa detik sampai muncul tulisan **`OK: Mode failover laptop AKTIF!`**, lalu tunggu **1–2 menit** untuk propagasi DNS Cloudflare sebelum refresh browser.

* Sekarang guru dan admin bisa membuka `https://web.islamimamnawawi.sch.id` seperti biasa (data `localStorage` di HP guru tetap utuh).
* **PENTING:** Selama mode darurat dipakai guru, **jangan matikan laptop dan jangan putuskan internet** (Terminal boleh di-minimize).

---

## Bagian 3: Kembali ke VPS & Mematikan Laptop Setelah Selesai

Saat VPS utama (`210.79.190.11`) sudah Anda nyalakan kembali (**Start** di IDCloudHost sampai status `RUNNING`):

### Langkah 1 — Masuk ke folder script
```bash
cd ~/projek/siakad-nawawi-be-fe-terbaru/scripts/ops
```

### Langkah 2 — Kirim seluruh data terbaru dari laptop ke VPS, matikan mode laptop, dan kembalikan DNS (1 perintah!)
```bash
bash failover_laptop.sh kembali-ke-vps
```
Perintah ini otomatis melakukan 4 hal berurutan:
1. Mengamankan cadangan database VPS lama ke `~/siakad-backups/archive/`.
2. Mengirim seluruh perubahan database terbaru dari laptop ke database `db_siakad` di VPS (agar nilai yang diinput guru saat VPS mati **ikut pindah ke VPS**).
3. Mematikan backend, frontend, dan tunnel di laptop.
4. Mengembalikan DNS `web.islamimamnawawi.sch.id` & `api.islamimamnawawi.sch.id` ke **`A -> 210.79.190.11`**.

*(Jika Anda yakin selama mode darurat tidak ada perubahan data sama sekali dan hanya ingin mematikan server laptop tanpa menyentuh database VPS, cukup jalankan `bash failover_laptop.sh stop`.)*

### Langkah 3 — Cek arah DNS & Selesai
```bash
bash failover_laptop.sh dns-status
```
Pastikan keduanya tertulis `A -> 210.79.190.11 (proxied=True)`. Setelah itu tutup Terminal (`exit`) dan laptop aman dimatikan.

---

## Catatan Tambahan untuk Guru (Jika Web Mendadak Mati Saat Input Nilai)

1. **Jangan klik Logout** dan **jangan hapus cache browser**.
2. Di HP/laptop guru, klik tombol **ikon Unduh** kecil di sebelah tulisan `Offline` / `Antrean` pada bagian atas halaman, **atau** buka menu **Profil Saya -> Brankas Data HP (Darurat) -> Unduh Cadangan Nilai HP (`.json`)**.
3. Simpan file `.json` tersebut. Saat server sudah normal kembali, jika ada nilai di HP yang belum masuk ke server, guru bisa memulihkannya lewat tombol **Dorong Ulang Cache HP ke Server** di menu **Profil Saya**.
