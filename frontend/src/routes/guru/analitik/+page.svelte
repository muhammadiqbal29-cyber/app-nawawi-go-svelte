<script>
  import Icon from '$lib/components/ui/Icon.svelte';
  import { goto } from '$app/navigation';
  import { guruState } from '$lib/guruState.svelte.js';
  import { auth } from '$lib/auth.svelte.js';
  import {
    extractApiError,
    normalizeDiniyahRow,
    normalizeTingkat,
    resolveDiniyahAccess
  } from '$lib/diniyahAnalitik.js';
  import { untrack } from 'svelte';
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import BarChart from '$lib/components/charts/BarChart.svelte';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let allData = $state([]);
  let loadingData = $state(false);
  let error = $state('');

  let selectedSekolah = $derived(
    guruState.sekolahList.find((s) => s.id == guruState.activeSekolahId) || null
  );
  let accessStatus = $derived(
    resolveDiniyahAccess(selectedSekolah, guruState.aksesMap, auth.role)
  );
  let aksesLoaded = $derived(accessStatus.aksesLoaded);
  let hasDiniyahAccess = $derived(accessStatus.hasDiniyahAccess);

  $effect(() => {
    const sekolahId = guruState.activeSekolahId;
    const taId = guruState.activeTahunId;
    const semId = guruState.activeSemesterId;
    const canView = hasDiniyahAccess && aksesLoaded;

    if (!sekolahId || !canView) {
      allData = [];
      error = '';
      loadingData = false;
      return;
    }
    if (Number(taId) > 0 && Number(semId) > 0) {
      untrack(() => loadData(sekolahId, taId, semId));
    }
  });

  async function loadData(
    sekolahId = guruState.activeSekolahId,
    taId = guruState.activeTahunId,
    semId = guruState.activeSemesterId,
    forceNetwork = false
  ) {
    if (!sekolahId) return;

    allData = [];
    error = '';
    loadingData = true;

    const cacheKey = `siakad_offline_diniyah_dashboard_${sekolahId}_${taId}_${semId}`;
    if (!forceNetwork && typeof window !== 'undefined') {
      const cached = localStorage.getItem(cacheKey);
      if (cached) {
        try {
          const parsed = JSON.parse(cached);
          if (Array.isArray(parsed) && parsed.length > 0) {
            allData = parsed.map(normalizeDiniyahRow);
            loadingData = false;
          }
        } catch {
          localStorage.removeItem(cacheKey);
        }
      }
    }

    try {
      let url = `${apiUrl}/api/guru/sekolah/${sekolahId}/dashboard/diniyah`;
      const params = new SvelteURLSearchParams();
      if (Number(taId) > 0) params.append('tahun_ajaran_id', String(taId));
      if (Number(semId) > 0) params.append('semester_id', String(semId));
      if (params.toString()) {
        url += '?' + params.toString();
      }
      const res = await fetch(url, {
        credentials: 'include'
      });
      if (!res.ok) {
        throw new Error(await extractApiError(res, 'Gagal memuat data analitik.'));
      }
      const data = await res.json();
      if (String(guruState.activeSekolahId) !== String(sekolahId)) return;
      allData = Array.isArray(data) ? data.map(normalizeDiniyahRow) : [];

      if (typeof window !== 'undefined') {
        if (allData.length > 0) {
          localStorage.setItem(cacheKey, JSON.stringify(allData));
        } else {
          localStorage.removeItem(cacheKey);
        }
      }
    } catch (err) {
      if (String(guruState.activeSekolahId) === String(sekolahId) && allData.length === 0) {
        error = err.message || 'Gagal memuat data analitik.';
      }
    } finally {
      if (String(guruState.activeSekolahId) === String(sekolahId)) {
        loadingData = false;
      }
    }
  }

  function getColor(val) {
    if (val >= 90) return '#4ade80';
    if (val >= 80) return '#a3e635';
    if (val >= 70) return '#facc15';
    if (val >= 60) return '#fb923c';
    return '#ef4444';
  }

  const romanOrder = { I: 1, II: 2, III: 3, IV: 4, V: 5, VI: 6, VII: 7, VIII: 8, IX: 9, X: 10, XI: 11, XII: 12 };

  function getTingkatRank(tingkat, rows) {
    const levelRow = rows.find((r) => Number(r.tingkat_level) > 0);
    if (levelRow) return Number(levelRow.tingkat_level);
    const cleaned = String(tingkat || '').trim().toUpperCase();
    const num = parseInt(cleaned, 10);
    if (!isNaN(num)) return num;
    if (romanOrder[cleaned]) return romanOrder[cleaned];
    return 9999;
  }

  let angkatanCharts = $derived.by(() => {
    if (!allData || allData.length === 0) return [];

    const groupedByTingkat = {};
    for (const d of allData) {
      const t = normalizeTingkat(d.tingkat);
      if (!groupedByTingkat[t]) groupedByTingkat[t] = [];
      groupedByTingkat[t].push(d);
    }

    const sortedKeys = Object.keys(groupedByTingkat).sort((a, b) => {
      const ra = getTingkatRank(a, groupedByTingkat[a]);
      const rb = getTingkatRank(b, groupedByTingkat[b]);
      if (ra !== rb) return ra - rb;
      return a.localeCompare(b);
    });

    const result = [];
    for (const tingkat of sortedKeys) {
      const siswaData = groupedByTingkat[tingkat];

      const mapelSums = {};
      const mapelCounts = {};
      for (const s of siswaData) {
        const m = s.mapel || 'Tanpa Mapel';
        if (!mapelSums[m]) {
          mapelSums[m] = 0;
          mapelCounts[m] = 0;
        }
        mapelSums[m] += s.nilai || 0;
        mapelCounts[m]++;
      }

      const chartData = [];
      for (const m of Object.keys(mapelSums).sort((a, b) => a.localeCompare(b))) {
        const avg = mapelSums[m] / mapelCounts[m];
        chartData.push({
          label: m,
          value: parseFloat(avg.toFixed(2)),
          color: getColor(avg)
        });
      }

      result.push({
        tingkat,
        chartData
      });
    }
    return result;
  });
