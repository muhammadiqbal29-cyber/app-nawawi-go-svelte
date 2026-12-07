<script>
  import { goto } from '$app/navigation';
  import Icon from '$lib/components/ui/Icon.svelte';

  let { isOpen = true, currentPath = '/', onLogout, onClose = () => {} } = $props();

  function navigate(path) {
    goto(path);
    if (typeof window !== 'undefined' && window.innerWidth <= 768) {
      onClose();
    }
  }
</script>

<aside class="sidebar" class:closed={!isOpen} aria-label="Menu Admin">
  <div class="sidebar-header">
    <div class="logo">
      <Icon name="award" size={20} />
    </div>
    <h2 class="brand" class:hidden={!isOpen}>SIAKAD</h2>
    <button
      type="button"
      class="mobile-close-btn"
      onclick={onClose}
      aria-label="Tutup menu navigasi"
    >
      <Icon name="x" size={18} />
    </button>
  </div>

  <nav class="sidebar-nav">
    <ul>
      <li class:active={currentPath === '/'}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/')}
          title={!isOpen ? 'Beranda' : undefined}
          aria-current={currentPath === '/' ? 'page' : undefined}
        >
          <Icon name="grid" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Beranda</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/institusi')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/institusi')}
          title={!isOpen ? 'Institusi' : undefined}
          aria-current={currentPath.startsWith('/institusi') ? 'page' : undefined}
        >
          <Icon name="layout" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Institusi</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/akademik')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/akademik')}
          title={!isOpen ? 'Siswa & Akademik' : undefined}
          aria-current={currentPath.startsWith('/akademik') ? 'page' : undefined}
        >
          <Icon name="users" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Siswa & Akademik</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/admin/guru')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/admin/guru')}
          title={!isOpen ? 'Guru & Akses' : undefined}
          aria-current={currentPath.startsWith('/admin/guru') ? 'page' : undefined}
        >
          <Icon name="academic" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Guru & Akses</span>
        </button>
      </li>
      <li
        class:active={currentPath === '/presensi' ||
          currentPath.startsWith('/presensi/riwayat') ||
          currentPath.startsWith('/presensi/generate')}
      >
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/presensi')}
          title={!isOpen ? 'Presensi & Config' : undefined}
          aria-current={currentPath === '/presensi' ? 'page' : undefined}
        >
          <Icon name="clock" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Presensi & Config</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/presensi/izin')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/presensi/izin')}
          title={!isOpen ? 'Persetujuan Izin' : undefined}
          aria-current={currentPath.startsWith('/presensi/izin') ? 'page' : undefined}
        >
          <Icon name="clipboardCheck" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Persetujuan Izin</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/presensi/kalender')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/presensi/kalender')}
          title={!isOpen ? 'Kalender Libur' : undefined}
          aria-current={currentPath.startsWith('/presensi/kalender') ? 'page' : undefined}
        >
          <Icon name="calendar" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Kalender Libur</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/kenaikan-kelas')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/kenaikan-kelas')}
          title={!isOpen ? 'Kenaikan Kelas' : undefined}
          aria-current={currentPath.startsWith('/kenaikan-kelas') ? 'page' : undefined}
        >
          <Icon name="trendingUp" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Kenaikan Kelas</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/admin/backup')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/admin/backup')}
          title={!isOpen ? 'Sistem Backup' : undefined}
          aria-current={currentPath.startsWith('/admin/backup') ? 'page' : undefined}
        >
          <Icon name="uploadCloud" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Sistem Backup</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/admin/bank-catatan')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/admin/bank-catatan')}
          title={!isOpen ? 'Bank Catatan' : undefined}
          aria-current={currentPath.startsWith('/admin/bank-catatan') ? 'page' : undefined}
        >
          <Icon name="bookOpen" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Bank Catatan</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/admin/konfigurasi-alquran')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/admin/konfigurasi-alquran')}
          title={!isOpen ? "Indikator Al-Qur'an" : undefined}
          aria-current={currentPath.startsWith('/admin/konfigurasi-alquran') ? 'page' : undefined}
        >
          <Icon name="sliders" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Indikator Al-Qur'an</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/admin/bak-sampah')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/admin/bak-sampah')}
          title={!isOpen ? 'Bak Sampah' : undefined}
          aria-current={currentPath.startsWith('/admin/bak-sampah') ? 'page' : undefined}
        >
          <Icon name="trash" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Bak Sampah</span>
        </button>
      </li>
      <li class:active={currentPath.startsWith('/admin/pengaturan-sistem')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/admin/pengaturan-sistem')}
          title={!isOpen ? 'Pengaturan Sistem' : undefined}
          aria-current={currentPath.startsWith('/admin/pengaturan-sistem') ? 'page' : undefined}
        >
          <Icon name="settings" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Pengaturan Sistem</span>
        </button>
      </li>

      <li class="nav-spacer" aria-hidden="true"></li>

      <li>
        <button
          type="button"
          class="logout-btn"
          onclick={onLogout}
          title={!isOpen ? 'Keluar' : undefined}
        >
          <Icon name="logOut" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Keluar</span>
        </button>
      </li>
    </ul>
  </nav>
</aside>

<style>
  .sidebar {
    width: var(--sidebar-width, 260px);
    background-color: var(--color-surface, #ffffff);
    border-right: 1px solid var(--color-border, #e2e8f0);
    height: 100vh;
    display: flex;
    flex-direction: column;
    transition: width 0.25s ease, transform 0.25s ease;
    position: fixed;
    left: 0;
    top: 0;
    z-index: 100;
    overflow-y: auto;
  }

  .sidebar.closed {
    width: 80px;
  }

  .sidebar-header {
    height: var(--header-height, 70px);
    display: flex;
    align-items: center;
    padding: 0 1.25rem;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
    flex-shrink: 0;
  }

  .logo {
    width: 32px;
    height: 32px;
    background-color: var(--color-primary, #22c55e);
    color: white;
    border-radius: 8px;
    display: flex;
    justify-content: center;
    align-items: center;
    flex-shrink: 0;
  }

  .brand {
    margin-left: 0.9rem;
    font-size: 1.25rem;
    font-weight: 700;
    color: #15803d;
    white-space: nowrap;
    flex: 1;
  }

  .mobile-close-btn {
    display: none;
    width: 34px;
    height: 34px;
    border-radius: 8px;
    align-items: center;
    justify-content: center;
    color: #64748b;
  }

  .mobile-close-btn:hover {
    background: #f1f5f9;
    color: #0f172a;
  }

  .hidden {
    display: none;
  }

  .sidebar-nav {
    padding: 1.25rem 0.9rem;
    flex: 1;
    display: flex;
    flex-direction: column;
  }

  .sidebar-nav ul {
    list-style: none;
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    flex: 1;
    margin: 0;
    padding: 0;
  }

  .nav-spacer {
    flex-grow: 1;
  }

  .nav-link {
    display: flex;
    align-items: center;
    width: 100%;
    text-align: left;
    background: none;
    border: none;
    padding: 0.7rem 0.95rem;
    border-radius: 0.75rem;
    color: var(--color-text-muted, #64748b);
    font-weight: 500;
    transition: all 0.2s;
    cursor: pointer;
    font-family: inherit;
    font-size: 0.95rem;
  }

  .sidebar.closed .nav-link {
    justify-content: center;
    padding: 0.75rem 0;
  }

  .nav-link:hover {
    background-color: var(--color-surface-hover, #f1f5f9);
    color: #15803d;
  }

  .sidebar-nav li.active .nav-link {
    background-color: rgba(34, 197, 94, 0.12);
    color: #15803d;
    font-weight: 600;
  }

  :global(.sidebar .icon) {
    flex-shrink: 0;
  }

  .label {
    margin-left: 0.9rem;
    white-space: nowrap;
  }

  .logout-btn {
    display: flex;
    align-items: center;
    padding: 0.75rem 0.95rem;
    border-radius: 0.75rem;
    color: var(--color-error, #dc2626);
    font-weight: 600;
    transition: all 0.2s;
    width: 100%;
    border: none;
    background: none;
    cursor: pointer;
    font-family: inherit;
    font-size: 0.95rem;
  }

  .sidebar.closed .logout-btn {
    justify-content: center;
    padding: 0.75rem 0;
  }

  .logout-btn:hover {
    background-color: #fef2f2;
  }

  @media (max-width: 768px) {
    .sidebar {
      width: 270px;
      transform: translateX(0);
      z-index: 101;
      box-shadow: 4px 0 20px rgba(0, 0, 0, 0.14);
    }
    .sidebar.closed {
      transform: translateX(-100%);
      width: 270px;
    }
    .mobile-close-btn {
      display: flex;
    }
    .label,
    .brand {
      display: inline-block !important;
    }
    .sidebar.closed .nav-link,
    .sidebar.closed .logout-btn {
      justify-content: flex-start;
      padding: 0.7rem 0.95rem;
    }
  }
</style>
