<script>
  import { goto } from '$app/navigation';
  import { untrack } from 'svelte';
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { guruState } from '$lib/guruState.svelte.js';
  import { auth } from '$lib/auth.svelte.js';
  import {
    extractApiError,
    normalizeDiniyahRow,
    resolveAnalitikAccess
  } from '$lib/diniyahAnalitik.js';
  import { safeSetOfflineCache } from '$lib/offlineCacheStorage.js';
  import AnalitikDiniyahTab from '$lib/components/analitik/AnalitikDiniyahTab.svelte';
  import AnalitikAlquranGabunganTab from '$lib/components/analitik/AnalitikAlquranGabunganTab.svelte';
  import AnalitikTahsinTab from '$lib/components/analitik/AnalitikTahsinTab.svelte';
  import AnalitikTahfizTab from '$lib/components/analitik/AnalitikTahfizTab.svelte';
  import AnalitikKeseharianTab from '$lib/components/analitik/AnalitikKeseharianTab.svelte';
  import AnalitikOAADrawer from '$lib/components/analitik/AnalitikOAADrawer.svelte';
  import AnalitikPanduanModal from '$lib/components/analitik/AnalitikPanduanModal.svelte';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  const tabMetaMap = {
    diniyah: { key: 'diniyah', label: 'Diniyah', icon: 'book', color: '#4338CA' },
    alquran: { key: 'alquran', label: "Al-Qur'an (Gabungan)", icon: 'barChart2', color: '#047857' },
    tahsin: { key: 'tahsin', label: 'Tahsin', icon: 'bookOpen', color: '#0F766E' },
    tahfiz: { key: 'tahfiz', label: "Tahfiz & Tasmi'", icon: 'award', color: '#B45309' },
    keseharian: { key: 'keseharian', label: 'Keseharian', icon: 'smile', color: '#6D28D9' }
  };

  let selectedSekolah = $derived(
    guruState.sekolahList.find((s) => s.id == guruState.activeSekolahId) || null
  );
  let accessStatus = $derived(
    resolveAnalitikAccess(selectedSekolah, guruState.aksesMap, auth.role)
  );
  let aksesLoaded = $derived(accessStatus.aksesLoaded);
  let hasAnyAnalitik = $derived(accessStatus.hasAnyAnalitik);

  let meta = $state(null);
  let loadingMeta = $state(false);
  let selectedRombelKey = $state('all');
  let activeTab = $state('diniyah');

  // Data per modul (di-cache di memori + localStorage agar pindah tab 0 kuota)
  let diniyahRows = $state([]);
  let diniyahLoading = $state(false);
  let diniyahError = $state('');

  let alquranData = $state(null);
  let alquranLoading = $state(false);
  let alquranError = $state('');

  let tahsinData = $state(null);
  let tahsinLoading = $state(false);
  let tahsinError = $state('');

  let tahfizSubmodul = $state('semester');
  let tahfizTahap = $state(0);
  let tahfizData = $state(null);
  let tahfizLoading = $state(false);
  let tahfizError = $state('');

  let keseharianData = $state(null);
  let keseharianLoading = $state(false);
  let keseharianError = $state('');

  // Drawer OAA & Panduan Raker
  let oaaOpen = $state(false);
  let oaaSiswaId = $state(null);
  let panduanOpen = $state(false);

  let metaToken = 0;
  let tabToken = 0;
  const memCache = Object.create(null);

  let allowedModules = $derived.by(() => {
    const serverMods = Array.isArray(meta?.allowed_modules) ? meta.allowed_modules : null;
    if (serverMods && serverMods.length > 0) {
      return serverMods.filter((m) => accessStatus.moduleSet[m]);
    }
    return accessStatus.allowedModules;
  });

  let hasCombinedAlquran = $derived(
    allowedModules.includes('tahsin') &&
      allowedModules.includes('tahfiz') &&
      meta?.combined_alquran !== false
  );

  let visibleTabKeys = $derived.by(() => {
    const order = [];
    if (allowedModules.includes('diniyah')) order.push('diniyah');
    if (hasCombinedAlquran) order.push('alquran');
    if (allowedModules.includes('tahsin')) order.push('tahsin');
    if (allowedModules.includes('tahfiz')) order.push('tahfiz');
    if (allowedModules.includes('keseharian')) order.push('keseharian');
    return order;
  });

  let rombelFilterParts = $derived.by(() => {
    if (!selectedRombelKey || selectedRombelKey === 'all') {
      return { kelasId: 0, rombel: '' };
    }
    if (selectedRombelKey.startsWith('kelas:')) {
      const kId = parseInt(selectedRombelKey.slice(6), 10) || 0;
      return { kelasId: kId, rombel: '' };
    }
    const idx = selectedRombelKey.indexOf(':');
    if (idx === -1) return { kelasId: 0, rombel: '' };
    const kId = parseInt(selectedRombelKey.slice(0, idx), 10) || 0;
    const rb = selectedRombelKey.slice(idx + 1);
    return { kelasId: kId, rombel: rb || '__kosong__' };
  });

  // Opsi angkatan/tingkat yang memiliki >1 rombel untuk filter gabungan satu tingkat
  let angkatanFilterOptions = $derived.by(() => {
    const map = Object.create(null);
    for (const rb of meta?.kelas_rombels || []) {
      const key = String(rb.kelas_id || 0);
      if (!key || key === '0') continue;
      if (!map[key]) {
        map[key] = {
          key: `kelas:${rb.kelas_id}`,
          kelas_id: rb.kelas_id,
          tingkat: rb.tingkat || 'Kelas',
          tingkat_level: Number(rb.tingkat_level) || 0,
          total_siswa: 0,
          rombel_count: 0
        };
      }
      map[key].total_siswa += Number(rb.total_siswa) || 0;
      map[key].rombel_count++;
    }
    return Object.values(map)
      .filter((a) => a.rombel_count > 1)
      .sort((a, b) => a.tingkat_level - b.tingkat_level || a.tingkat.localeCompare(b.tingkat));
  });

  function clearAllTabData() {
    meta = null;
    selectedRombelKey = 'all';
    diniyahRows = [];
    diniyahError = '';
    alquranData = null;
    alquranError = '';
    tahsinData = null;
    tahsinError = '';
    tahfizData = null;
    tahfizError = '';
    keseharianData = null;
    keseharianError = '';
  }

  // Pastikan activeTab selalu berada dalam daftar tab yang tersedia.
  $effect(() => {
    const tabs = visibleTabKeys;
    if (tabs.length > 0 && !tabs.includes(activeTab)) {
      activeTab = tabs[0];
    }
  });

  // Muat metadata ketika sekolah atau periode berubah.
  $effect(() => {
    const sekolahId = guruState.activeSekolahId;
    const taId = guruState.activeTahunId;
    const semId = guruState.activeSemesterId;
    const canView = hasAnyAnalitik && aksesLoaded;

    if (!sekolahId || !canView) {
      metaToken++;
      tabToken++;
      untrack(() => {
        clearAllTabData();
        loadingMeta = false;
      });
      return;
    }

    if (Number(taId) > 0 && Number(semId) > 0) {
      untrack(() => {
        clearAllTabData();
        loadMeta(sekolahId, taId, semId);
      });
    }
  });

  // Muat data tab aktif saat tab, periode, atau filter rombel berubah.
  $effect(() => {
    const sekolahId = guruState.activeSekolahId;
    const taId = guruState.activeTahunId;
    const semId = guruState.activeSemesterId;
    const tab = activeTab;
    const rombelKey = selectedRombelKey;
    const sub = tahfizSubmodul;
    const thp = tahfizTahap;
    const tabs = visibleTabKeys;

    if (!sekolahId || !aksesLoaded || !hasAnyAnalitik || Number(taId) <= 0 || Number(semId) <= 0) return;
    if (!tabs.includes(tab)) return;

    untrack(() => loadActiveTab(sekolahId, taId, semId, tab, rombelKey, sub, thp, false));
  });

  function readCache(cacheKey) {
    if (memCache[cacheKey]) return memCache[cacheKey];
    if (typeof window === 'undefined') return null;
    try {
      const raw = localStorage.getItem(cacheKey);
      if (!raw) return null;
      const parsed = JSON.parse(raw);
      memCache[cacheKey] = parsed;
      return parsed;
    } catch {
      return null;
    }
  }

  function writeCache(cacheKey, payload) {
    memCache[cacheKey] = payload;
    try {
      safeSetOfflineCache(cacheKey, JSON.stringify(payload));
    } catch {
      // Abaikan jika JSON tidak dapat diserialisasi
    }
  }

  async function loadMeta(sekolahId, taId, semId, force = false) {
    const reqToken = ++metaToken;
    const cacheKey = `siakad_offline_analitik_meta_${sekolahId}_${taId}_${semId}`;
    if (!force) {
      const cached = readCache(cacheKey);
      if (cached) meta = cached;
    }
    loadingMeta = !meta;

    try {
      const params = new SvelteURLSearchParams();
      params.set('tahun_ajaran_id', String(taId));
      params.set('semester_id', String(semId));
      const res = await fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/analitik/meta?${params.toString()}`, {
        credentials: 'include'
      });
      if (!res.ok) return;
      const payload = await res.json();
      if (reqToken !== metaToken) return;
      meta = payload;
      writeCache(cacheKey, payload);
    } catch {
      // Gunakan fallback cache & akses client jika offline
    } finally {
      if (reqToken === metaToken) loadingMeta = false;
    }
  }

  async function loadActiveTab(sekolahId, taId, semId, tab, rombelKey, submodul, tahap, force = false) {
    const reqToken = ++tabToken;
    const { kelasId, rombel } = rombelFilterParts;

    if (tab === 'diniyah') {
      const cacheKey = `siakad_offline_diniyah_dashboard_${sekolahId}_${taId}_${semId}`;
      if (!force) {
        const cached = readCache(cacheKey);
        if (Array.isArray(cached) && diniyahRows.length === 0) {
          diniyahRows = cached;
        }
      }
      if (!force && diniyahRows.length > 0) return;

      diniyahLoading = true;
      diniyahError = '';
      try {
        const params = new SvelteURLSearchParams();
        params.set('tahun_ajaran_id', String(taId));
        params.set('semester_id', String(semId));
        const res = await fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/dashboard/diniyah?${params.toString()}`, {
          credentials: 'include'
        });
        if (!res.ok) {
          throw new Error(await extractApiError(res, 'Data Diniyah belum berhasil dimuat.'));
        }
        const raw = await res.json();
        if (reqToken !== tabToken) return;
        const normalized = Array.isArray(raw) ? raw.map(normalizeDiniyahRow) : [];
        diniyahRows = normalized;
        writeCache(cacheKey, normalized);
      } catch (err) {
        if (reqToken === tabToken && diniyahRows.length === 0) {
          diniyahError = err?.message || 'Gagal memuat analitik Diniyah.';
        }
      } finally {
        if (reqToken === tabToken) diniyahLoading = false;
      }
      return;
    }

    const querySuffix = `${rombelKey}_${tab === 'tahfiz' ? `${submodul}_${tahap}` : 'base'}`;
    const cacheKey = `siakad_offline_analitik_${tab}_${sekolahId}_${taId}_${semId}_${querySuffix}`;
    const cached = !force ? readCache(cacheKey) : null;

    const tabAdapters = {
      alquran: {
        getData: () => alquranData,
        setData: (v) => (alquranData = v),
        setLoading: (v) => (alquranLoading = v),
        setError: (v) => (alquranError = v)
      },
      tahsin: {
        getData: () => tahsinData,
        setData: (v) => (tahsinData = v),
        setLoading: (v) => (tahsinLoading = v),
        setError: (v) => (tahsinError = v)
      },
      tahfiz: {
        getData: () => tahfizData,
        setData: (v) => (tahfizData = v),
        setLoading: (v) => (tahfizLoading = v),
        setError: (v) => (tahfizError = v)
      },
      keseharian: {
        getData: () => keseharianData,
        setData: (v) => (keseharianData = v),
        setLoading: (v) => (keseharianLoading = v),
        setError: (v) => (keseharianError = v)
      }
    };
    const adapter = tabAdapters[tab];
    if (!adapter) return;

    if (cached) adapter.setData(cached);
    else if (force) adapter.setData(null);
    adapter.setLoading(!cached);
    adapter.setError('');

    try {
      const params = new SvelteURLSearchParams();
      params.set('tahun_ajaran_id', String(taId));
      params.set('semester_id', String(semId));
      if (kelasId > 0) params.set('kelas_id', String(kelasId));
      if (rombel) params.set('rombel', rombel);
      if (tab === 'tahfiz') {
        params.set('submodul', submodul);
        if (submodul === 'tasmi' && tahap > 0) params.set('tahap', String(tahap));
      }

      const endpoint = `${apiUrl}/api/guru/sekolah/${sekolahId}/analitik/${tab}?${params.toString()}`;
      const res = await fetch(endpoint, { credentials: 'include' });
      if (!res.ok) {
        throw new Error(await extractApiError(res, `Data analitik ${tab} belum berhasil dimuat.`));
      }
      const payload = await res.json();
      if (reqToken !== tabToken) return;

      writeCache(cacheKey, payload);
      adapter.setData(payload);
    } catch (err) {
      if (reqToken !== tabToken && cached) return;
      const msg = err?.message || 'Gagal memuat data analitik.';
      if (!adapter.getData()) adapter.setError(msg);
    } finally {
      if (reqToken === tabToken) {
        alquranLoading = false;
        tahsinLoading = false;
        tahfizLoading = false;
        keseharianLoading = false;
      }
    }
  }

  function refreshCurrentView() {
    if (!guruState.activeSekolahId) return;
    loadMeta(guruState.activeSekolahId, guruState.activeTahunId, guruState.activeSemesterId, true);
    loadActiveTab(
      guruState.activeSekolahId,
      guruState.activeTahunId,
      guruState.activeSemesterId,
      activeTab,
      selectedRombelKey,
      tahfizSubmodul,
      tahfizTahap,
      true
    );
  }

  function handleChangeTahfizSubmodul(nextSub, nextTahap) {
    tahfizSubmodul = nextSub;
    tahfizTahap = nextTahap;
  }

  function openOAAForStudent(siswaId = null) {
    oaaSiswaId = siswaId;
    oaaOpen = true;
  }

  let isRefreshing = $derived(
    loadingMeta || diniyahLoading || alquranLoading || tahsinLoading || tahfizLoading || keseharianLoading
  );
