<script>
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { auth } from '$lib/auth.svelte.js';
  import { guruState, clearGuruSessionStorage } from '$lib/guruState.svelte.js';
  import Sidebar from '$lib/components/layout/Sidebar.svelte';
  import Header from '$lib/components/layout/Header.svelte';
  import HelpModal from '$lib/components/ui/HelpModal.svelte';

  let { children } = $props();

  let sidebarOpen = $state(true);
  let showHelpModal = $state(false);
  let currentPath = $derived($page.url.pathname);
  let activeTahun = $state('');

  onMount(() => {
    if (typeof window !== 'undefined') {
      sidebarOpen = window.innerWidth > 768;
    }
  });

  $effect(() => {
    // Proteksi: Hanya role admin yang boleh masuk ke rute (dashboard)
    if (auth.role && auth.role !== 'admin') {
      goto(`/${auth.role}`);
      return;
    }

    const handleTAChange = (e) => {
      activeTahun = e.detail;
    };
    window.addEventListener('tahunAjaranChanged', handleTAChange);

    const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
    fetch(`${apiUrl}/api/tahun-ajaran`, { credentials: 'include' })
      .then((res) => {
        if (!res.ok) throw new Error('HTTP ' + res.status);
        return res.json();
      })
      .then((data) => {
        if (data && data.length > 0) {
          const aktif = data.find((t) => t.status === 'Active');
          let semAktif = null;
          if (aktif && aktif.semesters) {
            semAktif = aktif.semesters.find((s) => s.status_aktif);
          }
          if (aktif) {
            activeTahun = `${aktif.nama_tahun} - ${semAktif ? semAktif.tipe_semester : '?'}`;
          }
        }
      })
      .catch((err) => console.error('Gagal mengambil tahun ajaran aktif', err));

    return () => {
      window.removeEventListener('tahunAjaranChanged', handleTAChange);
    };
  });

  function toggleSidebar() {
    sidebarOpen = !sidebarOpen;
  }

  function onLogout() {
    fetch(`${import.meta.env.VITE_API_URL || 'http://localhost:8080'}/api/logout`, {
      method: 'POST',
      credentials: 'include'
    }).finally(() => {
      auth.loggedInUser = null;
      auth.role = '';
      guruState.reset();
      clearGuruSessionStorage();
      goto('/login');
    });
  }

  let currentTitle = $derived.by(() => {
    if (currentPath.startsWith('/presensi/izin')) return 'Persetujuan Izin';
    if (currentPath.startsWith('/presensi/kalender')) return 'Kalender Libur';
    if (currentPath.startsWith('/presensi/generate-bulan')) return 'Generate Presensi Bulanan';
    if (currentPath.startsWith('/presensi')) return 'Presensi & Kehadiran';
    if (currentPath.startsWith('/institusi')) return 'Data Institusi';
    if (currentPath.startsWith('/akademik')) return 'Workspace Akademik';
    if (currentPath.startsWith('/admin/guru')) return 'Guru & Hak Akses';
    if (currentPath.startsWith('/admin/backup')) return 'Sistem Backup & Restore';
    if (currentPath.startsWith('/admin/bank-catatan')) return 'Bank Catatan Rapor';
    if (currentPath.startsWith('/admin/bak-sampah')) return 'Bak Sampah';
    if (currentPath.startsWith('/admin/pengaturan-sistem')) return 'Pengaturan Sistem';
    if (currentPath.startsWith('/kenaikan-kelas')) return 'Kenaikan Kelas';
    return 'Beranda Aplikasi';
  });
</script>

<div class="layout-wrapper" class:sidebar-closed={!sidebarOpen}>
  <Sidebar
    isOpen={sidebarOpen}
    onClose={() => (sidebarOpen = false)}
    {currentPath}
    {onLogout}
  />

  {#if sidebarOpen}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="mobile-overlay" onclick={() => (sidebarOpen = false)}></div>
  {/if}

  <div class="main-content">
    <Header
      title={currentTitle}
      {activeTahun}
      userName={auth.loggedInUser || 'Admin'}
      userRole={auth.role || 'admin'}
      onToggleSidebar={toggleSidebar}
      onHelpClick={() => (showHelpModal = true)}
      {onLogout}
    />

    <main class="content-area">
      {@render children()}
    </main>
  </div>
</div>

<HelpModal bind:isOpen={showHelpModal} {currentPath} />

<style>
  .layout-wrapper {
    display: flex;
    min-height: 100vh;
    width: 100%;
    background-color: var(--color-bg-body, #f8fafc);
    transition: padding-left 0.25s ease;
    padding-left: var(--sidebar-width, 260px);
  }
  .layout-wrapper.sidebar-closed {
    padding-left: 80px;
  }
  .main-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .content-area {
    padding: 2rem;
    flex: 1;
  }
  .mobile-overlay {
    display: none;
  }
  @media (max-width: 768px) {
    .layout-wrapper,
    .layout-wrapper.sidebar-closed {
      padding-left: 0;
    }
    .content-area {
      padding: 1rem;
    }
    .mobile-overlay {
      display: block;
      position: fixed;
      inset: 0;
      background: rgba(15, 23, 42, 0.45);
      backdrop-filter: blur(2px);
      z-index: 99;
    }
  }
</style>
