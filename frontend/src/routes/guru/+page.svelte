<script>
  import Icon from '$lib/components/ui/Icon.svelte';
  import PresensiWidget from '$lib/components/guru/PresensiWidget.svelte';
  import { guruState } from '$lib/guruState.svelte.js';

  let selectedSekolah = $derived(
    guruState.sekolahList.find((s) => s.id == guruState.activeSekolahId) || guruState.sekolahList[0] || null
  );

  let fiturGuru = $derived(
    selectedSekolah ? (guruState.aksesMap?.[selectedSekolah.id] || []) : []
  );

  let quickMenu = $derived.by(() => {
    if (!selectedSekolah) return [];
    const items = [
      { label: 'Riwayat & Izin', href: '/guru/presensi', icon: 'clock', color: '#0284c7', bg: '#e0f2fe', show: true },
      {
        label: 'Input Nilai',
        href: '/guru/input-nilai',
        icon: 'edit',
        color: '#059669',
        bg: '#d1fae5',
        show:
          fiturGuru.includes('paket_alquran') ||
          fiturGuru.includes('input_tahfiz') ||
          fiturGuru.includes('input_tahfiz_v2') ||
          fiturGuru.includes('input_tasmi') ||
          fiturGuru.includes('input_tasmi_v2') ||
          fiturGuru.includes('input_tahsin') ||
          fiturGuru.includes('input_tahsin_v2') ||
          fiturGuru.includes('input_diniyah') ||
          fiturGuru.includes('rapor_keseharian')
      },
      { label: 'Rapor Siswa', href: '/guru/rapor', icon: 'fileText', color: '#4f46e5', bg: '#e0e7ff', show: fiturGuru.includes('cetak_rapor') },
      { label: 'Kelola Absensi', href: '/guru/kelola-presensi', icon: 'calendar', color: '#d97706', bg: '#fef3c7', show: fiturGuru.includes('presensi_manager') },
      { label: 'Konfigurasi', href: '/guru/konfigurasi', icon: 'settings', color: '#7c3aed', bg: '#ede9fe', show: fiturGuru.includes('konfigurasi_materi') },
      { label: 'Analitik AI', href: '/guru/analitik', icon: 'barChart2', color: '#0d9488', bg: '#ccfbf1', show: fiturGuru.includes('input_diniyah') },
      { label: 'Log Aktivitas', href: '/guru/log-aktivitas', icon: 'list', color: '#64748b', bg: '#f1f5f9', show: fiturGuru.includes('log_aktivitas') },
      { label: 'Panduan', href: '/guru/panduan', icon: 'helpCircle', color: '#2563eb', bg: '#dbeafe', show: true }
    ];
    return items.filter((item) => item.show);
  });
</script>

