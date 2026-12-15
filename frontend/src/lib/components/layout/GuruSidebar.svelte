<script>
  import { goto } from '$app/navigation';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { guruState } from '$lib/guruState.svelte.js';
  import {
    hasPaketAlquranFeature,
    resolveDefaultInputNilaiTarget
  } from '$lib/inputNilaiRouteUtils.js';

  let {
    isOpen = true,
    currentPath = '/guru',
    onLogout,
    fiturGuru = [],
    userRole = '',
    onClose = () => {}
  } = $props();

  let hasPaketAlquran = $derived(hasPaketAlquranFeature(fiturGuru));
  let hasRapor = $derived(fiturGuru.includes('cetak_rapor'));
  let hasDiniyah = $derived(fiturGuru.includes('input_diniyah'));
  let hasKonfigurasiMateri = $derived(fiturGuru.includes('konfigurasi_materi'));
  let hasKeseharian = $derived(fiturGuru.includes('rapor_keseharian'));
  let hasLogAktivitas = $derived(fiturGuru.includes('log_aktivitas'));
  let hasPresensiManager = $derived(fiturGuru.includes('presensi_manager'));
  let hasAnalitik = $derived(hasPaketAlquran || hasDiniyah || hasKeseharian);
  let inputNilaiHref = $derived.by(() => {
    const resolved = resolveDefaultInputNilaiTarget(
      guruState.aksesMap,
      guruState.sekolahList,
      guruState.activeSekolahId
    );
    return resolved && resolved.href !== '/guru' ? resolved.href : '/guru/input-nilai';
  });

  function navigate(path) {
    goto(path);
    if (typeof window !== 'undefined' && window.innerWidth <= 768) {
      onClose();
    }
  }
</script>

<aside class="sidebar" class:closed={!isOpen} aria-label="Menu Portal Guru">
  <div class="sidebar-header">
    <div class="logo">
      <Icon name="clipboard" size={20} />
    </div>
    <h2 class="brand" class:hidden={!isOpen}>GURU</h2>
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
      <li class:active={currentPath === '/guru'}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/guru')}
          title={!isOpen ? 'Beranda' : undefined}
          aria-current={currentPath === '/guru' ? 'page' : undefined}
        >
          <Icon name="grid" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Beranda</span>
        </button>
      </li>

      <li class:active={currentPath.startsWith('/guru/presensi')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/guru/presensi')}
          title={!isOpen ? 'Riwayat & Izin' : undefined}
          aria-current={currentPath.startsWith('/guru/presensi') ? 'page' : undefined}
        >
          <Icon name="clock" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Riwayat & Izin</span>
        </button>
      </li>

      {#if hasPresensiManager}
        <li class:active={currentPath.startsWith('/guru/kelola-presensi')}>
          <button
            type="button"
            class="nav-link"
            onclick={() => navigate('/guru/kelola-presensi')}
            title={!isOpen ? 'Kelola Absensi' : undefined}
            aria-current={currentPath.startsWith('/guru/kelola-presensi') ? 'page' : undefined}
          >
            <Icon name="calendar" size={20} class="icon" />
            <span class="label" class:hidden={!isOpen}>Kelola Absensi</span>
          </button>
        </li>
      {/if}

      {#if hasPaketAlquran || hasDiniyah || hasKeseharian}
        <li class:active={currentPath.startsWith('/guru/input-nilai')}>
          <button
            type="button"
            class="nav-link"
            onclick={() => navigate(inputNilaiHref)}
            title={!isOpen ? 'Input Nilai' : undefined}
            aria-current={currentPath.startsWith('/guru/input-nilai') ? 'page' : undefined}
          >
            <Icon name="edit" size={20} class="icon" />
            <span class="label" class:hidden={!isOpen}>Input Nilai</span>
          </button>
        </li>
      {/if}

      {#if hasAnalitik}
        <li class:active={currentPath.startsWith('/guru/analitik')}>
          <button
            type="button"
            class="nav-link"
            onclick={() => navigate('/guru/analitik')}
            title={!isOpen ? 'Analitik Terpadu' : undefined}
            aria-current={currentPath.startsWith('/guru/analitik') ? 'page' : undefined}
          >
            <Icon name="barChart2" size={20} class="icon" />
            <span class="label" class:hidden={!isOpen}>Analitik</span>
          </button>
        </li>
      {/if}

      {#if hasKonfigurasiMateri}
        <li class:active={currentPath.startsWith('/guru/konfigurasi')}>
          <button
            type="button"
            class="nav-link"
            onclick={() => navigate('/guru/konfigurasi')}
            title={!isOpen ? 'Konfigurasi' : undefined}
            aria-current={currentPath.startsWith('/guru/konfigurasi') ? 'page' : undefined}
          >
            <Icon name="settings" size={20} class="icon" />
            <span class="label" class:hidden={!isOpen}>Konfigurasi</span>
          </button>
        </li>
      {/if}

      {#if hasRapor}
        <li class:active={currentPath.startsWith('/guru/rapor')}>
          <button
            type="button"
            class="nav-link"
            onclick={() => navigate('/guru/rapor')}
            title={!isOpen ? 'Rapor' : undefined}
            aria-current={currentPath.startsWith('/guru/rapor') ? 'page' : undefined}
          >
            <Icon name="fileText" size={20} class="icon" />
            <span class="label" class:hidden={!isOpen}>Rapor</span>
          </button>
        </li>
      {/if}

      {#if hasLogAktivitas}
        <li class:active={currentPath.startsWith('/guru/log-aktivitas')}>
          <button
            type="button"
            class="nav-link"
            onclick={() => navigate('/guru/log-aktivitas')}
            title={!isOpen ? 'Log Aktivitas' : undefined}
            aria-current={currentPath.startsWith('/guru/log-aktivitas') ? 'page' : undefined}
          >
            <Icon name="list" size={20} class="icon" />
            <span class="label" class:hidden={!isOpen}>Log Aktivitas</span>
          </button>
        </li>
      {/if}

      <li class:active={currentPath === '/guru/panduan'}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/guru/panduan')}
          title={!isOpen ? 'Panduan' : undefined}
          aria-current={currentPath === '/guru/panduan' ? 'page' : undefined}
        >
          <Icon name="helpCircle" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Panduan</span>
        </button>
      </li>

      <li class="nav-spacer" aria-hidden="true"></li>

      <li class:active={currentPath.startsWith('/guru/profil')}>
        <button
          type="button"
          class="nav-link"
          onclick={() => navigate('/guru/profil')}
          title={!isOpen ? 'Profil Saya' : undefined}
          aria-current={currentPath.startsWith('/guru/profil') ? 'page' : undefined}
        >
          <Icon name="user" size={20} class="icon" />
          <span class="label" class:hidden={!isOpen}>Profil Saya</span>
        </button>
      </li>

      {#if userRole === 'admin'}
        <li>
          <button
            type="button"
            class="nav-link"
            onclick={() => navigate('/')}
            title={!isOpen ? 'Kembali ke Panel Admin' : undefined}
          >
            <Icon name="shield" size={20} class="icon" />
            <span class="label" class:hidden={!isOpen}>Panel Admin</span>
          </button>
        </li>
      {/if}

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
