<script>
  import { fade, fly } from 'svelte/transition';
  import Icon from '$lib/components/ui/Icon.svelte';

  let { isOpen = $bindable(false), currentPath = '' } = $props();

  let activeAccordion = $state(0);

  function toggleAccordion(index) {
    activeAccordion = activeAccordion === index ? -1 : index;
  }

  let helpContent = $derived.by(() => {
    if (
      currentPath.includes('/guru/input-nilai') ||
      currentPath.includes('/guru/input-diniyah')
    ) {
      return {
        title: 'Bantuan: Input Nilai',
        icon: 'edit',
        items: [
          {
            title: 'Urutan Mengisi Nilai',
            text: "Pilih bidang penilaian di tab atas (Al-Qur'an, Diniyah, atau Keseharian), pilih Kelas & Rombel, lalu ketik atau pilih nilai siswa. Perubahan tersimpan otomatis."
          },
          {
            title: 'Mode Offline ("Anti-Mati Lampu")',
            text: "Jika sinyal melemah atau putus saat menginput nilai (Tahfiz, Tasmi', Diniyah, Keseharian), nilai disimpan sementara di perangkat dan dikirim otomatis saat koneksi kembali."
          },
          {
            title: 'Arti Indikator Status Sinkronisasi',
            bullets: [
              { label: 'Tidak ada badge:', desc: 'Semua nilai sudah aman tersinkron ke server.' },
              {
                label: '🟡 Badge Kuning (N antrean):',
                desc: 'Nilai menunggu giliran kirim. Ketuk untuk sinkron manual.'
              },
              { label: '🔵 Biru Berputar:', desc: 'Sedang mengirim antrean ke server.' },
              {
                label: '🔴 Offline / Sesi Berakhir:',
                desc: 'Data aman di perangkat. Jika sesi habis, ketuk badge merah tersebut untuk Login Tab Baru lalu tekan Coba Sinkronkan.'
              }
            ]
          },
          {
            title: 'Peringatan: Hindari Input Ganda Bersamaan',
            highlight: 'PENTING:',
            text: 'Pastikan hanya 1 guru yang menginput kelas dan mata pelajaran yang sama secara bersamaan agar nilai yang tersinkron belakangan tidak menimpa nilai guru lain.'
          }
        ]
      };
    }

    if (currentPath.startsWith('/guru/analitik')) {
      return {
        title: 'Bantuan: Analitik Terpadu & Raker',
        icon: 'barChart2',
        items: [
          {
            title: '1. Menyiapkan Tampilan untuk Raker',
            text: 'Pilih Jenjang & Tahun Ajaran di header atas. Biarkan dropdown ke "Semua Rombel" untuk membaca kondisi umum jenjang, atau pilih kelas spesifik (mis. VII A) saat rapat wali kelas/pengampu. Tab otomatis menyesuaikan paket sekolah & izin akun.'
          },
          {
            title: '2. Cara Membaca 4 Pilar Utama',
            bullets: [
              {
                label: 'Diniyah:',
                desc: 'Pakai toggle "Evaluasi PTS & Remidi" vs "PAS & Nilai Rapor". Bandingkan batang UH, PTS, dan Remidi terhadap garis merah KKM 65, lalu klik chip "Kelas [Tingkat]" jika ingin analisis per angkatan/AI.'
              },
              {
                label: 'Tahsin:',
                desc: 'Pantau siswa "Sudah Dinilai" vs "Belum Dinilai (-)", lalu klik kartu Jilid (1–6) dan klik batang indikator atau predikat untuk melihat kelas penyumbangnya.'
              },
              {
                label: "Tahfiz & Tasmi':",
                desc: 'Pilih sub-modul (Tahfiz Semester, Kelulusan, Sambung Ayat, atau Tasmi\' Tahap 1–5) untuk melihat indikator terlemah dan sebaran predikat resmi jenjang.'
              },
              {
                label: 'Keseharian:',
                desc: 'Fokus pada indikator adab skala 0–100 dan jumlah kasus Pelanggaran vs Iqob/Pemutihan (tanpa membingungkan dengan angka poin). Santri diurutkan dari jumlah pelanggaran terbanyak.'
              }
            ]
          },
          {
            title: '3. Profil Holistik "OAA" (Tanpa AI)',
            text: 'Klik tombol "Profil OAA" atau klik baris nama siswa di tabel mana saja untuk melihat gabungan performa Lintas Pilar satu santri secara instan tanpa biaya kuota AI.'
          }
        ]
      };
    }

    if (currentPath.includes('/guru/rapor')) {
      return {
        title: 'Bantuan: Pengelolaan Rapor',
        icon: 'fileText',
        items: [
          {
            title: 'Cek Status & Saring Siswa',
            text: 'Pilih jenis rapor lalu kelas/rombel. Kartu dengan badge warna menandakan nilai siswa sudah masuk; centang "Hanya tampilkan siswa yang telah dinilai" untuk menyaring cepat.'
          },
          {
            title: 'Isi Catatan Masal & Cetak Rapor Masal',
            text: 'Gunakan tombol "Isi Catatan Masal" untuk mengisi catatan banyak siswa sekaligus, lalu klik kartu nama siswa untuk mencetak satuan atau tombol hijau "Cetak Rapor Masal" untuk mencetak sekelas / mengunduh arsip ZIP PDF.'
          }
        ]
      };
    }

    if (currentPath.includes('/guru/konfigurasi')) {
      return {
        title: 'Bantuan: Konfigurasi Materi & Penilaian',
        icon: 'settings',
        items: [
          {
            title: 'Pengaturan Per Jenjang & Tahun',
            text: 'Pastikan Jenjang dan Tahun Ajaran di header atas sudah sesuai sebelum mengubah target Juz Kelulusan, Indikator Tahsin, Mapel Diniyah, Poin Keseharian, atau Kop & Logo Rapor.'
          },
          {
            title: 'Tombol Simpan di Setiap Sub-Bagian',
            text: 'Setelah mengubah pengaturan, tekan tombol Simpan dan pastikan muncul notifikasi berhasil sebelum berpindah tab.'
          }
        ]
      };
    }

    if (
      currentPath.startsWith('/presensi') ||
      currentPath.startsWith('/guru/presensi') ||
      currentPath.startsWith('/guru/kelola-presensi')
    ) {
      return {
        title: 'Bantuan: Presensi & Kehadiran',
        icon: 'clock',
        items: [
          {
            title: 'Absensi Harian & Perizinan',
            text: 'Pastikan izin lokasi/GPS browser aktif saat melakukan absen masuk dan pulang. Pengajuan izin/sakit dapat dipantau status persetujuannya pada halaman Riwayat & Izin.'
          },
          {
            title: 'Generate Presensi Massal (Admin/Manajer)',
            text: 'Periksa kembali guru target, bulan, dan opsi "Timpa data yang sudah ada" sebelum menjalankan generate agar data kehadiran yang sudah benar tidak tertimpa.'
          }
        ]
      };
    }

    if (
      currentPath.startsWith('/institusi') ||
      currentPath.startsWith('/akademik') ||
      currentPath.startsWith('/admin') ||
      currentPath.startsWith('/kenaikan-kelas')
    ) {
      return {
        title: 'Panduan Panel Admin',
        icon: 'shield',
        items: [
          {
            title: 'Urutan Setup Akademik',
            text: 'Atur unit sekolah & aktifkan Tahun Ajaran/Semester di menu Institusi, lalu kelola kelas/siswa/rombel di Akademik, dan atur hak akses fitur di menu Guru.'
          },
          {
            title: 'Kenaikan Kelas & Bak Sampah',
            text: 'Periksa pratinjau kenaikan kelas dengan teliti sebelum mengeksekusi promosi massal. Data terhapus sementara masih dapat dipulihkan melalui Bak Sampah sebelum dihapus permanen.'
          }
        ]
      };
    }

    return {
      title: 'Panduan Umum Aplikasi',
      icon: 'info',
      items: [
        {
          title: '1. Cek Jenjang & Tahun Ajaran',
          text: 'Sebelum bekerja, pastikan pil Jenjang Sekolah dan Tahun Ajaran / Semester di bagian atas (Header) sudah sesuai. Anda bisa mengetuk pil tersebut untuk berpindah unit atau periode.'
        },
        {
          title: '2. Alur Harian & Semester Guru',
          text: 'Catat absen harian langsung dari Beranda, atur materi di Konfigurasi (awal semester), isi nilai siswa di Input Nilai, lalu kelola catatan & cetak lewat Rapor. Baca penjelasan lengkap pada menu Panduan di sidebar.'
        },
        {
          title: '3. Sinkronisasi & Tips Kuota',
          text: 'Saat online di Portal Guru, data kelas otomatis di-cache agar nilai tetap bisa dibuka saat sinyal lemah. Hindari menekan Refresh (F5) berulang kali agar sistem tidak mengunduh ulang cache dari awal.'
        }
      ]
    };
  });

  function close() {
    isOpen = false;
  }

  function handleKeydown(e) {
    if (isOpen && e.key === 'Escape') {
      e.preventDefault();
      close();
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if isOpen}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="modal-backdrop" transition:fade={{ duration: 200 }} onclick={close}>
    <div
      class="modal-content"
      role="dialog"
      aria-modal="true"
      aria-labelledby="help-modal-title"
      tabindex="-1"
      transition:fly={{ y: 40, duration: 250 }}
      onclick={(e) => e.stopPropagation()}
    >
      <div class="modal-header">
        <div class="modal-title">
          <div class="icon-wrap">
            <Icon name={helpContent.icon} size={20} />
          </div>
          <h2 id="help-modal-title">{helpContent.title}</h2>
        </div>
        <button type="button" class="close-btn" onclick={close} aria-label="Tutup bantuan">
          <Icon name="x" size={20} />
        </button>
      </div>

      <div class="modal-body">
        <div class="accordion-list">
          {#each helpContent.items as item, i (item.title)}
            <div class="accordion-item" class:active={activeAccordion === i}>
              <button
                type="button"
                class="accordion-header"
                onclick={() => toggleAccordion(i)}
                aria-expanded={activeAccordion === i}
              >
                <span class="accordion-title">{item.title}</span>
                <div class="chevron">
                  <Icon name="chevronDown" size={16} />
                </div>
              </button>
              {#if activeAccordion === i}
                <div class="accordion-body" transition:fade={{ duration: 150 }}>
                  <div class="accordion-inner">
                    {#if item.text}
                      <p style="margin: 0;">
                        {#if item.highlight}
                          <span style="color:#b45309;font-weight:600;margin-right:4px;">{item.highlight}</span>
                        {/if}
                        {item.text}
                      </p>
                    {/if}
                    {#if item.bullets}
                      <ul>
                        {#each item.bullets as bullet (bullet.label)}
                          <li><strong>{bullet.label}</strong> {bullet.desc}</li>
                        {/each}
                      </ul>
                    {/if}
                  </div>
                </div>
              {/if}
            </div>
          {/each}
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(15, 23, 42, 0.6);
    backdrop-filter: blur(4px);
    z-index: 99999;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
  }

  .modal-content {
    background: white;
    width: 100%;
    max-width: 500px;
    border-radius: 20px;
    box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
    overflow: hidden;
    display: flex;
    flex-direction: column;
    max-height: 85vh;
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 20px 24px;
    background: #f8fafc;
    border-bottom: 1px solid #e2e8f0;
  }

  .modal-title {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .icon-wrap {
    width: 36px;
    height: 36px;
    background: #eff6ff;
    color: #2563eb;
    border-radius: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .modal-title h2 {
    margin: 0;
    font-size: 18px;
    font-weight: 600;
    color: #0f172a;
  }

  .close-btn {
    background: transparent;
    border: none;
    color: #64748b;
    cursor: pointer;
    padding: 8px;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.2s;
  }

  .close-btn:hover {
    background: #e2e8f0;
    color: #0f172a;
  }

  .modal-body {
    padding: 24px;
    overflow-y: auto;
  }

  .accordion-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .accordion-item {
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    overflow: hidden;
    background: white;
    transition: all 0.2s;
  }

  .accordion-item.active {
    border-color: #3b82f6;
    box-shadow: 0 4px 6px -1px rgba(59, 130, 246, 0.1);
  }

  .accordion-header {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px;
    background: transparent;
    border: none;
    cursor: pointer;
    text-align: left;
    gap: 12px;
  }

  .accordion-title {
    margin: 0;
    font-size: 15px;
    font-weight: 600;
    color: #1e293b;
  }

  .chevron {
    color: #64748b;
    transition: transform 0.3s ease;
    display: flex;
    flex-shrink: 0;
  }

  .accordion-item.active .chevron {
    transform: rotate(180deg);
    color: #2563eb;
  }

  .accordion-body {
    background: #f8fafc;
    border-top: 1px solid #f1f5f9;
  }

  .accordion-inner {
    padding: 16px;
    font-size: 14px;
    line-height: 1.6;
    color: #334155;
  }

  :global(.accordion-inner ul) {
    margin: 8px 0 0 0;
    padding-left: 20px;
  }

  :global(.accordion-inner li) {
    margin-bottom: 6px;
  }
</style>
