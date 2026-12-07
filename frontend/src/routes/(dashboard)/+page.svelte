<script>
  import Icon from '$lib/components/ui/Icon.svelte';

  const apps = [
    {
      id: 'institusi',
      title: 'Data Institusi',
      description: 'Kelola unit sekolah dan kalender akademik',
      icon: 'layout',
      color: '#2563eb',
      path: '/institusi'
    },
    {
      id: 'akademik',
      title: 'Modul Akademik',
      description: 'Manajemen kelas, siswa, dan rombel (KBM)',
      icon: 'users',
      color: '#7c3aed',
      path: '/akademik'
    },
    {
      id: 'guru',
      title: 'Guru & Hak Akses',
      description: 'Direktori guru dan izin modul sekolah',
      icon: 'academic',
      color: '#059669',
      path: '/admin/guru'
    },
    {
      id: 'presensi',
      title: 'Presensi & Config',
      description: 'Pantau log kehadiran dan jam absensi',
      icon: 'clock',
      color: '#d97706',
      path: '/presensi'
    },
    {
      id: 'izin',
      title: 'Persetujuan Izin',
      description: 'Review pengajuan izin & sakit guru',
      icon: 'clipboardCheck',
      color: '#0284c7',
      path: '/presensi/izin'
    },
    {
      id: 'kalender',
      title: 'Kalender Libur',
      description: 'Atur hari libur nasional & yayasan',
      icon: 'calendar',
      color: '#dc2626',
      path: '/presensi/kalender'
    },
    {
      id: 'kenaikan',
      title: 'Kenaikan Kelas',
      description: 'Proses promosi kelas se-unit sekolah',
      icon: 'trendingUp',
      color: '#16a34a',
      path: '/kenaikan-kelas'
    },
    {
      id: 'bank-catatan',
      title: 'Bank Catatan',
      description: 'Template catatan otomatis untuk rapor',
      icon: 'bookOpen',
      color: '#4f46e5',
      path: '/admin/bank-catatan'
    },
    {
      id: 'konfigurasi-alquran',
      title: "Indikator Al-Qur'an",
      description: 'Atur indikator, bobot, sambung ayat & skala Tahsin per unit',
      icon: 'sliders',
      color: '#0f766e',
      path: '/admin/konfigurasi-alquran'
    },
    {
      id: 'backup',
      title: 'Sistem Backup',
      description: 'Cadangkan & pulihkan database sistem',
      icon: 'uploadCloud',
      color: '#0d9488',
      path: '/admin/backup'
    },
    {
      id: 'bak-sampah',
      title: 'Bak Sampah',
      description: 'Pulihkan atau hapus permanen data terhapus',
      icon: 'trash',
      color: '#e11d48',
      path: '/admin/bak-sampah'
    },
    {
      id: 'pengaturan',
      title: 'Pengaturan Sistem',
      description: 'Mode maintenance dan bypass admin',
      icon: 'settings',
      color: '#475569',
      path: '/admin/pengaturan-sistem'
    }
  ];
</script>

<div class="page-container">
  <div class="header">
    <h1 class="page-title">Beranda Aplikasi</h1>
    <p class="page-subtitle">Pilih modul yang ingin Anda kerjakan hari ini.</p>
  </div>

  <div class="app-grid">
    {#each apps as app (app.id)}
      <a class="app-card" href={app.path}>
        <div class="icon-circle" style="background-color: {app.color}18; color: {app.color};">
          <Icon name={app.icon} size={30} />
        </div>
        <h3>{app.title}</h3>
        <p>{app.description}</p>
      </a>
    {/each}
  </div>
</div>

<style>
  .page-container {
    width: 100%;
    max-width: 1200px;
    margin: 0 auto;
    padding: 1rem 0;
  }

  .header {
    margin-bottom: 2rem;
  }

  .page-title {
    font-size: 1.75rem;
    font-weight: 700;
    color: var(--color-text-main, #1e293b);
    margin: 0 0 0.4rem 0;
  }

  .page-subtitle {
    color: var(--color-text-muted, #64748b);
    font-size: 0.98rem;
    margin: 0;
  }

  .app-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
    gap: 1.25rem;
  }

  .app-card {
    background: var(--color-surface, #ffffff);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 1rem;
    padding: 1.75rem 1.4rem;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    cursor: pointer;
    text-decoration: none;
    transition:
      transform 0.2s ease,
      box-shadow 0.2s ease,
      border-color 0.2s ease;
    box-shadow: var(--shadow-sm, 0 1px 2px rgba(0, 0, 0, 0.05));
  }

  .app-card:hover {
    transform: translateY(-4px);
    box-shadow: var(--shadow-lg, 0 10px 15px -3px rgba(0, 0, 0, 0.08));
    border-color: var(--color-primary, #22c55e);
  }

  .icon-circle {
    width: 60px;
    height: 60px;
    border-radius: 1rem;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: 1.1rem;
  }

  .app-card h3 {
    font-size: 1.05rem;
    font-weight: 600;
    color: var(--color-text-main, #1e293b);
    margin: 0 0 0.45rem 0;
  }

  .app-card p {
    font-size: 0.85rem;
    color: var(--color-text-muted, #64748b);
    margin: 0;
    line-height: 1.5;
  }
</style>
