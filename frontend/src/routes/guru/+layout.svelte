<script>
  import { onMount, untrack } from 'svelte';
  import { page, updated } from '$app/stores';
  import { goto } from '$app/navigation';
  import { auth } from '$lib/auth.svelte.js';
  import GuruSidebar from '$lib/components/layout/GuruSidebar.svelte';
  import Header from '$lib/components/layout/Header.svelte';
  import BottomNav from '$lib/components/layout/BottomNav.svelte';
  import JenjangModal from '$lib/components/guru/JenjangModal.svelte';
  import TahunModal from '$lib/components/guru/TahunModal.svelte';
  import HelpModal from '$lib/components/ui/HelpModal.svelte';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { guruState, clearGuruSessionStorage } from '$lib/guruState.svelte.js';
  import { parseFiturList } from '$lib/diniyahAnalitik.js';
  import { startPrecache, clearPrecacheMemory } from '$lib/offlinePrecacher.svelte.js';
  import { syncManager } from '$lib/syncManager.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';

  let { children } = $props();

  function resolveSidebarOpenForViewport() {
    if (typeof window === 'undefined') return false;
    if (window.innerWidth <= 768) return false;
    const saved = localStorage.getItem('guru_sidebar_open');
    return saved !== null ? saved === 'true' : true;
  }

  let sidebarOpen = $state(resolveSidebarOpenForViewport());
  let showHelpModal = $state(false);
  let currentPath = $derived($page.url.pathname);

  function getWIBTimeInfo() {
    try {
      const parts = new Intl.DateTimeFormat('en-GB', {
        timeZone: 'Asia/Jakarta',
        weekday: 'short',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false
      }).formatToParts(new Date());
      const map = Object.fromEntries(parts.map((p) => [p.type, p.value]));
      const hour = map.hour === '24' ? '00' : map.hour || '00';
      const minute = map.minute || '00';
      return {
        isSunday: map.weekday === 'Sun',
        hhmm: `${hour}:${minute}`
      };
    } catch {
      return { isSunday: false, hhmm: '07:00' };
    }
  }

  let todayPresensi = $state(undefined);
  let scheduleInfo = $state({ jamMasuk: '07:00', jamPulang: '16:00', isLiburToday: false });
  let nowWIBClock = $state(getWIBTimeInfo());
  let dismissedReminderKey = $state('');

  async function refreshPresensiBanner() {
    if (auth.role !== 'guru' || typeof window === 'undefined') return;
    const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
    try {
      const [resToday, resStatus] = await Promise.all([
        fetch(`${apiUrl}/api/guru/me/presensi/hari-ini`, { credentials: 'include' }),
        fetch(`${apiUrl}/api/guru/me/presensi/push/status`, { credentials: 'include' })
      ]);
      if (resToday.ok) {
        todayPresensi = await resToday.json();
      }
      if (resStatus.ok) {
        const statusData = await resStatus.json();
        scheduleInfo = {
          jamMasuk: statusData.jam_masuk || '07:00',
          jamPulang: statusData.jam_pulang || '16:00',
          isLiburToday: Boolean(statusData.is_libur_today)
        };
      }
    } catch {
      // Lewati pembaruan banner saat offline
    }
  }

  let presensiReminder = $derived.by(() => {
    if (auth.role !== 'guru') return null;
    if (currentPath === '/guru' || currentPath === '/guru/') return null;
    if (todayPresensi === undefined) return null;
    if (nowWIBClock.isSunday || scheduleInfo.isLiburToday) return null;
    if (['Izin', 'Sakit', 'Cuti', 'Libur'].includes(todayPresensi?.status)) return null;

    if (!todayPresensi || !todayPresensi.waktu_masuk) {
      return {
        key: 'masuk',
        title: 'Belum Absen Masuk',
        message: `Anda belum mencatat presensi masuk hari ini (jadwal ${scheduleInfo.jamMasuk} WIB).`,
        cta: 'Absen Sekarang'
      };
    }
    if (todayPresensi.waktu_masuk && !todayPresensi.waktu_pulang && nowWIBClock.hhmm >= scheduleInfo.jamPulang) {
      return {
        key: 'pulang',
        title: 'Waktunya Absen Pulang',
        message: `Jam pulang (${scheduleInfo.jamPulang} WIB) sudah tiba. Jangan lupa absen pulang.`,
        cta: 'Absen Pulang'
      };
    }
    return null;
  });

  onMount(() => {
    if (typeof window !== 'undefined') {
      sidebarOpen = resolveSidebarOpenForViewport();
      const mobileMediaQuery = window.matchMedia?.('(max-width: 768px)');
      const handleViewportChange = () => {
        sidebarOpen = resolveSidebarOpenForViewport();
      };
      mobileMediaQuery?.addEventListener?.('change', handleViewportChange);

      const handlePresensiUpdated = () => refreshPresensiBanner();
      const handleVisibility = () => {
        if (document.visibilityState === 'visible') {
          nowWIBClock = getWIBTimeInfo();
          refreshPresensiBanner();
        }
      };
      const clockTick = setInterval(() => {
        nowWIBClock = getWIBTimeInfo();
      }, 60 * 1000);

      window.addEventListener('siakad-presensi-updated', handlePresensiUpdated);
      document.addEventListener('visibilitychange', handleVisibility);
      return () => {
        clearInterval(clockTick);
        mobileMediaQuery?.removeEventListener?.('change', handleViewportChange);
        window.removeEventListener('siakad-presensi-updated', handlePresensiUpdated);
        document.removeEventListener('visibilitychange', handleVisibility);
      };
    }
  });

  $effect(() => {
    if (auth.role === 'guru') {
      untrack(() => refreshPresensiBanner());
    }
  });

  let fiturGuru = $derived(
    guruState.activeSekolahId ? guruState.aksesMap[guruState.activeSekolahId] || [] : []
  );

  let showUpdateToast = $state(false);

  let lastVersionCheckAt = 0;

  $effect(() => {
    const checkVersion = async () => {
      const now = Date.now();
      if (now - lastVersionCheckAt < 60 * 1000) return;
      lastVersionCheckAt = now;
      try {
        const isUpdate = await updated.check();
        if (isUpdate) showUpdateToast = true;
      } catch {
        // Abaikan error pengecekan update berkala
      }
    };
    const handleVisibility = () => {
      if (document.visibilityState === 'visible') {
        checkVersion();
      }
    };
    checkVersion();
    document.addEventListener('visibilitychange', handleVisibility);
    const interval = setInterval(checkVersion, 15 * 60 * 1000);

    return () => {
      clearInterval(interval);
      document.removeEventListener('visibilitychange', handleVisibility);
    };
  });

  $effect(() => {
    const sekolahId = guruState.activeSekolahId;
    const taId = guruState.activeTahunId;
    const semId = guruState.activeSemesterId;
    const akses = sekolahId ? guruState.aksesMap[sekolahId] : null;
    if (sekolahId && taId && semId && Array.isArray(akses) && akses.length > 0) {
      untrack(() => startPrecache(currentPath));
    }
  });

  async function applyUpdate() {
    if (syncManager.queue.length > 0) {
      const ok = await modalStore.show({
        title: 'Antrean Belum Terkirim',
        message: `Masih ada ${syncManager.queue.length} perubahan yang menunggu sinkronisasi. Muat ulang sekarang atau tunggu sinkronisasi selesai dulu?`,
        confirmText: 'Tetap Muat Ulang',
        variant: 'warning'
      });
      if (!ok) return;
    }

    if (typeof navigator !== 'undefined' && navigator.serviceWorker) {
      try {
        const reg = await navigator.serviceWorker.getRegistration();
        if (reg && reg.waiting) {
          reg.waiting.postMessage({ type: 'SKIP_WAITING' });
        }
      } catch {
        // Abaikan error service worker saat reload
      }
    }
    setTimeout(() => {
      window.location.reload();
    }, 200);
  }

  $effect(() => {
    const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
    // Read the display identity without subscribing to the profile update made
    // by loadGuruData; this prevents a second fetch while the first is in flight.
    const currentRole = auth.role;
    const currentUserKey = `${currentRole}:${untrack(() => auth.loggedInUser || '')}`;
    const cacheFresh = untrack(
      () =>
        guruState.sekolahList.length > 0 &&
        guruState.tahunList.length > 0 &&
        guruState.lastSyncedUserKey === currentUserKey &&
        Date.now() - guruState.lastSyncedAt < 10 * 60 * 1000
    );
    if (cacheFresh) return;

    let schoolLoadPromise;
    if (auth.role === 'admin') {
      schoolLoadPromise = fetch(`${apiUrl}/api/sekolah?limit=100`, { credentials: 'include' })
        .then((res) => {
          if (!res.ok) throw new Error('HTTP ' + res.status);
          return res.json();
        })
        .then((data) => {
          if (data && data.data) {
            guruState.sekolahList = data.data;
            const fullMap = {};
            guruState.sekolahList.forEach((s) => {
              const f = parseFiturList(s.fitur);
              if (!f.includes('cetak_rapor')) f.push('cetak_rapor');
              fullMap[s.id] = f;
            });
            guruState.aksesMap = fullMap;

            if (!guruState.activeSekolahId) {
              let savedId = null;
              if (typeof window !== 'undefined') {
                savedId = localStorage.getItem('siakad_active_sekolah_id');
              }
              const matchingSekolah = savedId
                ? guruState.sekolahList.find((s) => s.id == savedId)
                : null;

              if (matchingSekolah) {
                guruState.activeSekolahId = matchingSekolah.id;
                guruState.activeSekolahName = matchingSekolah.nama_sekolah;
              } else {
                if (typeof window !== 'undefined' && savedId) {
                  localStorage.removeItem('siakad_active_sekolah_id');
                  localStorage.removeItem('siakad_active_sekolah_name');
                }
                if (guruState.sekolahList.length === 1) {
                  guruState.activeSekolahId = guruState.sekolahList[0].id;
                  guruState.activeSekolahName = guruState.sekolahList[0].nama_sekolah;
                  if (typeof window !== 'undefined') {
                    localStorage.setItem('siakad_active_sekolah_id', guruState.activeSekolahId);
                    localStorage.setItem('siakad_active_sekolah_name', guruState.activeSekolahName);
                  }
                } else if (guruState.sekolahList.length > 1) {
                  guruState.showJenjangModal = true;
                }
              }
            }
          }
        })
        .catch((err) => console.error('Gagal mengambil jenjang admin', err));
    } else {
      async function loadGuruData() {
        try {
          let guruSchoolAkses = {};
          const profilRes = await fetch(`${apiUrl}/api/guru/me/profil`, { credentials: 'include' });
          if (profilRes.ok) {
            const data = await profilRes.json();
            if (data && data.nama_lengkap) {
              auth.loggedInUser = data.nama_lengkap;
            }
            if (data && data.akses_sekolah) {
              try {
                guruSchoolAkses = JSON.parse(data.akses_sekolah) || {};
              } catch {
                guruSchoolAkses = {};
              }
            }
          }

          const sekolahRes = await fetch(`${apiUrl}/api/guru/sekolah`, { credentials: 'include' });
          if (sekolahRes.ok) {
            const data = await sekolahRes.json();
            if (data && data.data) {
              guruState.sekolahList = data.data;
              const map = {};
              guruState.sekolahList.forEach((s) => {
                let guruFeatures = guruSchoolAkses[s.id] || [];
                const schoolFeatures = parseFiturList(s.fitur);

                let f = guruFeatures.filter(
                  (feat) => feat === 'presensi_manager' || schoolFeatures.includes(feat)
                );

                if (!f.includes('cetak_rapor')) f.push('cetak_rapor');
                map[s.id] = f;
              });
              guruState.aksesMap = map;

              if (typeof window !== 'undefined') {
                localStorage.setItem(
                  'siakad_offline_sekolahList',
                  JSON.stringify(guruState.sekolahList)
                );
                localStorage.setItem('siakad_offline_aksesMap', JSON.stringify(guruState.aksesMap));
              }

              if (!guruState.activeSekolahId) {
                let savedId = null;
                if (typeof window !== 'undefined') {
                  savedId = localStorage.getItem('siakad_active_sekolah_id');
                }
                const matchingSekolah = savedId
                  ? guruState.sekolahList.find((s) => s.id == savedId)
                  : null;

                if (matchingSekolah) {
                  guruState.activeSekolahId = matchingSekolah.id;
                  guruState.activeSekolahName = matchingSekolah.nama_sekolah;
                } else {
                  if (typeof window !== 'undefined' && savedId) {
                    localStorage.removeItem('siakad_active_sekolah_id');
                    localStorage.removeItem('siakad_active_sekolah_name');
                  }
                  if (guruState.sekolahList.length === 1) {
                    guruState.activeSekolahId = guruState.sekolahList[0].id;
                    guruState.activeSekolahName = guruState.sekolahList[0].nama_sekolah;
                    if (typeof window !== 'undefined') {
                      localStorage.setItem('siakad_active_sekolah_id', guruState.activeSekolahId);
                      localStorage.setItem('siakad_active_sekolah_name', guruState.activeSekolahName);
                    }
                  } else if (guruState.sekolahList.length > 1) {
                    guruState.showJenjangModal = true;
                  }
                }
              }
            }
          } else {
            throw new Error('Gagal fetch');
          }
        } catch (err) {
          console.error('Gagal mengambil data guru/sekolah, mencoba dari local storage', err);
          if (typeof window !== 'undefined') {
            const cachedSekolah = localStorage.getItem('siakad_offline_sekolahList');
            const cachedAkses = localStorage.getItem('siakad_offline_aksesMap');
            if (cachedSekolah) guruState.sekolahList = JSON.parse(cachedSekolah);
            if (cachedAkses) guruState.aksesMap = JSON.parse(cachedAkses);

            const savedId = localStorage.getItem('siakad_active_sekolah_id');
            if (savedId && guruState.sekolahList.find((s) => s.id == savedId)) {
              guruState.activeSekolahId = savedId;
              guruState.activeSekolahName = localStorage.getItem('siakad_active_sekolah_name');
            }
          }
        }
      }
      schoolLoadPromise = loadGuruData();
    }

    const tahunLoadPromise = fetch(`${apiUrl}/api/guru/tahun-ajaran`, { credentials: 'include' })
      .then((res) => {
        if (!res.ok) throw new Error('HTTP ' + res.status);
        return res.json();
      })
      .then((data) => {
        if (data && data.length > 0) {
          guruState.tahunList = data;
          if (typeof window !== 'undefined') {
            localStorage.setItem('siakad_offline_tahunList', JSON.stringify(data));
          }

          let savedTaId =
            typeof window !== 'undefined' ? localStorage.getItem('siakad_active_ta_id') : null;
          let savedSemId =
            typeof window !== 'undefined' ? localStorage.getItem('siakad_active_sem_id') : null;
          let savedTaName =
            typeof window !== 'undefined' ? localStorage.getItem('siakad_active_ta_name') : null;

          if (savedTaId && savedSemId && savedTaName) {
            guruState.activeTahunId = parseInt(savedTaId);
            guruState.activeSemesterId = parseInt(savedSemId);
            guruState.activeTahunName = savedTaName;
          } else {
            const aktif = data.find((t) => t.status === 'Active') || data[0];
            let semAktif = null;
            if (aktif && aktif.semesters) {
              semAktif = aktif.semesters.find((s) => s.status_aktif) || aktif.semesters[0];
            }
            if (aktif && semAktif) {
              guruState.activeTahunId = aktif.id;
              guruState.activeSemesterId = semAktif.id;
              guruState.activeTahunName = `${aktif.nama_tahun} - ${semAktif.tipe_semester}`;

              if (typeof window !== 'undefined') {
                localStorage.setItem('siakad_active_ta_id', aktif.id);
                localStorage.setItem('siakad_active_sem_id', semAktif.id);
                localStorage.setItem('siakad_active_ta_name', guruState.activeTahunName);
              }
            }
          }
        } else {
          throw new Error('Gagal fetch tahun');
        }
      })
      .catch((err) => {
        console.error('Gagal mengambil tahun ajaran aktif, mencoba dari local storage', err);
        if (typeof window !== 'undefined') {
          const cachedTahun = localStorage.getItem('siakad_offline_tahunList');
          if (cachedTahun) guruState.tahunList = JSON.parse(cachedTahun);

          let savedTaId = localStorage.getItem('siakad_active_ta_id');
          let savedSemId = localStorage.getItem('siakad_active_sem_id');
          let savedTaName = localStorage.getItem('siakad_active_ta_name');

          if (savedTaId && savedSemId && savedTaName) {
            guruState.activeTahunId = parseInt(savedTaId);
            guruState.activeSemesterId = parseInt(savedSemId);
            guruState.activeTahunName = savedTaName;
          }
        }
      });

    Promise.allSettled([schoolLoadPromise, tahunLoadPromise]).then(() => {
      if (guruState.sekolahList.length > 0 && guruState.tahunList.length > 0) {
        guruState.lastSyncedUserKey = `${auth.role}:${untrack(() => auth.loggedInUser || '')}`;
        guruState.lastSyncedAt = Date.now();
      }
    });
  });

  function toggleSidebar() {
    sidebarOpen = !sidebarOpen;
    if (typeof window !== 'undefined' && window.innerWidth > 768) {
      localStorage.setItem('guru_sidebar_open', String(sidebarOpen));
    }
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
      clearPrecacheMemory();
      goto('/login');
    });
  }

  let currentTitle = $derived.by(() => {
    if (currentPath.startsWith('/guru/presensi')) return 'Riwayat & Izin';
    if (currentPath.startsWith('/guru/kelola-presensi')) return 'Kelola Absensi';
    if (currentPath.startsWith('/guru/input-nilai/diniyah')) return 'Nilai Diniyah';
    if (currentPath.startsWith('/guru/input-nilai/keseharian')) return 'Nilai Keseharian';
    if (currentPath.startsWith('/guru/input-nilai')) return 'Input Nilai';
    if (currentPath.startsWith('/guru/analitik')) return 'Analitik Nilai';
    if (currentPath.startsWith('/guru/konfigurasi')) return 'Konfigurasi Materi';
    if (currentPath.startsWith('/guru/rapor')) return 'Rapor';
    if (currentPath.startsWith('/guru/log-aktivitas')) return 'Log Aktivitas Guru';
    if (currentPath.startsWith('/guru/panduan')) return 'Panduan Guru';
    if (currentPath.startsWith('/guru/profil')) return 'Profil Saya';
    return 'Beranda Guru';
  });