</script>

<svelte:head>
  <title>Analitik AI - SIAKAD</title>
</svelte:head>

{#if !guruState.activeSekolahId}
  <div class="empty-state">
    <Icon name="grid" size={48} />
    <h3>Pilih Jenjang Sekolah</h3>
    <p>Silakan pilih jenjang sekolah terlebih dahulu untuk melihat analitik nilai.</p>
    <button
      type="button"
      class="btn-detail"
      style="margin-top: 1rem;"
      onclick={() => (guruState.showJenjangModal = true)}
    >
      Pilih Jenjang Sekarang
    </button>
  </div>
{:else if aksesLoaded && !hasDiniyahAccess}
  <div class="empty-state">
    <Icon name="shield" size={48} />
    <h3>Analitik Diniyah Tidak Tersedia</h3>
    <p>
      Jenjang <strong>{selectedSekolah?.nama_sekolah || 'terpilih'}</strong> tidak mengaktifkan modul
      Diniyah atau akun Anda belum memiliki izin Analitik pada jenjang ini.
    </p>
    <div style="display: flex; gap: 0.75rem; flex-wrap: wrap; justify-content: center;">
      <button type="button" class="btn-detail" onclick={() => (guruState.showJenjangModal = true)}>
        Pilih Jenjang Lain
      </button>
      <button type="button" class="btn-detail" onclick={() => goto('/guru')}>
        Kembali ke Beranda
      </button>
    </div>
  </div>
{:else}
  {#key guruState.activeSekolahId}
    <div class="page-container">
      <div class="header">
        <div>
          <h1 class="page-title">Analitik Global Diniyah</h1>
          <p class="page-subtitle">
            Komparasi capaian seluruh mata pelajaran Diniyah untuk jenjang
            <strong>{selectedSekolah?.nama_sekolah || ''}</strong>.
          </p>
        </div>
        <div class="filters">
          <div class="select-input">{guruState.activeTahunName}</div>
          <button
            type="button"
            class="btn-detail"
            onclick={() =>
              loadData(guruState.activeSekolahId, guruState.activeTahunId, guruState.activeSemesterId, true)}
            disabled={loadingData}
          >
            <Icon name="refreshCw" size={15} />
            {loadingData ? 'Memuat...' : 'Muat Ulang'}
          </button>
        </div>
      </div>

      {#if error}
        <div class="alert-error">{error}</div>
      {/if}

      <div class="color-legend">
        <div class="legend-item"><div class="legend-box" style="background: #4ade80"></div> 90-100 (Sangat Baik)</div>
        <div class="legend-item"><div class="legend-box" style="background: #a3e635"></div> 80-89 (Baik)</div>
        <div class="legend-item"><div class="legend-box" style="background: #facc15"></div> 70-79 (Cukup)</div>
        <div class="legend-item"><div class="legend-box" style="background: #fb923c"></div> 60-69 (Kurang)</div>
        <div class="legend-item"><div class="legend-box" style="background: #ef4444"></div> &lt;60 (Sangat Kurang)</div>
      </div>

      {#if loadingData && angkatanCharts.length === 0}
        <div class="kelas-loading">Memuat data analitik...</div>
      {:else if angkatanCharts.length > 0}
        {#each angkatanCharts as angkatan (angkatan.tingkat)}
          <div class="chart-card">
            <div class="chart-header">
              <div>
                <h2 class="chart-title">Rata-Rata Nilai Akhir Seluruh Mata Pelajaran</h2>
                <p class="chart-subtitle">Angkatan: <b>Kelas {angkatan.tingkat}</b></p>
              </div>
              <button
                type="button"
                class="btn-detail"
                onclick={() => goto(`/guru/analitik/angkatan/${encodeURIComponent(angkatan.tingkat)}`)}
              >
                Masuk Rincian Kelas {angkatan.tingkat} <Icon name="arrowRight" size={16} />
              </button>
            </div>
            <div style="margin-top: 1.5rem; min-height: 360px;">
              <BarChart data={angkatan.chartData} max={100} />
            </div>
          </div>
        {/each}
      {:else}
        <div class="empty-state">
          <Icon name="inbox" size={48} />
          <h3>Belum Ada Data</h3>
          <p>Belum ada data nilai diniyah pada periode ini di jenjang {selectedSekolah?.nama_sekolah || 'ini'}.</p>
        </div>
      {/if}
    </div>
  {/key}
{/if}

<style>
  .page-container {
    display: flex;
    flex-direction: column;
    width: 100%;
    padding-bottom: 2rem;
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    margin-bottom: 2rem;
    padding-bottom: 1rem;
    border-bottom: 2px solid var(--color-border, #e2e8f0);
    gap: 1rem;
  }

  .page-title {
    margin: 0;
    font-size: 1.8rem;
    color: var(--color-text-main, #1e293b);
    font-weight: 700;
  }

  .page-subtitle {
    margin: 0.25rem 0 0;
    font-size: 0.95rem;
    color: var(--color-text-muted, #64748b);
  }

  .filters {
    display: flex;
    gap: 0.75rem;
    align-items: center;
    flex-wrap: wrap;
  }

  .select-input {
    padding: 0.6rem 1rem;
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.5rem;
    background: var(--color-surface, #ffffff);
    font-weight: 500;
    color: var(--color-text-main, #1e293b);
  }

  .color-legend {
    display: flex;
    gap: 1.5rem;
    margin-bottom: 1.5rem;
    font-size: 0.85rem;
    color: var(--color-text-muted, #64748b);
    flex-wrap: wrap;
    justify-content: flex-end;
  }

  .legend-item {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .legend-box {
    width: 12px;
    height: 12px;
    border-radius: 2px;
  }

  .chart-card {
    background: var(--color-surface, #ffffff);
    padding: 1.5rem;
    border-radius: 0.75rem;
    border: 1px solid var(--color-border, #e2e8f0);
    margin-bottom: 2rem;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  }

  .chart-header {
    margin-bottom: 1rem;
    padding-bottom: 1rem;
    border-bottom: 1px dashed var(--color-border, #e2e8f0);
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
  }

  .chart-title {
    font-size: 1.1rem;
    font-weight: 600;
    color: var(--color-text-main, #1e293b);
    margin: 0;
  }

  .chart-subtitle {
    font-size: 0.85rem;
    color: var(--color-text-muted, #64748b);
    margin-top: 0.25rem;
  }

  .btn-detail {
    background: var(--color-bg-body, #f8fafc);
    border: 1px solid var(--color-border, #e2e8f0);
    padding: 0.55rem 1rem;
    border-radius: 0.5rem;
    cursor: pointer;
    font-weight: 600;
    font-size: 0.85rem;
    transition: all 0.2s;
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    color: var(--color-text-main, #1e293b);
  }

  .btn-detail:hover:not(:disabled) {
    border-color: var(--color-primary, #22c55e);
    color: var(--color-primary, #22c55e);
  }

  .btn-detail:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .kelas-loading {
    color: #64748b;
    font-size: 0.9rem;
    font-weight: 700;
    border: 1px dashed #cbd5e1;
    border-radius: 8px;
    padding: 2rem 1rem;
    background: #f8fafc;
    text-align: center;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 4rem 2rem;
    gap: 1rem;
    color: #64748b;
    background: white;
    border-radius: 1rem;
    border: 1px solid #e2e8f0;
    text-align: center;
  }

  .empty-state h3 {
    margin: 0;
    color: #0f172a;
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

  @media (max-width: 768px) {
    .header {
      flex-direction: column;
      align-items: flex-start;
      gap: 0.75rem;
      padding-bottom: 1rem;
      margin-bottom: 1.5rem;
    }

    .page-title {
      font-size: 1.5rem;
    }

    .filters {
      width: 100%;
    }
    .select-input {
      flex: 1;
      padding: 0.5rem;
      font-size: 0.9rem;
    }

    .color-legend {
      justify-content: flex-start;
    }

    .chart-card {
      padding: 1rem;
      margin-bottom: 1.5rem;
    }
    .chart-header {
      flex-direction: column;
      gap: 0.75rem;
    }
    .btn-detail {
      width: 100%;
      justify-content: center;
    }
  }
</style>