<div class="beranda-guru desktop-only">
  {#if !selectedSekolah}
    <div class="empty-state">
      <Icon name="grid" size={48} />
      <h3>Pilih Jenjang Sekolah</h3>
      <p>Silakan pilih jenjang sekolah terlebih dahulu untuk mengakses dashboard dan fitur mengajar.</p>
      <button type="button" class="btn-pick-jenjang" onclick={() => (guruState.showJenjangModal = true)}>
        Pilih Jenjang Sekarang
      </button>
    </div>
  {:else}
    <!-- WIDGET PRESENSI (Langsung Tampil di Beranda Desktop) -->
    <div style="margin-bottom: 2rem;">
      <PresensiWidget />
    </div>
  {/if}
</div>

<!-- TAMPILAN MOBILE: BERANDA GURU -->
<div class="mobile-app-ui sheet-page mobile-only" style="padding-top: 0 !important; margin-bottom: 80px;">
  <div class="mobile-app-header">
    <h1 class="page-title">Beranda Guru</h1>
    <div class="student-row" style="margin-top: 8px;">
      <div class="student-avatar" style="background: linear-gradient(135deg, #10b981, #047857);">
        {#if selectedSekolah}
          {selectedSekolah.nama_sekolah.charAt(0)}
        {:else}
          -
        {/if}
      </div>
      <div class="student-sub">
        {#if selectedSekolah}
          <b>{selectedSekolah.nama_sekolah}</b><br>{guruState.activeTahunName || 'Tahun Ajaran Aktif'}
        {:else}
          Belum ada jenjang dipilih
        {/if}
      </div>
    </div>
  </div>

  {#if !selectedSekolah}
    <div class="mobile-empty-card">
      <Icon name="grid" size={40} color="#64748b" />
      <h3>Pilih Jenjang Sekolah</h3>
      <p>Pilih jenjang sekolah terlebih dahulu untuk menampilkan presensi dan menu guru.</p>
      <button type="button" class="btn-pick-jenjang" onclick={() => (guruState.showJenjangModal = true)}>
        Pilih Jenjang
      </button>
    </div>
  {:else}
    <!-- WIDGET PRESENSI (Langsung Tampil di Beranda) -->
    <div style="margin: 0 1rem;">
      <PresensiWidget />
    </div>

    {#if quickMenu.length > 0}
      <div class="mobile-quick-section">
        <h2 class="quick-heading">Menu Cepat</h2>
        <div class="mobile-quick-grid">
          {#each quickMenu as item (item.href)}
            <a href={item.href} class="quick-card">
              <span class="quick-icon" style="background: {item.bg}; color: {item.color};">
                <Icon name={item.icon} size={20} />
              </span>
              <span class="quick-label">{item.label}</span>
            </a>
          {/each}
        </div>
      </div>
    {/if}
  {/if}
</div>

<style>
  .desktop-only { display: block; }
  .mobile-only { display: none !important; }
  @media (max-width: 768px) {
    .desktop-only { display: none !important; }
    .mobile-only { display: block !important; }
  }

  .beranda-guru {
    max-width: 1200px;
    margin: 0 auto;
    font-family: 'Inter', sans-serif;
  }

  .empty-state {
    text-align: center;
    padding: 3rem;
    color: #64748b;
    background: white;
    border-radius: 1rem;
    border: 1px dashed #cbd5e1;
  }

  .empty-state h3 {
    margin: 0;
    color: #0f172a;
  }

  .mobile-app-ui {
    background: #f8fafc;
    min-height: 100vh;
  }
  
  .mobile-app-header {
    background: #ffffff;
    padding: 1.5rem 1.25rem 1.25rem;
    border-bottom: 1px solid var(--border, #e2e8f0);
    margin-bottom: 1.25rem;
  }
  
  .page-title {
    font-size: 1.5rem;
    font-weight: 800;
    margin: 0 0 0.5rem;
    color: #0f172a;
    font-family: 'Outfit', sans-serif;
  }
  
  .student-row {
    display: flex;
    align-items: center;
    gap: 1rem;
  }
  
  .student-avatar {
    width: 42px;
    height: 42px;
    border-radius: 50%;
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 1.1rem;
  }
  
  .student-sub {
    font-size: 0.85rem;
    color: #64748b;
  }
  
  .student-sub b {
    color: #0f172a;
    font-size: 0.95rem;
  }

  .btn-pick-jenjang {
    margin-top: 1rem;
    padding: 0.65rem 1.25rem;
    background: #10b981;
    color: white;
    border: none;
    border-radius: 0.65rem;
    font-weight: 600;
    cursor: pointer;
  }

  .mobile-empty-card {
    margin: 1rem;
    padding: 2rem 1.25rem;
    background: white;
    border: 1px dashed #cbd5e1;
    border-radius: 1rem;
    text-align: center;
    color: #64748b;
  }
  .mobile-empty-card h3 {
    margin: 0.75rem 0 0.25rem;
    color: #0f172a;
  }

  .mobile-quick-section {
    margin: 1.25rem 1rem 0;
  }
  .quick-heading {
    margin: 0 0 0.75rem;
    font-size: 0.95rem;
    font-weight: 700;
    color: #334155;
  }
  .mobile-quick-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.75rem;
  }
  .quick-card {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.85rem;
    background: white;
    border: 1px solid #e2e8f0;
    border-radius: 0.85rem;
    text-decoration: none;
    color: #1e293b;
    font-weight: 600;
    font-size: 0.85rem;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04);
  }
  .quick-icon {
    width: 36px;
    height: 36px;
    border-radius: 0.6rem;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }
</style>