</script>

<svelte:head>
  <title>Analitik Terpadu - SIAKAD</title>
</svelte:head>

{#if !guruState.activeSekolahId}
  <div class="empty-state">
    <Icon name="grid" size={48} />
    <h3>Pilih Jenjang Sekolah</h3>
    <p>Silakan pilih jenjang sekolah terlebih dahulu untuk melihat analitik terpadu.</p>
    <button type="button" class="btn-primary" onclick={() => (guruState.showJenjangModal = true)}>
      Pilih Jenjang Sekarang
    </button>
  </div>
{:else if aksesLoaded && !hasAnyAnalitik}
  <div class="empty-state">
    <Icon name="shield" size={48} />
    <h3>Analitik Belum Tersedia</h3>
    <p>
      Jenjang <strong>{selectedSekolah?.nama_sekolah || 'terpilih'}</strong> atau akun Anda belum
      memiliki modul penilaian yang aktif.
    </p>
    <div class="empty-actions">
      <button type="button" class="btn-outline" onclick={() => (guruState.showJenjangModal = true)}>
        Pilih Jenjang Lain
      </button>
      <button type="button" class="btn-primary" onclick={() => goto('/guru')}>
        Kembali ke Beranda
      </button>
    </div>
  </div>
{:else}
  <div class="analitik-shell">
    <header class="terpadu-header">
      <div>
        <div class="school-kicker">
          {selectedSekolah?.nama_sekolah || 'SIAKAD'}
          {#if meta?.total_siswa_aktif != null}
            • <strong>{meta.total_siswa_aktif} Siswa Aktif</strong>
          {/if}
        </div>
        <h1>Analitik Terpadu SIAKAD</h1>
        <p class="header-sub">
          Menampilkan pilar sesuai paket jenjang &amp; izin akun Anda •
          <button type="button" class="inline-switch" onclick={() => (guruState.showTahunModal = true)}>
            {guruState.activeTahunName || 'Pilih TA'}
          </button>
        </p>
      </div>

      <div class="header-controls">
        <select
          class="ctrl-select"
          aria-label="Filter rombel"
          bind:value={selectedRombelKey}
        >
          <option value="all">Semua Kelas &amp; Rombel ({meta?.total_siswa_aktif ?? '-'})</option>
          {#if angkatanFilterOptions.length > 0}
            <optgroup label="Per Angkatan / Kelas">
              {#each angkatanFilterOptions as ang (ang.key)}
                <option value={ang.key}>Kelas {ang.tingkat} — Semua Rombel ({ang.total_siswa} siswa)</option>
              {/each}
            </optgroup>
          {/if}
          <optgroup label="Per Rombel">
            {#each meta?.kelas_rombels || [] as rb (rb.key)}
              <option value={rb.key}>{rb.label} ({rb.total_siswa} siswa)</option>
            {/each}
          </optgroup>
        </select>

        <button type="button" class="btn-panduan" onclick={() => (panduanOpen = true)}>
          <Icon name="helpCircle" size={16} /> Panduan Raker
        </button>

        <button type="button" class="btn-oaa" onclick={() => openOAAForStudent(null)}>
          <Icon name="userCheck" size={16} /> Profil OAA
        </button>

        <button
          type="button"
          class="btn-refresh"
          onclick={refreshCurrentView}
          disabled={isRefreshing}
          aria-label="Muat ulang data analitik"
        >
          <Icon name="refreshCw" size={15} class={isRefreshing ? 'spin' : ''} />
          <span>{isRefreshing ? 'Memuat...' : 'Muat Ulang'}</span>
        </button>
      </div>
    </header>

    <nav class="pillar-tabs" aria-label="Pilar Analitik">
      {#each visibleTabKeys as modKey (modKey)}
        {@const cfg = tabMetaMap[modKey]}
        {#if cfg}
          <button
            type="button"
            class="pillar-tab"
            class:active={activeTab === modKey}
            style="--tab-accent: {cfg.color};"
            onclick={() => (activeTab = modKey)}
          >
            <span class="tab-dot"></span>
            <Icon name={cfg.icon} size={16} />
            <span>{cfg.label}</span>
          </button>
        {/if}
      {/each}
    </nav>

    <section class="tab-stage">
      {#if activeTab === 'diniyah'}
        <AnalitikDiniyahTab
          rows={diniyahRows}
          loading={diniyahLoading}
          error={diniyahError}
          {selectedRombelKey}
          jenjangLabel={selectedSekolah?.jenjang || ''}
          onRetry={refreshCurrentView}
        />
      {:else if activeTab === 'alquran'}
        <AnalitikAlquranGabunganTab
          data={alquranData}
          loading={alquranLoading}
          error={alquranError}
          jenjangLabel={selectedSekolah?.jenjang || ''}
          onOpenOAA={openOAAForStudent}
          onOpenTahsin={() => (activeTab = 'tahsin')}
          onOpenTahfiz={() => (activeTab = 'tahfiz')}
          onRetry={refreshCurrentView}
        />
      {:else if activeTab === 'tahsin'}
        <AnalitikTahsinTab
          data={tahsinData}
          loading={tahsinLoading}
          error={tahsinError}
          jenjangLabel={selectedSekolah?.jenjang || ''}
          {hasCombinedAlquran}
          onOpenOAA={openOAAForStudent}
          onOpenCombined={() => (activeTab = 'alquran')}
          onRetry={refreshCurrentView}
        />
      {:else if activeTab === 'tahfiz'}
        <AnalitikTahfizTab
          data={tahfizData}
          loading={tahfizLoading}
          error={tahfizError}
          submodul={tahfizSubmodul}
          tahap={tahfizTahap}
          jenjangLabel={selectedSekolah?.jenjang || ''}
          {hasCombinedAlquran}
          onChangeSubmodul={handleChangeTahfizSubmodul}
          onOpenOAA={openOAAForStudent}
          onOpenCombined={() => (activeTab = 'alquran')}
          onRetry={refreshCurrentView}
        />
      {:else if activeTab === 'keseharian'}
        <AnalitikKeseharianTab
          data={keseharianData}
          loading={keseharianLoading}
          error={keseharianError}
          jenjangLabel={selectedSekolah?.jenjang || ''}
          onOpenOAA={openOAAForStudent}
          onRetry={refreshCurrentView}
        />
      {/if}
    </section>
  </div>

  <AnalitikOAADrawer
    open={oaaOpen}
    onClose={() => (oaaOpen = false)}
    sekolahId={guruState.activeSekolahId}
    tahunAjaranId={guruState.activeTahunId}
    semesterId={guruState.activeSemesterId}
    kelasId={rombelFilterParts.kelasId}
    rombel={rombelFilterParts.rombel}
    initialSiswaId={oaaSiswaId}
  />

  <AnalitikPanduanModal
    open={panduanOpen}
    onClose={() => (panduanOpen = false)}
    {allowedModules}
  />
{/if}

<style>
  .analitik-shell {
    width: 100%;
    padding-bottom: 2.5rem;
  }
  .terpadu-header {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: flex-end;
    gap: 1rem;
    padding-bottom: 1rem;
    border-bottom: 1px solid #e2e8f0;
    margin-bottom: 1rem;
  }
  .school-kicker {
    font-size: 0.78rem;
    font-weight: 600;
    color: #0f766e;
    margin-bottom: 0.15rem;
  }
  .terpadu-header h1 {
    margin: 0;
    font-size: 1.55rem;
    color: #0f172a;
    line-height: 1.25;
  }
  .header-sub {
    margin: 0.25rem 0 0;
    font-size: 0.84rem;
    color: #64748b;
  }
  .inline-switch {
    border: none;
    background: #f1f5f9;
    color: #0f172a;
    font-weight: 600;
    padding: 0.15rem 0.55rem;
    border-radius: 6px;
    font-size: 0.8rem;
    cursor: pointer;
  }
  .header-controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.55rem;
  }
  .ctrl-select {
    border: 1px solid #cbd5e1;
    background: #ffffff;
    color: #0f172a;
    border-radius: 8px;
    padding: 0.48rem 0.75rem;
    font-size: 0.83rem;
    font-weight: 600;
  }
  .btn-panduan {
    border: 1px solid #c7d2fe;
    background: #eef2ff;
    color: #3730a3;
    border-radius: 8px;
    padding: 0.48rem 0.8rem;
    font-size: 0.82rem;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    cursor: pointer;
  }
  .btn-oaa {
    border: 1px solid #0f766e;
    background: #0f766e;
    color: #ffffff;
    border-radius: 8px;
    padding: 0.48rem 0.85rem;
    font-size: 0.83rem;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    cursor: pointer;
  }
  .btn-refresh {
    border: 1px solid #cbd5e1;
    background: #ffffff;
    color: #334155;
    border-radius: 8px;
    padding: 0.48rem 0.8rem;
    font-size: 0.82rem;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    cursor: pointer;
  }
  .btn-refresh:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .pillar-tabs {
    display: flex;
    flex-wrap: wrap;
    gap: 0.55rem;
    margin-bottom: 1.15rem;
  }
  .pillar-tab {
    border: 1px solid #e2e8f0;
    background: #ffffff;
    color: #475569;
    border-radius: 10px;
    padding: 0.55rem 0.95rem;
    font-size: 0.86rem;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    cursor: pointer;
    transition: all 0.14s ease;
  }
  .pillar-tab .tab-dot {
    width: 8px;
    height: 8px;
    border-radius: 999px;
    background: var(--tab-accent);
  }
  .pillar-tab.active {
    background: var(--tab-accent);
    border-color: var(--tab-accent);
    color: #ffffff;
    box-shadow: 0 3px 10px rgba(15, 23, 42, 0.12);
  }
  .pillar-tab.active .tab-dot {
    background: #ffffff;
  }

  .empty-state {
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 14px;
    padding: 3rem 1.5rem;
    text-align: center;
    color: #64748b;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.6rem;
  }
  .empty-state h3 {
    margin: 0.25rem 0 0;
    color: #0f172a;
  }
  .empty-actions {
    display: flex;
    gap: 0.65rem;
    flex-wrap: wrap;
    justify-content: center;
    margin-top: 0.5rem;
  }
  .btn-primary {
    border: none;
    background: #0f766e;
    color: #ffffff;
    border-radius: 8px;
    padding: 0.55rem 1.05rem;
    font-weight: 600;
    cursor: pointer;
  }
  .btn-outline {
    border: 1px solid #cbd5e1;
    background: #ffffff;
    color: #0f172a;
    border-radius: 8px;
    padding: 0.55rem 1.05rem;
    font-weight: 600;
    cursor: pointer;
  }
</style>
