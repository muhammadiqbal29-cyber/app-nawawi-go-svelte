<script>
  import { onMount, onDestroy } from 'svelte';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { modalStore } from '$lib/modal.svelte.js';
  import {
    getPushState,
    subscribeToPresensiPush,
    unsubscribeFromPresensiPush
  } from '$lib/pushNotifications.js';
  
  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let loading = $state(true);
  let actionLoading = $state(false);
  let errorMsg = $state('');
  let successMsg = $state('');
  let showCoords = $state(false);

  // Status Hari Ini
  let todayRecord = $state(null);
  let hasCheckedIn = $derived(todayRecord && todayRecord.waktu_masuk);
  let hasCheckedOut = $derived(todayRecord && todayRecord.waktu_pulang);

  let currentJam = $state('--:--:--');
  let currentTanggal = $state('');
  let clockInterval = null;

  // Lokasi Presensi (Konfigurasi)
  let allowedLocations = $state([]);

  // Pengingat Notifikasi Web Push (VAPID)
  let pushState = $state(null);
  let pushLoading = $state(true);
  let pushActionLoading = $state(false);
  let pushError = $state('');
  let pushInfo = $state('');

  function handlePushEvent() {
    refreshPushState();
  }

  onMount(async () => {
    startClock();
    if (typeof window !== 'undefined') {
      window.addEventListener('siakad-push-updated', handlePushEvent);
    }
    await Promise.all([fetchTodayStatus(), fetchKonfigurasi(), refreshPushState()]);
  });

  onDestroy(() => {
    if (clockInterval) {
      clearInterval(clockInterval);
      clockInterval = null;
    }
    if (typeof window !== 'undefined') {
      window.removeEventListener('siakad-push-updated', handlePushEvent);
    }
  });

  async function refreshPushState() {
    pushLoading = true;
    try {
      pushState = await getPushState(apiUrl);
    } catch {
      // Abaikan kegagalan sinkronisasi status push
    } finally {
      pushLoading = false;
    }
  }

  async function togglePushReminder() {
    pushError = '';
    pushInfo = '';
    pushActionLoading = true;
    try {
      if (pushState?.localSubscribed) {
        await unsubscribeFromPresensiPush(apiUrl);
        pushInfo = 'Pengingat notifikasi di perangkat ini dinonaktifkan.';
      } else {
        await subscribeToPresensiPush(apiUrl, pushState?.publicKey || '');
        pushInfo = 'Pengingat notifikasi berhasil diaktifkan! HP akan berbunyi saat jam masuk/pulang.';
      }
      await refreshPushState();
    } catch (e) {
      pushError = e.message || 'Gagal mengatur notifikasi perangkat.';
    } finally {
      pushActionLoading = false;
    }
  }

  function updateClock() {
    const now = new Date();
    currentJam = now.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
    currentTanggal = now.toLocaleDateString('id-ID', { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' });
  }

  function startClock() {
    updateClock();
    clockInterval = setInterval(updateClock, 1000);
  }

  async function fetchWithAuth(url, options = {}) {
    const token = localStorage.getItem('token');
    const headers = { ...options.headers };
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }
    const res = await fetch(url, {
      ...options,
      credentials: 'include',
      headers
    });
    if (res.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('siakad_role');
      window.location.href = '/login';
    }
    return res;
  }

  async function fetchTodayStatus() {
    loading = true;
    errorMsg = '';
    try {
      const res = await fetchWithAuth(`${apiUrl}/api/guru/me/presensi/hari-ini`);
      if (res.ok) {
        const data = await res.json();
        // Backend sekarang hanya mengembalikan 1 objek untuk hari ini (jika ada), atau null
        todayRecord = data;
      } else {
        todayRecord = null;
      }
    } catch (e) {
      errorMsg = "Gagal memuat status presensi.";
    } finally {
      loading = false;
    }
  }

  async function fetchKonfigurasi() {
    try {
      const res = await fetchWithAuth(`${apiUrl}/api/guru/me/presensi/konfigurasi`);
      if (res.ok) {
        const data = await res.json();
        allowedLocations = [data];
      }
    } catch (e) {
      console.warn("Gagal memuat lokasi", e);
    }
  }

  function getGeolocation() {
    return new Promise((resolve, reject) => {
      if (!navigator.geolocation) {
        reject(new Error("Peramban Anda tidak mendukung GPS / Geolocation."));
        return;
      }
      navigator.geolocation.getCurrentPosition(resolve, reject, {
        enableHighAccuracy: true,
        timeout: 10000,
        maximumAge: 0
      });
    });
  }

  async function handleAbsen(type) {
    if (type === 'pulang') {
      const confirmed = await modalStore.show({
        title: 'Konfirmasi Absen Pulang',
        message: 'Catat absen pulang sekarang? Setelah absen pulang tercatat, presensi hari ini dianggap selesai.',
        confirmText: 'Ya, Absen Pulang',
        cancelText: 'Batal',
        variant: 'warning'
      });
      if (!confirmed) return;
    }

    errorMsg = '';
    successMsg = '';
    actionLoading = true;

    try {
      // 1. Minta Izin Lokasi
      const position = await getGeolocation();
      
      const payload = {
        latitude: position.coords.latitude,
        longitude: position.coords.longitude,
        accuracy: position.coords.accuracy,
        speed: position.coords.speed !== null ? position.coords.speed : undefined,
        heading: position.coords.heading !== null ? position.coords.heading : undefined,
        is_mocked: false // Di web sangat sulit deteksi mock dari JS, kita serahkan ke deteksi speed/accuracy backend
      };

      const endpoint = type === 'masuk' ? '/api/guru/me/presensi/masuk' : '/api/guru/me/presensi/pulang';
      const res = await fetchWithAuth(`${apiUrl}${endpoint}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(payload)
      });

      const text = await res.text();
      let data = {};
      try {
        data = JSON.parse(text);
      } catch (errJson) {
        data = { message: text || 'Terjadi kesalahan pada server (Gagal mem-parsing JSON)' };
      }

      if (!res.ok) {
        throw new Error(data.message || data.error || 'Gagal merekam presensi');
      }

      successMsg = data.message || "Presensi berhasil dicatat!";
      if (data.is_suspicious) {
        errorMsg = "Presensi dicatat, tetapi ditandai sebagai MENCURIGAKAN (Terlalu jauh/Fake GPS/Anomali). Admin akan mereview data Anda.";
        successMsg = ''; // Reset success if suspicious to show warning instead
      }

      await fetchTodayStatus();
      if (typeof window !== 'undefined') {
        window.dispatchEvent(new CustomEvent('siakad-presensi-updated'));
      }

    } catch (e) {
      if (e.code === 1) { // PERMISSION_DENIED
        errorMsg = "Akses GPS ditolak! Anda harus mengizinkan akses lokasi di browser untuk bisa absen.";
      } else if (e.code === 2) {
        errorMsg = "Sinyal GPS tidak stabil atau tidak tersedia.";
      } else if (e.code === 3) {
        errorMsg = "Waktu pencarian GPS habis (Timeout). Coba ke area terbuka.";
      } else {
        errorMsg = e.message;
      }
    } finally {
      actionLoading = false;
    }
  }
</script>



<div class="page-container">
  <div class="header" style="margin-bottom: 1rem;">
    <div>
      <h2 class="page-title" style="font-size: 1.25rem;">Presensi Kehadiran</h2>
      <p class="page-subtitle" style="font-size: 0.8rem;">Pastikan Anda berada di lingkungan sekolah sebelum absen.</p>
    </div>
  </div>

  <div class="clock-card">
    <div class="time">{currentJam}</div>
    <div class="date">{currentTanggal}</div>
  </div>

  {#if errorMsg}
    <div class="alert error">
      <Icon name="alertTriangle" size={20} />
      <span>{errorMsg}</span>
    </div>
  {/if}

  {#if successMsg}
    <div class="alert success">
      <Icon name="checkCircle" size={20} />
      <span>{successMsg}</span>
    </div>
  {/if}

  {#if loading}
    <div class="loading-state">
      <Icon name="refreshCw" size={24} class="spin" />
      <p>Memeriksa status presensi hari ini...</p>
    </div>
  {:else}
    <div class="attendance-card">
      <h2 class="section-title">Status Hari Ini</h2>
      
      <div class="status-grid">
        <div class="status-box">
          <div class="sb-label">Absen Masuk</div>
          <div class="sb-value {hasCheckedIn ? 'text-green' : 'text-gray'}">
            {#if hasCheckedIn}
              {todayRecord.waktu_masuk}
            {:else}
              --:--
            {/if}
          </div>
        </div>
        <div class="status-box">
          <div class="sb-label">Absen Pulang</div>
          <div class="sb-value {hasCheckedOut ? 'text-green' : 'text-gray'}">
            {#if hasCheckedOut}
              {todayRecord.waktu_pulang}
            {:else}
              --:--
            {/if}
          </div>
        </div>
      </div>

      <div class="action-buttons">
        {#if hasCheckedOut}
          <div class="finished-state">
            <Icon name="checkCircle" size={48} color="#22c55e" />
            <h3>Presensi Hari Ini Selesai</h3>
            <p>Terima kasih atas dedikasi Anda hari ini. Selamat beristirahat!</p>
          </div>
        {:else}
          <button 
            type="button"
            class="btn-absen {hasCheckedIn ? 'btn-pulang' : 'btn-masuk'}" 
            disabled={actionLoading}
            onclick={() => handleAbsen(hasCheckedIn ? 'pulang' : 'masuk')}
          >
            {#if actionLoading}
              <Icon name="refreshCw" size={24} class="spin" /> Memproses GPS...
            {:else}
              <Icon name={hasCheckedIn ? 'logOut' : 'logIn'} size={24} />
              {hasCheckedIn ? 'Catat Absen Pulang' : 'Catat Absen Masuk'}
            {/if}
          </button>
        {/if}
      </div>
    </div>
  {/if}

  {#if allowedLocations.length > 0}
    <div class="location-info">
      <div class="location-head">
        <div>
          <h3 style="margin: 0 0 0.25rem; display:flex; align-items:center; gap:0.5rem;"><Icon name="mapPin" size={18} /> Area Presensi Aktif</h3>
          <p style="margin: 0;">Radius izin: <strong>{allowedLocations[0].radius_meter} meter</strong> dari titik sekolah.</p>
        </div>
        <button type="button" class="coord-toggle" onclick={() => (showCoords = !showCoords)}>
          {showCoords ? 'Sembunyikan Koordinat' : 'Lihat Koordinat'}
        </button>
      </div>
      {#if showCoords}
        <ul style="margin: 0.75rem 0 0; padding-left: 1.5rem; color: #64748b; font-size: 0.82rem;">
          <li>Latitude: {allowedLocations[0].latitude}</li>
          <li>Longitude: {allowedLocations[0].longitude}</li>
        </ul>
      {/if}
    </div>
  {/if}

  <div class="reminder-card" data-testid="guru-push-reminder-card">
    <div class="reminder-head">
      <div class="reminder-title-group">
        <span class="reminder-icon-badge" class:active={pushState?.localSubscribed}>
          <Icon name={pushState?.localSubscribed ? 'bell' : 'smartphone'} size={18} />
        </span>
        <div>
          <h4 class="reminder-title">Pengingat Notif HP</h4>
          <p class="reminder-desc">
            {#if pushState && !pushState.serverAktif}
              Fitur pengingat otomatis sedang dinonaktifkan oleh admin.
            {:else if pushState?.iosNeedsInstall}
              Untuk iPhone/iPad: ketuk <strong>Bagikan</strong> lalu pilih <strong>Tambahkan ke Layar Utama</strong> agar notifikasi bisa masuk.
            {:else if pushState?.localSubscribed}
              Aktif untuk jadwal masuk ({pushState.jamMasuk}) &amp; pulang ({pushState.jamPulang}).
            {:else if pushState?.permission === 'denied'}
              Izin notifikasi diblokir browser. Izinkan notifikasi di pengaturan situs.
            {:else}
              Aktifkan notifikasi otomatis saat jam masuk ({pushState?.jamMasuk || '07:00'}) &amp; pulang ({pushState?.jamPulang || '16:00'}).
            {/if}
          </p>
        </div>
      </div>

      {#if !pushLoading && pushState && pushState.serverAktif && !pushState.iosNeedsInstall && pushState.supported && pushState.permission !== 'denied'}
        <button
          type="button"
          class={pushState.localSubscribed ? 'btn-push-off' : 'btn-push-on'}
          onclick={togglePushReminder}
          disabled={pushActionLoading}
        >
          {#if pushActionLoading}
            Memproses...
          {:else if pushState.localSubscribed}
            Matikan Notif
          {:else}
            Aktifkan Notif
          {/if}
        </button>
      {:else if !pushLoading && pushState && !pushState.supported && !pushState.iosNeedsInstall}
        <span class="push-chip">Browser tidak mendukung</span>
      {/if}
    </div>

    {#if pushError}
      <p class="push-feedback error">{pushError}</p>
    {/if}
    {#if pushInfo}
      <p class="push-feedback success">{pushInfo}</p>
    {/if}
  </div>
</div>

<style>
  .page-container {
    max-width: 100%;
    margin: 0 auto;
    padding-bottom: 1rem;
  }
  .header {
    text-align: center;
    margin-bottom: 2rem;
  }
  .page-title {
    font-size: 1.5rem;
    font-weight: 800;
    color: var(--color-text-main, #1e293b);
    margin: 0 0 0.25rem 0;
  }
  .page-subtitle {
    font-size: 0.9rem;
    color: var(--color-text-muted, #64748b);
    margin: 0;
  }

  .clock-card {
    background: linear-gradient(135deg, #0ea5e9, #2563eb);
    color: white;
    border-radius: 1rem;
    padding: 2rem;
    text-align: center;
    margin-bottom: 2rem;
    box-shadow: 0 4px 15px -3px rgba(14, 165, 233, 0.4);
  }
  .time {
    font-size: 3.5rem;
    font-weight: 800;
    line-height: 1;
    font-variant-numeric: tabular-nums;
    letter-spacing: 2px;
  }
  .date {
    margin-top: 0.5rem;
    font-size: 1.1rem;
    opacity: 0.9;
  }

  .alert {
    padding: 1rem;
    border-radius: 0.5rem;
    margin-bottom: 1.5rem;
    display: flex;
    align-items: flex-start;
    gap: 0.75rem;
    font-size: 0.95rem;
    line-height: 1.4;
  }
  .alert.error {
    background: #fef2f2;
    border: 1px solid #fecaca;
    color: #b91c1c;
  }
  .alert.success {
    background: #f0fdf4;
    border: 1px solid #bbf7d0;
    color: #15803d;
  }

  .attendance-card {
    background: var(--color-surface, #fff);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 1rem;
    padding: 2rem;
    box-shadow: 0 1px 3px rgba(0,0,0,0.05);
    text-align: center;
  }
  .section-title {
    font-size: 1.1rem;
    font-weight: 700;
    margin: 0 0 1.5rem 0;
    color: var(--color-text-main, #1e293b);
  }

  .status-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1rem;
    margin-bottom: 2rem;
  }
  .status-box {
    background: var(--color-bg-body, #f8fafc);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.75rem;
    padding: 1rem;
  }
  .sb-label {
    font-size: 0.85rem;
    color: var(--color-text-muted, #64748b);
    text-transform: uppercase;
    letter-spacing: 1px;
    margin-bottom: 0.5rem;
  }
  .sb-value {
    font-size: 1.8rem;
    font-weight: 800;
  }
  .text-green { color: #22c55e; }
  .text-gray { color: #cbd5e1; }

  .btn-absen {
    width: 100%;
    padding: 1.5rem;
    border: none;
    border-radius: 1rem;
    font-size: 1.25rem;
    font-weight: 800;
    color: white;
    cursor: pointer;
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 0.75rem;
    transition: all 0.2s;
    box-shadow: 0 4px 6px -1px rgba(0,0,0,0.1);
  }
  .btn-absen:active:not(:disabled) {
    transform: scale(0.98);
  }
  .btn-absen:disabled {
    opacity: 0.7;
    cursor: not-allowed;
    background: #94a3b8 !important;
  }
  .btn-masuk {
    background: linear-gradient(135deg, #22c55e, #16a34a);
  }
  .btn-masuk:hover:not(:disabled) {
    box-shadow: 0 10px 15px -3px rgba(34, 197, 94, 0.4);
  }
  .btn-pulang {
    background: linear-gradient(135deg, #ef4444, #dc2626);
  }
  .btn-pulang:hover:not(:disabled) {
    box-shadow: 0 10px 15px -3px rgba(239, 68, 68, 0.4);
  }

  .finished-state {
    padding: 2rem;
    background: #f0fdf4;
    border: 1px dashed #22c55e;
    border-radius: 1rem;
    color: #15803d;
  }
  .finished-state h3 {
    margin: 1rem 0 0.5rem 0;
    font-size: 1.2rem;
  }
  .finished-state p {
    margin: 0;
    font-size: 0.9rem;
    opacity: 0.9;
  }

  .location-info {
    margin-top: 2rem;
    padding: 1.25rem 1.5rem;
    background: var(--color-bg-body, #f8fafc);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 1rem;
    font-size: 0.9rem;
  }
  .location-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    flex-wrap: wrap;
  }
  .coord-toggle {
    background: white;
    border: 1px solid #cbd5e1;
    color: #475569;
    padding: 0.35rem 0.7rem;
    border-radius: 0.5rem;
    font-size: 0.78rem;
    font-weight: 600;
    cursor: pointer;
  }

  .reminder-card {
    margin-top: 1rem;
    padding: 1rem 1.25rem;
    background: var(--color-surface, #ffffff);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 1rem;
  }
  .reminder-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    flex-wrap: wrap;
  }
  .reminder-title-group {
    display: flex;
    align-items: flex-start;
    gap: 0.75rem;
    flex: 1;
    min-width: 220px;
  }
  .reminder-icon-badge {
    width: 36px;
    height: 36px;
    border-radius: 10px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background: #eff6ff;
    color: #0284c7;
    flex-shrink: 0;
  }
  .reminder-icon-badge.active {
    background: #dcfce7;
    color: #15803d;
  }
  .reminder-title {
    margin: 0;
    font-size: 0.92rem;
    font-weight: 700;
    color: var(--color-text-main, #1e293b);
  }
  .reminder-desc {
    margin: 0.2rem 0 0;
    font-size: 0.8rem;
    color: var(--color-text-muted, #64748b);
    line-height: 1.4;
  }
  .btn-push-on {
    background: #0ea5e9;
    color: white;
    border: none;
    padding: 0.5rem 0.9rem;
    border-radius: 0.6rem;
    font-size: 0.82rem;
    font-weight: 700;
    cursor: pointer;
    white-space: nowrap;
  }
  .btn-push-on:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
  .btn-push-off {
    background: #f1f5f9;
    color: #475569;
    border: 1px solid #cbd5e1;
    padding: 0.45rem 0.85rem;
    border-radius: 0.6rem;
    font-size: 0.8rem;
    font-weight: 600;
    cursor: pointer;
    white-space: nowrap;
  }
  .push-chip {
    font-size: 0.75rem;
    color: #64748b;
    background: #f1f5f9;
    padding: 0.25rem 0.6rem;
    border-radius: 9999px;
  }
  .push-feedback {
    margin: 0.65rem 0 0;
    font-size: 0.8rem;
    font-weight: 500;
  }
  .push-feedback.error {
    color: #b91c1c;
  }
  .push-feedback.success {
    color: #15803d;
  }

  :global(.spin) {
    animation: spin 1s linear infinite;
  }
  @keyframes spin {
    100% { transform: rotate(360deg); }
  }
</style>
