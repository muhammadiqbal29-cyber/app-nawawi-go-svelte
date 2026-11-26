<script>
  import Icon from '$lib/components/ui/Icon.svelte';
  import { guruState } from '$lib/guruState.svelte.js';
  import { replaceState } from '$app/navigation';
  import { page } from '$app/stores';
  import { untrack, onMount } from 'svelte';
  import { SvelteURLSearchParams } from 'svelte/reactivity';

  let { sekolahId = 1, isV2 = false, isTasmi = false, initialTab = '' } = $props();

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  const validTabs = ['tahfiz', 'tahsin', 'tasmi', 'kelulusan'];
  let currentTab = $state(untrack(() => initialTab || (isTasmi ? 'tasmi' : 'tahfiz')));
  let kelasList = $state([]);
  let loadingKelas = $state(false);
  let error = $state('');

  onMount(() => {
    const tabParam = $page.url.searchParams.get('tab');
    if (tabParam && validTabs.includes(tabParam) && tabParam !== currentTab) {
      currentTab = tabParam;
    }
  });

  // Watch for changes in sekolahId or guruState year/semester
  // We must read these values synchronously so Svelte 5 can track them
  $effect(() => {
    const taId = guruState.activeTahunId;
    const semId = guruState.activeSemesterId;
    const skId = sekolahId;
    if (taId && semId && skId) {
      untrack(() => loadKelas(selectedJenisPenilaian(), taId, semId));
    }
  });

  // OFFLINE-FIRST: Simpan ke localStorage saat ada data
  $effect(() => {
    if (typeof window !== 'undefined' && kelasList.length > 0 && sekolahId) {
      const cacheKey = `siakad_offline_kelas_${sekolahId}_${guruState.activeTahunId}_${guruState.activeSemesterId}_${currentTab}_${isV2 ? 'v2' : 'v1'}`;
      localStorage.setItem(cacheKey, JSON.stringify(kelasList));
    }
  });

  let loadToken = 0;

  async function loadKelas(jenisPenilaian = selectedJenisPenilaian(), taId = guruState.activeTahunId, semId = guruState.activeSemesterId) {
    const reqToken = ++loadToken;
    const versi = isV2 ? 'v2' : 'v1';
    kelasList = [];

    // 0. OFFLINE-FIRST UX (Stale-While-Revalidate)
    if (typeof window !== 'undefined' && sekolahId) {
      const cacheKey = `siakad_offline_kelas_${sekolahId}_${taId}_${semId}_${currentTab}_${versi}`;
      const cached = localStorage.getItem(cacheKey);
      if (cached) {
        try {
          const parsed = JSON.parse(cached);
          if (parsed && parsed.length > 0) {
            kelasList = parsed;
            loadingKelas = false;
          }
        } catch {
          // Abaikan cache korup
        }
      }
    }

    if (kelasList.length === 0) {
      loadingKelas = true;
    }
    error = '';
    try {
      const params = new SvelteURLSearchParams({ jenis_penilaian: jenisPenilaian, versi });
      if (taId) params.append('tahun_ajaran_id', taId);
      if (semId) params.append('semester_id', semId);
      const mapelName = currentTab === 'tasmi' ? 'Ujian Tasmi' : (currentTab === 'tahsin' ? 'Tahsin' : 'Tahfiz');
      params.append('mata_pelajaran', mapelName);
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${sekolahId}/kelas?${params.toString()}`,
        {
          credentials: 'include'
        }
      );
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal memuat data kelas.');
      }
      const data = await res.json();
      if (reqToken !== loadToken) return;
      kelasList = Array.isArray(data) ? data : [];
      await hydrateJumlahSiswa(jenisPenilaian, taId, semId, reqToken);
    } catch (err) {
      if (reqToken === loadToken && kelasList.length === 0) {
        error = err.message || 'Gagal memuat data kelas.';
      }
    } finally {
      if (reqToken === loadToken) {
        loadingKelas = false;
      }
    }
  }

  async function hydrateJumlahSiswa(jenisPenilaian = selectedJenisPenilaian(), taId = guruState.activeTahunId, semId = guruState.activeSemesterId, reqToken = loadToken) {
    const versi = isV2 ? 'v2' : 'v1';
    for (const kelas of kelasList) {
      if (reqToken !== loadToken) return;
      if (Number(kelas.jumlah_siswa || 0) > 0) continue;

      try {
        const checkMapel = currentTab === 'tasmi' ? 'Ujian Tasmi' : (currentTab === 'tahsin' ? 'Tahsin' : 'Tahfiz');
        const params = new SvelteURLSearchParams({
          mata_pelajaran: checkMapel,
          jenis_penilaian: jenisPenilaian,
          rombel: kelas.rombel || '__kosong__',
          versi
        });
        if (taId) params.append('tahun_ajaran_id', taId);
        if (semId) params.append('semester_id', semId);
        
        const res = await fetch(
          `${apiUrl}/api/guru/kelas/${kelas.id}/nilai?${params.toString()}`,
          { credentials: 'include' }
        );
        
        if (!res.ok || reqToken !== loadToken) continue;

        const body = await res.json();
        const jumlahSiswa = (body.siswa || []).length;
        
        kelasList = kelasList.map((item) =>
          String(item.id) === String(kelas.id) && item.rombel === kelas.rombel
            ? { ...item, jumlah_siswa: jumlahSiswa }
            : item
        );
      } catch {
        // Biarkan angka dari endpoint utama jika cek ulang gagal.
      }
      
      // Delay to avoid 429 Too Many Requests
      await new Promise(r => setTimeout(r, 100));
    }
  }

  function changeTab(tab) {
    currentTab = tab;
    if (typeof window !== 'undefined') {
      const url = new URL(window.location.href);
      url.searchParams.set('tab', tab);
      replaceState(url, {});
    }
    loadKelas(tab === 'kelulusan' ? 'kelulusan' : 'semester');
  }

  function selectedJenisPenilaian() {
    return currentTab === 'kelulusan' ? 'kelulusan' : 'semester';
  }

  function getProgress(kelas) {
    const total = Number(kelas.jumlah_siswa || 0);
    const dinilai = Number(kelas.jumlah_dinilai || 0);
    const percent = total > 0 ? Math.min(100, Math.round((dinilai / total) * 100)) : 0;
    return { total, dinilai, percent };
  }

  function kelasLabel(kelas) {
    if (!kelas) return '';
    return `${kelas.tingkat || ''} - ${kelas.nama_kelas || ''}`.trim();
  }

  function jumlahSiswaLabel(total) {
    return `${Number(total || 0)} siswa`;
  }

  function rombelLabel(rombel) {
    return !rombel || rombel === '__kosong__' ? 'Tanpa Rombel' : `Rombel ${rombel}`;
  }

  function cardHref(kelas) {
    const params = new SvelteURLSearchParams({
      kelas: kelasLabel(kelas),
      rombel: kelas.rombel || '__kosong__',
      sekolah_id: String(sekolahId),
      jenis_penilaian: selectedJenisPenilaian()
    });
    if (guruState.activeTahunId) params.append('tahun_ajaran_id', guruState.activeTahunId);
    if (guruState.activeSemesterId) params.append('semester_id', guruState.activeSemesterId);
    let basePath = isV2 ? '/guru/input-nilai/tahfiz-v2' : '/guru/input-nilai/tahfiz';
    if (currentTab === 'tasmi') {
      basePath = isV2 ? '/guru/input-nilai/tasmi-v2' : '/guru/input-nilai/tasmi';
    } else if (currentTab === 'tahsin') {
      basePath = isV2 ? '/guru/input-nilai/tahsin-v2' : '/guru/input-nilai/tahsin';
    } else if (currentTab === 'kelulusan') {
      basePath = isV2 ? '/guru/input-nilai/tahfiz-v2' : '/guru/input-nilai/tahfiz';
    }
    return `${basePath}/kelas/${kelas.id}?${params.toString()}`;
  }
</script>

<div class="page-container">
  <div class="sticky-header">
    <div class="page-header-actions">
      <div>
        <h1 class="page-title">
          {currentTab === 'tasmi'
            ? "Input Nilai Tasmi'"
            : currentTab === 'tahsin'
              ? 'Input Nilai Tahsin'
              : currentTab === 'kelulusan'
                ? 'Input Nilai Lulus Sekolah'
                : 'Input Nilai Tahfiz'}
        </h1>
      </div>
    </div>

    {#if error}
      <div class="alert-error">{error}</div>
    {/if}

    <div class="tabs-header card-tabs" role="tablist" aria-label="Jenis ujian Al-Qur'an">
      <button
        type="button"
        role="tab"
        aria-selected={currentTab === 'tahfiz'}
        class="tab-btn"
        class:active={currentTab === 'tahfiz'}
        onclick={() => changeTab('tahfiz')}
      >
        Ujian Tahfiz
      </button>
      <button
        type="button"
        role="tab"
        aria-selected={currentTab === 'tahsin'}
        class="tab-btn"
        class:active={currentTab === 'tahsin'}
        onclick={() => changeTab('tahsin')}
      >
        Ujian Tahsin
      </button>
      <button
        type="button"
        role="tab"
        aria-selected={currentTab === 'tasmi'}
        class="tab-btn"
        class:active={currentTab === 'tasmi'}
        onclick={() => changeTab('tasmi')}
      >
        Ujian Tasmi'
      </button>
      <button
        type="button"
        role="tab"
        aria-selected={currentTab === 'kelulusan'}
        class="tab-btn"
        class:active={currentTab === 'kelulusan'}
        onclick={() => changeTab('kelulusan')}
      >
        Ujian Lulus Sekolah
      </button>
    </div>
  </div>

    <div class="kelas-section">
      <div class="section-heading">
        <div>
          <h2>Pilih Kelas</h2>
        </div>
        <div class="selected-info">
          {#if loadingKelas}
            Memuat kelas...
          {:else}
            {kelasList.length} rombel tersedia
          {/if}
        </div>
      </div>

      {#if loadingKelas}
        <div class="kelas-loading">Memuat data kelas...</div>
      {:else if kelasList.length > 0}
        <div class="kelas-grid" aria-label="Daftar kelas">
          {#each kelasList as kelas (kelas.id + kelas.rombel)}
            {@const prog = getProgress(kelas)}
            <a href={cardHref(kelas)} class="kelas-card">
              <div class="kelas-icon tingkat-{kelas.tingkat}">
                {kelas.tingkat || 'X'}
              </div>
              <div class="kelas-card-text">
                <div class="kelas-title-row">
                  <span class="kelas-name">{kelasLabel(kelas)}</span>
                  <span class="kelas-rombel">{rombelLabel(kelas.rombel)}</span>
                </div>
                
                {#if typeof kelas.jumlah_dinilai === 'number' || currentTab === 'tahfiz' || currentTab === 'kelulusan' || currentTab === 'tahsin' || currentTab === 'tasmi'}
                  <div class="kelas-progress-box">
                    <div class="progress-bar-track">
                      <div
                        class="progress-bar-fill"
                        class:fill-done={prog.percent === 100 && prog.total > 0}
                        style="width: {prog.percent}%"
                      ></div>
                    </div>
                    <div class="progress-info-row">
                      <span class="progress-ratio">
                        <strong>{prog.dinilai}</strong>/{prog.total} siswa dinilai
                      </span>
                      <span class="progress-percent-badge" class:badge-done={prog.percent === 100 && prog.total > 0}>
                        {prog.percent}%
                      </span>
                    </div>
                  </div>
                {:else}
                  <span class="kelas-count">{jumlahSiswaLabel(kelas.jumlah_siswa)}</span>
                {/if}
              </div>
              <Icon name="chevronRight" size={18} class="kelas-arrow" />
            </a>
          {/each}
        </div>
      {:else}
        <div class="kelas-loading">
          {currentTab === 'kelulusan'
            ? 'Belum ada kelas yang dikonfigurasi untuk ujian lulus sekolah.'
            : 'Belum ada kelas tersedia.'}
        </div>
      {/if}
    </div>
</div>

<style>
  .page-container {
    display: flex;
    flex-direction: column;
    width: 100%;
    padding-bottom: 2rem;
  }

  .page-header-actions {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
    margin-bottom: 1.5rem;
  }

  .page-title {
    margin: 0;
    font-size: 1.5rem;
    color: var(--color-text, #1e293b);
    font-weight: 700;
  }

  .page-subtitle {
    margin: 0.25rem 0 0;
    font-size: 0.9rem;
    color: var(--color-text-muted, #64748b);
  }

  .card-tabs {
    display: inline-flex;
    align-self: flex-start;
    max-width: 100%;
    overflow-x: auto;
    background-color: #f1f5f9;
    border-radius: 999px;
    padding: 0.35rem;
    margin-bottom: 1.5rem;
    border: 1px solid #e2e8f0;
  }

  .tab-btn {
    padding: 0.6rem 1.5rem;
    font-size: 0.9rem;
    font-weight: 600;
    border: none;
    background: transparent;
    color: var(--color-text-muted, #64748b);
    border-radius: 999px;
    cursor: pointer;
    transition: all 0.3s ease;
    font-family: inherit;
    white-space: nowrap;
  }

  .tab-btn.active {
    background-color: white;
    color: var(--color-primary, #4f46e5);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
  }

  .kelas-section {
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1rem;
    margin-bottom: 1rem;
  }

  .section-heading {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 1rem;
    margin-bottom: 1rem;
  }

  .section-heading h2 {
    margin: 0;
    font-size: 1rem;
    font-weight: 800;
    color: #1e293b;
  }

  .selected-info {
    color: #475569;
    font-size: 0.9rem;
    font-weight: 700;
    padding-top: 0.1rem;
    white-space: nowrap;
  }

  .kelas-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.75rem;
  }

  .kelas-card {
    min-height: 88px;
    display: grid;
    grid-template-columns: 48px minmax(0, 1fr) 18px;
    align-items: center;
    gap: 1rem;
    width: 100%;
    padding: 1.25rem;
    border: 1px solid #f1f5f9;
    border-radius: 16px;
    background: #ffffff;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.03);
    color: inherit;
    font-family: inherit;
    text-align: left;
    cursor: pointer;
    text-decoration: none;
    transition: all 0.3s ease;
  }

  .kelas-card:hover {
    border-color: #e0e7ff;
    box-shadow: 0 10px 25px rgba(79, 70, 229, 0.08);
    transform: translateY(-2px);
  }

  .kelas-icon {
    width: 48px;
    height: 48px;
    border-radius: 14px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background: #f0f9ff;
    color: #0284c7;
    font-weight: 800;
    font-size: 15px;
  }
  
  .kelas-icon.tingkat-VII, .kelas-icon.tingkat-7 {
    background: #e6f7ec;
    color: #0b7c3d;
  }
  
  .kelas-icon.tingkat-VIII, .kelas-icon.tingkat-8 {
    background: #eaf2fe;
    color: #2f80ed;
  }
  
  .kelas-icon.tingkat-IX, .kelas-icon.tingkat-9 {
    background: #fef2e6;
    color: #f2994a;
  }

  .kelas-card-text {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .kelas-title-row {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 0.5rem;
    flex-wrap: wrap;
  }

  .kelas-name {
    color: #1e293b;
    font-size: 0.92rem;
    font-weight: 800;
    overflow-wrap: anywhere;
  }

  .kelas-count {
    color: #64748b;
    font-size: 0.82rem;
    font-weight: 700;
  }

  .kelas-rombel {
    color: #0369a1;
    font-size: 0.9rem;
    font-weight: 700;
  }

  /* BAR PROGRESS KELAS */
  .kelas-progress-box {
    margin-top: 0.35rem;
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
  }

  .progress-bar-track {
    width: 100%;
    height: 7px;
    background: #e2e8f0;
    border-radius: 9999px;
    overflow: hidden;
  }

  .progress-bar-fill {
    height: 100%;
    background: linear-gradient(90deg, #10b981 0%, #059669 100%);
    border-radius: 9999px;
    transition: width 0.4s cubic-bezier(0.4, 0, 0.2, 1);
  }

  .progress-bar-fill.fill-done {
    background: #10b981;
  }

  .progress-info-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 0.8rem;
    color: #64748b;
  }

  .progress-ratio strong {
    color: #0f172a;
    font-weight: 700;
  }

  .progress-percent-badge {
    font-size: 0.72rem;
    font-weight: 700;
    padding: 1px 7px;
    border-radius: 9999px;
    background: #f1f5f9;
    color: #475569;
    letter-spacing: 0.01em;
  }

  .progress-percent-badge.badge-done {
    background: #dcfce7;
    color: #15803d;
  }

  .kelas-card :global(.kelas-arrow) {
    color: #94a3b8;
  }

  .kelas-loading {
    color: #64748b;
    font-size: 0.9rem;
    font-weight: 700;
    border: 1px dashed #cbd5e1;
    border-radius: 8px;
    padding: 0.85rem 1rem;
    background: #f8fafc;
  }

  .alert-error {
    margin-bottom: 1rem;
    padding: 0.75rem 1rem;
    border-radius: 8px;
    font-size: 0.875rem;
    font-weight: 700;
    background: #fef2f2;
    color: #dc2626;
    border: 1px solid #fecaca;
  }

  @media (max-width: 720px) {
    .sticky-header {
      position: sticky;
      top: 75px; /* Offset to stick below Header.svelte */
      z-index: 40;
      background: transparent;
      padding: 0;
      margin: 0 0 1rem 0;
    }
    .page-header-actions,
    .section-heading {
      flex-direction: column;
      align-items: stretch;
    }

    .selected-info {
      white-space: normal;
    }

    .kelas-grid {
      grid-template-columns: 1fr;
    }

    .card-tabs {
      display: flex;
      width: 100%;
      overflow-x: auto;
      scrollbar-width: none; /* Firefox */
      -ms-overflow-style: none; /* IE/Edge */
      
      background: transparent;
      border: none;
      padding: 0;
      gap: 8px;
      margin-bottom: 1rem;
    }
    .card-tabs::-webkit-scrollbar {
      display: none; /* Safari/Chrome */
    }
    
    .tab-btn {
      padding: 9px 14px;
      border-radius: 12px;
      font-size: 12.5px;
      background: var(--color-surface, #fff);
      border: 1px solid var(--color-border, #e2e8f0);
      box-shadow: none;
    }
    
    .tab-btn.active {
      background: var(--color-text-main, #1e293b);
      border-color: var(--color-text-main, #1e293b);
      color: #fff;
      box-shadow: none;
    }
  }
</style>