</script>

<svelte:head></svelte:head>

<div class="layout-wrapper" class:sidebar-closed={!sidebarOpen}>
  <GuruSidebar
    isOpen={sidebarOpen}
    onClose={() => (sidebarOpen = false)}
    {currentPath}
    {onLogout}
    {fiturGuru}
    userRole={auth.role}
  />

  {#if sidebarOpen}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="mobile-overlay" onclick={() => (sidebarOpen = false)}></div>
  {/if}

  <div class="main-content">
    <Header
      title={currentTitle}
      activeTahun={guruState.activeTahunName}
      onGantiTahun={() => (guruState.showTahunModal = true)}
      userRole={auth.role || 'guru'}
      showJenjangSelector={true}
      activeJenjang={guruState.activeSekolahName}
      onGantiJenjang={() => (guruState.showJenjangModal = true)}
      userName={auth.loggedInUser || 'Guru'}
      onToggleSidebar={toggleSidebar}
      onHelpClick={() => (showHelpModal = true)}
      {onLogout}
    />

    <main class="content-area">
      {#if presensiReminder && dismissedReminderKey !== presensiReminder.key}
        <div class="sticky-presensi-banner" role="status" data-testid="sticky-presensi-banner">
          <div class="sticky-banner-content">
            <span class="sticky-banner-icon">
              <Icon name="clock" size={18} />
            </span>
            <div class="sticky-banner-text">
              <strong>{presensiReminder.title}:</strong>
              <span>{presensiReminder.message}</span>
            </div>
          </div>
          <div class="sticky-banner-actions">
            <a href="/guru" class="sticky-banner-cta">{presensiReminder.cta}</a>
            <button
              type="button"
              class="sticky-banner-close"
              aria-label="Tutup pengingat presensi"
              onclick={() => (dismissedReminderKey = presensiReminder.key)}
            >
              <Icon name="x" size={16} />
            </button>
          </div>
        </div>
      {/if}
      {@render children()}
    </main>
  </div>
</div>

<JenjangModal />
<TahunModal />
<HelpModal bind:isOpen={showHelpModal} {currentPath} />
<BottomNav {currentPath} {fiturGuru} />

{#if showUpdateToast || $updated}
  <div class="update-toast" role="status">
    <span>Versi sistem terbaru telah tersedia!</span>
    <button type="button" onclick={applyUpdate}>Muat Ulang</button>
  </div>
{/if}

<style>
  .update-toast {
    position: fixed;
    bottom: 24px;
    left: 24px;
    background: #1e293b;
    color: white;
    padding: 12px 18px;
    border-radius: 10px;
    box-shadow: 0 8px 20px rgba(0, 0, 0, 0.18);
    display: flex;
    align-items: center;
    gap: 12px;
    z-index: 9950;
    font-size: 14px;
    font-weight: 500;
  }
  .update-toast button {
    background: #16a34a;
    color: white;
    border: none;
    padding: 6px 12px;
    border-radius: 6px;
    cursor: pointer;
    font-weight: 700;
  }
  @media (max-width: 768px) {
    .update-toast {
      bottom: 84px;
      left: 50%;
      transform: translateX(-50%);
      width: calc(100% - 24px);
      justify-content: space-between;
    }
  }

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
  .sticky-presensi-banner {
    position: sticky;
    top: 0.75rem;
    z-index: 40;
    margin-bottom: 1rem;
    padding: 0.75rem 1rem;
    border-radius: 0.85rem;
    background: #fffbeb;
    border: 1px solid #fde68a;
    color: #92400e;
    box-shadow: 0 6px 16px -4px rgba(217, 119, 6, 0.16);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.85rem;
    flex-wrap: wrap;
  }
  .sticky-banner-content {
    display: flex;
    align-items: center;
    gap: 0.65rem;
    flex: 1;
    min-width: 220px;
  }
  .sticky-banner-icon {
    width: 32px;
    height: 32px;
    border-radius: 8px;
    background: #fef3c7;
    color: #d97706;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }
  .sticky-banner-text {
    font-size: 0.875rem;
    line-height: 1.35;
  }
  .sticky-banner-actions {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .sticky-banner-cta {
    background: #d97706;
    color: #ffffff;
    text-decoration: none;
    padding: 0.42rem 0.85rem;
    border-radius: 0.5rem;
    font-size: 0.8rem;
    font-weight: 700;
    white-space: nowrap;
  }
  .sticky-banner-cta:hover {
    background: #b45309;
  }
  .sticky-banner-close {
    background: transparent;
    border: none;
    color: #b45309;
    cursor: pointer;
    padding: 0.3rem;
    border-radius: 6px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }
  .sticky-banner-close:hover {
    background: #fef3c7;
  }
  .mobile-overlay {
    display: none;
  }
  @media (max-width: 768px) {
    .layout-wrapper,
    .layout-wrapper.sidebar-closed {
      padding-left: 0 !important;
    }
    .content-area {
      padding: 1rem;
      padding-bottom: 100px;
    }
    .mobile-overlay {
      display: block;
      position: fixed;
      inset: 0;
      background: rgba(15, 23, 42, 0.45);
      backdrop-filter: blur(2px);
      z-index: 100;
    }
  }
</style>
