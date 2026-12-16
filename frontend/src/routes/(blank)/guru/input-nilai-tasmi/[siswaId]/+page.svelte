<script>
  import { SvelteMap, SvelteSet, SvelteURLSearchParams } from 'svelte/reactivity';
  import { onMount, onDestroy } from 'svelte';
  import { goto, beforeNavigate } from '$app/navigation';
  import { page } from '$app/stores';
  import Icon from '$lib/components/ui/Icon.svelte';
  import SyncIndicator from '$lib/components/ui/SyncIndicator.svelte';
  import { syncManager } from '$lib/syncManager.svelte.js';
  import { safeSetOfflineCache } from '$lib/offlineCacheStorage.js';
  import { fetchTahfizMasterConfig } from '$lib/components/guru/alquranMasterCache.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import {
    flushAndLeaveSheet,
    flushDebounceTimers,
    getAckRowStatus,
    getLoadedDetailStatus,
    getPostEnqueueRowStatus,
    isRowBusyStatus,
    isRowSavedTag,
    setupSheetLifecycleListeners
  } from '$lib/components/guru/tahfizSyncHelpers.js';
  import {
    buildDetailSavePayload,
    buildEmptySurahRow,
    clampDynamicScore,
    computeNormalizedHeaderPreview,
    evaluateRowMetrics,
    getCellBounds,
    getRowActiveCols,
    mapDetailToSurahRow,
    normalizeIndicatorList,
    resolveFallbackIndicators
  } from '$lib/components/guru/alquranSheetUtils.js';
  import '$lib/components/guru/AlquranMobileUI.css';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
  const mataPelajaran = 'Ujian Tasmi';

  let siswaId = $derived($page.params.siswaId);
  let namaSiswa = $derived($page.url.searchParams.get('nama') || `Siswa #${siswaId}`);
  let kelas = $derived($page.url.searchParams.get('kelas') || '-');
  let sekolahId = $derived($page.url.searchParams.get('sekolah_id') || '1');
  let kelasId = $derived($page.url.searchParams.get('kelas_id') || '');
  let rombel = $derived($page.url.searchParams.get('rombel') || '__kosong__');
  let kelasLabel = $derived($page.url.searchParams.get('kelas_label') || '');
	let jenisPenilaian = $derived($page.url.searchParams.get('jenis_penilaian') || 'semester');
  let tahunAjaranId = $derived($page.url.searchParams.get('tahun_ajaran_id'));
  let semesterId = $derived($page.url.searchParams.get('semester_id'));
  let tahapParam = $derived(Number($page.url.searchParams.get('tahap')) || 0);
	let pageTitle = $derived(jenisPenilaian === 'kelulusan' ? 'Ujian Kelulusan Tasmi' : 'Ujian Tasmi');
	
	let tahap = $state(1);

  let backUrl = $derived(
    kelasId
      ? `/guru/input-nilai/tasmi/kelas/${kelasId}?kelas=${encodeURIComponent(kelasLabel)}&rombel=${encodeURIComponent(rombel)}&sekolah_id=${sekolahId}&jenis_penilaian=${encodeURIComponent(jenisPenilaian)}${tahunAjaranId ? `&tahun_ajaran_id=${tahunAjaranId}` : ''}${semesterId ? `&semester_id=${semesterId}` : ''}`
      : '/guru/input-nilai/tasmi'
  );

  let allRows = $state([]);
  let rows = $state([]);
  let indikators = $state([]);
  let activeCols = $derived(normalizeIndicatorList(indikators));
  let materiTidakAda = $state(false);

  let loading = $state(false);
  let loadError = $state('');
  let lastSavedSummary = $state(null);
  const saveTimers = new SvelteMap();
  
  let showJuzSelection = $state(false);
  let availableJuz = $state([]);
  let selectedJuz = $state([]);
  let savingJuz = $state(false);
  let isLeaving = false;

  function flushPendingSaves() {
    flushDebounceTimers(saveTimers, (idx) => {
      if (rows[idx]) {
        autosaveRow(idx);
      }
    });
  }

  async function handleBack() {
    if (isLeaving) return;
    isLeaving = true;
    await flushAndLeaveSheet({
      flushFn: flushPendingSaves,
      syncManager,
      navigateFn: () => goto(backUrl)
    });
  }

  function hasPendingTasmiDetail(namaMateri, currentTahap = tahap) {
    return syncManager.hasPendingMatch(
      (item) =>
        item.url?.includes('/nilai-tasmi/detail') &&
        Number(item.payload?.siswa_id) === Number(siswaId) &&
        Number(item.payload?.tahap) === Number(currentTahap) &&
        (!item.payload?.jenis_penilaian || item.payload.jenis_penilaian === jenisPenilaian) &&
        item.payload?.nama_materi === namaMateri
    );
  }

  function updateRowStatusByMateri(namaMateri, nextStatus) {
    rows = rows.map((r) => (r.namaMateri === namaMateri ? { ...r, saveStatus: nextStatus } : r));
    allRows = allRows.map((r) => (r.namaMateri === namaMateri ? { ...r, saveStatus: nextStatus } : r));
  }

  beforeNavigate(() => {
    flushPendingSaves();
  });

  let cleanupSheetLifecycle = () => {};
  let unsubscribeAck = () => {};

  onMount(() => {
    cleanupSheetLifecycle = setupSheetLifecycleListeners({ flushFn: flushPendingSaves });
    unsubscribeAck = syncManager.subscribeAck((evt) => {
      if (!evt?.url?.includes('/nilai-tasmi/detail')) return;
      if (Number(evt.payload?.siswa_id) !== Number(siswaId)) return;
      if (Number(evt.payload?.tahap) !== Number(tahap)) return;
      if (evt.payload?.jenis_penilaian && evt.payload.jenis_penilaian !== jenisPenilaian) return;

      const namaMateri = evt.payload?.nama_materi;
      if (!namaMateri) return;

      if (evt.ok && evt.data?.nilai) {
        lastSavedSummary = evt.data.nilai;
      }

      const hasActiveTimer = Array.from(saveTimers.keys()).some(
        (idx) => rows[idx]?.namaMateri === namaMateri
      );
      if (hasActiveTimer || hasPendingTasmiDetail(namaMateri, tahap)) {
        return;
      }

      const target =
        rows.find((r) => r.namaMateri === namaMateri) ||
        allRows.find((r) => r.namaMateri === namaMateri);
      if (!target) return;

      const ev = evaluateRowMetrics(target, activeCols);
      updateRowStatusByMateri(
        namaMateri,
        getAckRowStatus(evt, ev.complete, ev.anyScore, syncManager.isOffline)
      );
    });

    init();
  });

  onDestroy(() => {
    flushPendingSaves();
    cleanupSheetLifecycle();
    unsubscribeAck();
  });

  $effect(() => {
    if (typeof window !== 'undefined' && allRows.length > 0) {
      const cacheKey = `siakad_offline_tasmi_detail_${siswaId}_${jenisPenilaian}_${tahunAjaranId || ''}_${semesterId || ''}_tahap${tahap}`;
      safeSetOfflineCache(
        cacheKey,
        JSON.stringify({
          allRows,
          rows,
          selectedJuz,
          indikators,
          tahap,
          lastSavedSummary,
          showJuzSelection
        }),
        { allowDetailEviction: true }
      );
    }
  });

  function rowEval(row) {
    return evaluateRowMetrics(row, activeCols);
  }

  function hasAnyScore(row) {
    return rowEval(row).anyScore;
  }

  function hasScoredTasmiDetail(d) {
    if (!d) return false;
    if (d.status_setor === 'selesai') return true;
    if (Array.isArray(d.skors) && d.skors.some((s) => s && s.skor !== null && s.skor !== undefined)) {
      return true;
    }
    return (
      d.skor_hafalan != null ||
      d.skor_kelancaran != null ||
      d.skor_mad != null ||
      d.skor_tajwid != null ||
      d.skor_makharijul_huruf != null
    );
  }

  async function init() {
    loadError = '';
    if (tahapParam >= 1 && tahapParam <= 5) {
      tahap = tahapParam;
    }

    // 0. OFFLINE-FIRST UX (Stale-While-Revalidate)
    if (typeof window !== 'undefined') {
      const cacheKey = `siakad_offline_tasmi_detail_${siswaId}_${jenisPenilaian}_${tahunAjaranId || ''}_${semesterId || ''}_tahap${tahap}`;
      const legacyV1Key = `siakad_offline_tasmi_v1_detail_${siswaId}_${jenisPenilaian}_${tahunAjaranId || ''}_${semesterId || ''}_tahap${tahap}`;
      const legacyV2Key = `siakad_offline_tasmi_v2_detail_${siswaId}_${jenisPenilaian}_${tahunAjaranId || ''}_${semesterId || ''}_tahap${tahap}`;
      const cached =
        localStorage.getItem(cacheKey) ||
        localStorage.getItem(legacyV1Key) ||
        localStorage.getItem(legacyV2Key);
      if (cached) {
        try {
          const data = JSON.parse(cached);
          if (Array.isArray(data.indikators) && data.indikators.length > 0) {
            indikators = data.indikators;
          }
          if (data.allRows && data.allRows.length > 0) {
            allRows = data.allRows;
            rows = data.rows || [];
            selectedJuz = data.selectedJuz || [];
            tahap = data.tahap || tahap || 1;
            lastSavedSummary = data.lastSavedSummary || null;
            showJuzSelection = data.showJuzSelection ?? true;
            materiTidakAda = false;
            loading = false;
          }
        } catch {
          // Abaikan cache korup
        }
      }
    }

    if (allRows.length === 0) {
      loading = true;
    }

    try {
      // 1. Fetch daftar materi aktif & indikator aktif (cache in-memory 5 menit antar siswa di sesi yang sama)
      const { materiData, materiFromCache, indData, indFromCache } = await fetchTahfizMasterConfig({
        apiUrl,
        sekolahId,
        tahunAjaranId,
        semesterId,
        isKelulusanMateri: false
      });
      const cacheScope = `${sekolahId}_${tahunAjaranId || 'active'}_${semesterId || 'active'}`;
      if (indData) {
        if (indData?.is_configured === false) {
          indikators = [];
          materiTidakAda = !materiData || materiData.length === 0;
          loadError = 'Tahun Ajaran ini belum dikonfigurasi/disalin di Admin (Konfigurasi Al-Qur\'an).';
          return;
        }
        if (Array.isArray(indData?.indikator) && indData.indikator.length > 0) {
          indikators = indData.indikator;
          if (typeof window !== 'undefined' && !indFromCache) {
            safeSetOfflineCache(`siakad_offline_indikator_tahfiz_${cacheScope}`, JSON.stringify(indikators));
          }
        }
      }

      if (!materiData || materiData.length === 0) {
        materiTidakAda = true;
        return;
      }

      if (typeof window !== 'undefined' && !materiFromCache) {
        safeSetOfflineCache(`siakad_offline_materi_tahfiz_${cacheScope}`, JSON.stringify(materiData));
      }

      // Collect available Juz
      const juzSet = new SvelteSet();
      materiData.forEach(m => {
        if (m.juz > 0) juzSet.add(m.juz);
      });
      availableJuz = Array.from(juzSet).sort((a, b) => a - b);

      // 2. Bangun rows dari materi
      const initCols = normalizeIndicatorList(indikators);
      if (allRows.length === 0) {
        allRows = materiData.map((m) => buildEmptySurahRow(m, initCols));
      }

      // 3. Tentukan tahap awal: pakai ?tahap= bila ada, else buka tahap terakhir yg punya nilai di periode ini
      if (tahapParam >= 1 && tahapParam <= 5) {
        tahap = tahapParam;
      } else {
        try {
          const rParams = new SvelteURLSearchParams({
            sekolah_id: String(sekolahId),
            jenis_penilaian: jenisPenilaian
          });
          if (tahunAjaranId) rParams.append('tahun_ajaran_id', tahunAjaranId);
          if (semesterId) rParams.append('semester_id', semesterId);
          const riwayatRes = await fetch(`${apiUrl}/api/guru/siswa/${siswaId}/riwayat-tasmi?${rParams.toString()}`, {
            credentials: 'include'
          });
          if (riwayatRes.ok) {
            const rData = await riwayatRes.json();
            const scoredTahaps = (rData.riwayat || [])
              .filter((r) => Array.isArray(r.details) && r.details.some(hasScoredTasmiDetail))
              .map((r) => r.tahap);
            if (scoredTahaps.length > 0) {
              tahap = Math.max(...scoredTahaps);
            } else {
              tahap = 1;
            }
          }
        } catch (e) {
          console.error(e);
        }
      }

      // 4. Fetch nilai yang sudah ada
      await loadNilaiTasmi();

    } catch (err) {
      if (allRows.length > 0) {
        loadError = '';
      } else {
        loadError = err.message || 'Gagal memuat halaman.';
      }
    } finally {
      loading = false;
    }
  }

  async function handleTahapChange() {
    flushPendingSaves();
    // Reset state before loading new tahap
    allRows = allRows.map((r) => buildEmptySurahRow({ nama_materi: r.namaMateri, juz: r.juz, urutan: r.urutan }, activeCols));
    selectedJuz = [];
    showJuzSelection = true;
    lastSavedSummary = null;
    await loadNilaiTasmi();
  }

  async function loadNilaiTasmi() {
    try {
      const params = new SvelteURLSearchParams({
        mata_pelajaran: mataPelajaran,
        jenis_penilaian: jenisPenilaian,
        tahap: String(tahap)
      });
      if (tahunAjaranId) params.append('tahun_ajaran_id', tahunAjaranId);
      if (semesterId) params.append('semester_id', semesterId);
      const res = await fetch(
        `${apiUrl}/api/guru/siswa/${siswaId}/nilai-tasmi?${params.toString()}`,
        {
          credentials: 'include'
        }
      );
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal memuat nilai tasmi.');
      }

      const body = await res.json();
      if (Array.isArray(body.indikators) && body.indikators.length > 0) {
        indikators = body.indikators;
      } else if (indikators.length === 0) {
        const storedSchoolName =
          typeof window !== 'undefined' ? localStorage.getItem('siakad_active_sekolah_name') || '' : '';
        indikators = resolveFallbackIndicators(body.details || [], storedSchoolName);
      }

      const currentCols = normalizeIndicatorList(indikators);
      const detailMap = new Map((body.details || []).map((detail) => [detail.nama_materi, detail]));
      allRows = allRows.map((row) => {
        if (hasPendingTasmiDetail(row.namaMateri, tahap)) {
          return row;
        }
        const detail = detailMap.get(row.namaMateri);
        const mappedRow = mapDetailToSurahRow(row, detail, currentCols);
        if (!detail) return mappedRow;
        const ev = evaluateRowMetrics(mappedRow, currentCols);
        mappedRow.saveStatus = detail.status_setor === 'draft' && !ev.complete
          ? 'Draft (belum lengkap)'
          : getLoadedDetailStatus(ev.complete, ev.anyScore);
        return mappedRow;
      });
      lastSavedSummary = body.nilai || null;

      const pendingJuzItem = syncManager.queue.find(
        (item) =>
          item.url?.includes('/nilai-tasmi/juz') &&
          Number(item.payload?.siswa_id) === Number(siswaId) &&
          Number(item.payload?.tahap) === Number(tahap) &&
          (!item.payload?.jenis_penilaian || item.payload.jenis_penilaian === jenisPenilaian)
      );
      if (pendingJuzItem?.payload?.juz_yang_diujikan) {
        selectedJuz = pendingJuzItem.payload.juz_yang_diujikan.split(',').map(s => parseInt(s.trim())).filter(n => !isNaN(n));
        applyJuzFilter();
      } else if (lastSavedSummary && lastSavedSummary.juz_yang_diujikan) {
        selectedJuz = lastSavedSummary.juz_yang_diujikan.split(',').map(s => parseInt(s.trim())).filter(n => !isNaN(n));
        applyJuzFilter();
      } else {
        selectedJuz = [];
        rows = [];
        showJuzSelection = true;
      }
    } catch (err) {
      if (allRows.length > 0) {
        loadError = '';
        return;
      }
      loadError = err.message || 'Gagal memuat nilai tasmi.';
    }
  }

  function applyJuzFilter() {
    if (selectedJuz.length > 0) {
      rows = allRows.filter(r => selectedJuz.includes(r.juz));
    } else {
      rows = [];
    }
    showJuzSelection = false;
  }
  
  async function toggleJuz(j) {
    if (selectedJuz.includes(j)) {
      const hasScores = allRows.some(
        (r) => r.juz === j && hasAnyScore(r)
      );
      if (hasScores) {
        const confirmed = await modalStore.show({
          title: `Lepas Juz ${j} dari Daftar Ujian?`,
          message: `Juz ${j} sudah memiliki nilai pada Tahap ${tahap}. Jika dilepas, nilai Juz ${j} tidak akan tampil di lembar ini.`,
          confirmText: 'Ya, Lepas Juz',
          variant: 'warning'
        });
        if (!confirmed) return;
      }
      selectedJuz = selectedJuz.filter(x => x !== j);
    } else {
      selectedJuz = [...selectedJuz, j];
    }
  }

  async function saveJuzSelection() {
    if (selectedJuz.length === 0) {
      loadError = 'Pilih minimal 1 juz untuk ujian Tasmi.';
      return;
    }
    savingJuz = true;
    loadError = '';
    try {
      const payload = {
        mata_pelajaran: mataPelajaran,
        jenis_penilaian: jenisPenilaian,
        tahun_ajaran_id: tahunAjaranId ? Number(tahunAjaranId) : undefined,
        semester_id: semesterId ? Number(semesterId) : undefined,
        tahap: tahap,
        juz_yang_diujikan: selectedJuz.join(','),
        siswa_id: Number(siswaId) // For deduplication
      };
      syncManager.enqueue(`${apiUrl}/api/guru/siswa/${siswaId}/nilai-tasmi/juz`, payload, { method: 'POST' });
      applyJuzFilter();
    } catch (err) {
      loadError = err.message || 'Gagal menyimpan Juz yang diujikan.';
    } finally {
      savingJuz = false;
    }
  }

  function handleScoreInput(event, rowIndex, col) {
    let val = event.target.value;
    if (val.length > 1 && val.startsWith('0')) {
      val = Number(val).toString();
      event.target.value = val;
    }
    const row = rows[rowIndex];
    const bounds = getCellBounds(row, col);
    row.dirtyByUser = true;
    const activeTarget = activeCols.find((c) => c.kode === col.kode);
    const maxBound = activeTarget ? activeTarget.skorMaks : bounds.max;
    const minBound = activeTarget ? activeTarget.skorMin : bounds.min;
    const clamped = clampDynamicScore(val, minBound, maxBound);
    row.skorsByKode = { ...(row.skorsByKode || {}), [col.kode]: clamped };
    scheduleAutosave(rowIndex);
  }

  function scheduleAutosave(rowIndex) {
    const existingTimer = saveTimers.get(rowIndex);
    if (existingTimer) clearTimeout(existingTimer);

    rows[rowIndex].saveStatus = 'Menunggu...';
    const timer = setTimeout(() => {
      saveTimers.delete(rowIndex);
      autosaveRow(rowIndex);
    }, 650);
    saveTimers.set(rowIndex, timer);
  }

  async function autosaveRow(rowIndex) {
    const row = rows[rowIndex];
    row.saveStatus = 'Menyimpan...';

    try {
      const payload = buildDetailSavePayload({
        siswaId,
        mataPelajaran,
        jenisPenilaian,
        tahunAjaranId,
        semesterId,
        tahap,
        row,
        rowIndex,
        activeCols
      });

      syncManager.enqueue(`${apiUrl}/api/guru/siswa/${siswaId}/nilai-tasmi/detail`, payload, { method: 'POST' });

      const ev = evaluateRowMetrics(row, activeCols);
      row.saveStatus = getPostEnqueueRowStatus(syncManager, ev.complete, ev.anyScore);
    } catch (err) {
      row.saveStatus = err.message || 'Gagal';
    }
  }

  let submittedRows = $derived(rows.filter((row) => rowEval(row).complete));
  let draftRows = $derived(rows.filter((row) => {
    const ev = rowEval(row);
    return !ev.complete && ev.anyScore;
  }));
  let headerPreview = $derived(computeNormalizedHeaderPreview(rows, activeCols, true));
  let totalPoin = $derived(headerPreview.totalPoin);
  let rataRataPoin = $derived(headerPreview.rataRataPoin);

  function moveCell(event, rowIndex, colIndex) {
    const keys = {
      ArrowUp: [rowIndex - 1, colIndex],
      ArrowDown: [rowIndex + 1, colIndex],
      ArrowLeft: [rowIndex, colIndex - 1],
      ArrowRight: [rowIndex, colIndex + 1]
    };

    if (!keys[event.key]) return;

    const [nextRow, nextCol] = keys[event.key];
    const nextCell = document.querySelector(`[data-cell="${nextRow}-${nextCol}"]`);
    if (!nextCell) return;

    event.preventDefault();
    nextCell.focus();
    nextCell.select();
  }
</script>

<svelte:head>
  <title>{pageTitle} - {namaSiswa}</title>
</svelte:head>

<main class="sheet-page">
  <div class="desktop-only">
    <div class="back-button-wrapper">
      <button type="button" class="back-button" onclick={handleBack}>
        <Icon name="arrowLeft" size={16} /> Kembali
      </button>
      <SyncIndicator />
    </div>

    <section class="sheet-header">
      <div>
        <h1>{pageTitle}</h1>
        <p>{namaSiswa} · {kelas}</p>
      </div>
      
      <div style="display: flex; gap: 1rem; align-items: center;">
        <label style="font-weight: 600; font-size: 0.9rem; color: #475569;">Tahap Ujian:</label>
        <select bind:value={tahap} onchange={handleTahapChange} class="form-input" style="width: auto; padding: 0.25rem 0.5rem;">
          <option value={1}>Tahap 1</option>
          <option value={2}>Tahap 2</option>
          <option value={3}>Tahap 3</option>
          <option value={4}>Tahap 4</option>
          <option value={5}>Tahap 5</option>
        </select>
      </div>

      <div class="meta-box">
        <span>Juz {selectedJuz.join(', ') || '-'}</span>
        <strong>{submittedRows.length} Materi Disetor</strong>
        <small>{loading ? 'Memuat...' : 'Autosave aktif'}</small>
      </div>
    </section>
  </div>

  <!-- Mobile Header -->
  <div class="mobile-app-ui mobile-app-header">
     <div class="app-header-top" style="flex-direction: row; justify-content: space-between; align-items: center; width: 100%; gap: 8px; flex-wrap: wrap;">
         <a class="back-btn" href={backUrl} onclick={(e) => { e.preventDefault(); handleBack(); }}>
             <svg width="13" height="13" viewBox="0 0 13 13" fill="none">
                 <path d="M8 2L3.5 6.5L8 11" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" />
             </svg>
             Kembali
         </a>
         <div style="display: flex; align-items: center; gap: 6px; margin-left: auto;">
           <SyncIndicator />
           <select bind:value={tahap} onchange={handleTahapChange} style="padding: 4px 8px; border-radius: 8px; border: 1px solid var(--border); font-weight: 700; font-size: 12px; background: var(--card); color: var(--text);">
             <option value={1}>Tahap 1</option>
             <option value={2}>Tahap 2</option>
             <option value={3}>Tahap 3</option>
             <option value={4}>Tahap 4</option>
             <option value={5}>Tahap 5</option>
           </select>
         </div>
     </div>
     <div class="page-title" style="margin-top: 12px;">{pageTitle}</div>
     <div class="student-row">
         <div class="student-avatar">{namaSiswa.charAt(0)}</div>
         <div class="student-sub"><b>{namaSiswa}</b> · {kelasLabel} - {rombel === '__kosong__' || !rombel ? 'Tanpa Rombel' : 'Rombel ' + rombel}</div>
     </div>
     <div class="stat-card">
         <div class="stat-item">
             <div class="stat-num">Juz {selectedJuz.join(', ')}</div>
             <div class="stat-label">Target juz</div>
         </div>
         <div class="stat-item">
             <div class="stat-num">{submittedRows.length}</div>
             <div class="stat-label">Materi disetor</div>
         </div>
         <div class="stat-item stat-live">
             <div class="live-dot" class:active={loading || rows.some(r => isRowBusyStatus(r.saveStatus))}></div>
             <div>
                 <div class="stat-live-label">Autosave</div>
                 <div class="stat-label" style="margin-top:0;">{loading ? 'proses' : 'aktif'}</div>
             </div>
         </div>
     </div>
  </div>

  {#if loadError}
    <div class="sheet-alert">{loadError}</div>
  {/if}

  {#if !loading && !showJuzSelection && draftRows.length > 0}
    <div class="draft-alert">
      <strong>Perhatian ({draftRows.length} surah berstatus Draft):</strong>
      Lengkapi seluruh kolom indikator penilaian pada {draftRows.map((r) => r.namaMateri).join(', ')} agar poin dan rata-rata terhitung di Rapor.
    </div>
  {/if}

  {#if loading}
    <div class="sheet-loading">Memuat data...</div>
  {:else if materiTidakAda}
    <div class="sheet-empty">
      <div class="sheet-empty-icon">📋</div>
      <strong>Materi tasmi belum dikonfigurasi</strong>
      <p>Hubungi admin untuk menambahkan daftar materi sebelum input nilai dapat dilakukan.</p>
    </div>
  {:else if showJuzSelection}
    <div class="juz-selection-card">
      <div class="juz-selection-header">
        <h2>Pilih Juz yang Diujikan</h2>
        <p>Pilih satu atau beberapa juz untuk ujian Tasmi siswa ini.</p>
      </div>
      <div class="juz-grid">
        {#each availableJuz as juz (juz)}
          <button 
            class="juz-btn {selectedJuz.includes(juz) ? 'active' : ''}" 
            onclick={() => toggleJuz(juz)}
          >
            Juz {juz}
          </button>
        {/each}
      </div>
      <div class="juz-actions">
        <button class="btn-save-juz" onclick={saveJuzSelection} disabled={savingJuz || selectedJuz.length === 0}>
          {savingJuz ? 'Menyimpan...' : 'Lanjutkan ke Penilaian'}
        </button>
      </div>
    </div>
  {:else}
    <section class="sheet-wrap desktop-only" aria-label="Tabel ujian tasmi">
      <div class="juz-edit-bar">
        <span>Juz yang diujikan: <strong>{selectedJuz.join(', ')}</strong></span>
        <button class="btn-edit-juz" onclick={() => showJuzSelection = true}>Ubah Juz</button>
      </div>
      <table class="excel-table">
        <thead>
          <tr>
            <th class="col-no">No</th>
            <th class="col-surah">Nama Surah</th>
            <th class="col-juz">Juz</th>
            {#each activeCols as col (col.kode)}
              <th>
                {col.nama}
                <small style="font-weight:400; color:#64748b; display:block;">
                  ({col.skorMin}–{col.skorMaks}){#if col.bobotPersen > 0} · {col.bobotPersen}%{/if}
                </small>
              </th>
            {/each}
            <th class="col-total">Total</th>
          </tr>
        </thead>
        <tbody>
          {#each rows as row, index (row.namaMateri)}
            {@const ev = rowEval(row)}
            <tr>
              <td class="locked text-center">{index + 1}</td>
              <td class="locked">
                {row.namaMateri}
                {#if row.isHistoricalSnapshot}
                  <div style="font-size: 0.72rem; color: #0f766e; margin-top: 2px;">
                    Snapshot lama ({ev.totalMaks} maks · {ev.nilaiPersen || 0}%)
                  </div>
                {/if}
              </td>
              <td class="locked text-center">{row.juz > 0 ? row.juz : '—'}</td>
              {#each activeCols as col, cIdx (col.kode)}
                {@const bounds = getCellBounds(row, col)}
                <td>
                  <input
                    type="number"
                    min={bounds.min}
                    max={bounds.max}
                    data-cell={`${index}-${cIdx}`}
                    value={row.skorsByKode?.[col.kode] ?? ''}
                    oninput={(e) => handleScoreInput(e, index, col)}
                    onkeydown={(event) => moveCell(event, index, cIdx)}
                  />
                </td>
              {/each}
              <td class="locked total-cell text-center">
                <strong>{ev.totalPoin !== '' ? ev.totalPoin : (ev.anyScore ? '-' : '')}</strong>
                {#if ev.nilaiPersen !== ''}
                  <small style="display:block; font-size:0.72rem; color:#0f766e;">{ev.nilaiPersen}%</small>
                {/if}
                {#if row.saveStatus}
                  <span class="save-state" class:is-draft={row.saveStatus === 'Draft (belum lengkap)'}>{row.saveStatus}</span>
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
        <tfoot>
          <tr>
            <td colspan={3 + activeCols.length} class="summary-label">Jumlah Materi Disetor</td>
            <td class="summary-value text-center">{submittedRows.length}</td>
          </tr>
          <tr>
            <td colspan={3 + activeCols.length} class="summary-label">Jumlah Poin</td>
            <td class="summary-value text-center">{totalPoin}</td>
          </tr>
          <tr>
            <td colspan={3 + activeCols.length} class="summary-label">Rata-rata Nilai (Skala 0–100)</td>
            <td class="summary-value final-score text-center">
              {rataRataPoin !== '' ? rataRataPoin : (lastSavedSummary?.nilai_akhir ?? '')}
            </td>
          </tr>
        </tfoot>
      </table>
    </section>

    <!-- Mobile Cards -->
    <section class="mobile-app-ui mobile-cards-view">
       <div style="display: flex; justify-content: space-between; align-items: center; margin-top: 8px;">
         <span style="font-size: 12px; color: var(--muted); font-weight: 600;">Juz yang diujikan: <strong>{selectedJuz.join(', ')}</strong></span>
         <button onclick={() => showJuzSelection = true} style="background: none; border: none; color: var(--blue); font-weight: 700; font-size: 12.5px; padding: 4px;">Ubah</button>
       </div>

       {#each rows as row, index (row.namaMateri)}
          {@const ev = rowEval(row)}
          {@const rowCols = getRowActiveCols(row, activeCols)}
          <div class="surah-card">
              <div class="surah-top">
                <div class="surah-no">{index + 1}</div>
                <div class="surah-name">
                  {row.namaMateri}
                  {#if row.isHistoricalSnapshot}
                    <div style="font-size: 11px; color: #0f766e; font-weight: 600;">Snapshot lama (maks {ev.totalMaks})</div>
                  {/if}
                </div>
                <div class="juz-badge">Juz {row.juz > 0 ? row.juz : '—'}</div>
              </div>
              <div class="score-grid" style="grid-template-columns: 1fr 1fr;">
                {#each rowCols as col (col.kode)}
                  <div class="score-field">
                    <label>{col.nama} ({col.skorMin}–{col.skorMaks}){col.bobotPersen > 0 ? ` · ${col.bobotPersen}%` : ''}</label>
                    <input
                      type="number"
                      min={col.skorMin}
                      max={col.skorMaks}
                      value={row.skorsByKode?.[col.kode] ?? ''}
                      oninput={(e) => handleScoreInput(e, index, col)}
                    />
                  </div>
                {/each}
              </div>
              <div class="surah-footer">
                <span class="footer-label">Total / %</span>
                <div class="footer-total">
                  <span class="total-num" data-total>
                    {ev.totalPoin !== '' ? `${ev.totalPoin}/${ev.totalMaks} (${ev.nilaiPersen}%)` : '-'}
                  </span>
                  <span class="total-tag" class:is-draft={row.saveStatus === 'Draft (belum lengkap)'} style:opacity={isRowBusyStatus(row.saveStatus) ? '0.45' : '1'}>
                    {#if isRowSavedTag(row.saveStatus)}
                      <svg viewBox="0 0 12 12" fill="none"><path d="M2.5 6.2L4.8 8.5L9.5 3.5" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg> {row.saveStatus}
                    {:else if row.saveStatus}
                      {row.saveStatus}
                    {/if}
                  </span>
                </div>
              </div>
          </div>
       {/each}
    </section>
  {/if}
</main>

<style>
  :global(body) {
    background: #f3f4f6;
  }

  .sheet-loading {
    max-width: 1320px;
    margin: 0 auto;
    padding: 2rem;
    text-align: center;
    color: #6b7280;
    font-size: 13px;
    border: 1px solid #e5e7eb;
    background: #fff;
  }

  .sheet-empty {
    max-width: 1320px;
    margin: 0 auto;
    padding: 3rem 2rem;
    text-align: center;
    background: #fff;
    border: 1px solid #e5e7eb;
    color: #374151;
  }

  .sheet-empty-icon {
    font-size: 2.5rem;
    margin-bottom: 0.75rem;
  }

  .sheet-empty strong {
    display: block;
    font-size: 1rem;
    margin-bottom: 0.5rem;
  }

  .sheet-empty p {
    font-size: 13px;
    color: #6b7280;
    margin: 0;
  }

  .sheet-page {
    min-height: 100vh;
    padding: 24px;
    color: #111827;
    font-family: Arial, Helvetica, sans-serif;
  }

  .sheet-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    max-width: 1320px;
    margin: 0 auto 12px;
  }

  .back-button-wrapper {
    max-width: 1320px;
    margin: 0 auto 12px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
  }

  .back-button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin: 0;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    background: #fff;
    color: #475569;
    padding: 8px 16px;
    font-weight: 600;
    font-size: 13px;
    cursor: pointer;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
    transition: all 0.2s ease;
  }

  .back-button:hover {
    background: #f8fafc;
    border-color: #cbd5e1;
    color: #0f172a;
  }

  .sheet-header h1 {
    margin: 0;
    font-size: 22px;
    line-height: 1.2;
  }

  .sheet-header p {
    margin: 4px 0 0;
    color: #4b5563;
    font-size: 13px;
  }

  .meta-box {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 160px;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    background: #fff;
    padding: 12px 16px;
    text-align: right;
    font-size: 12px;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  }

  .meta-box span {
    color: #4b5563;
  }

  .meta-box small {
    color: #16a34a;
    font-size: 11px;
    font-weight: 700;
  }

  .sheet-alert {
    max-width: 1320px;
    margin: 0 auto 12px;
    border: 1px solid #fca5a5;
    background: #fef2f2;
    color: #991b1b;
    padding: 8px 10px;
    font-size: 12px;
    font-weight: 700;
  }

  .sheet-wrap {
    max-width: 1320px;
    margin: 0 auto;
    overflow: auto;
    background: #fff;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  }

  .excel-table {
    width: 100%;
    min-width: 1100px;
    border-collapse: collapse;
    table-layout: fixed;
    font-size: 13px;
  }

  .excel-table th,
  .excel-table td {
    border: 1px solid #cbd5e1;
    height: 36px;
    padding: 0;
  }

  .excel-table th {
    background: #d9ead3;
    color: #111827;
    font-weight: 700;
    text-align: center;
    padding: 6px;
  }

  .excel-table tbody tr:nth-child(even) .locked {
    background: #f8fafc;
  }

  .excel-table input {
    width: 100%;
    height: 32px;
    border: 0;
    padding: 0 8px;
    box-sizing: border-box;
    text-align: center;
    font: inherit;
    background: #fff;
    outline: none;
  }

  .excel-table input:focus {
    box-shadow: inset 0 0 0 2px #16a34a;
    background: #f0fdf4;
  }

  .locked {
    background: #eef2ff;
    color: #111827;
    font-weight: 600;
    padding: 0 8px;
  }

  .total-cell {
    background: #fef3c7;
    font-weight: 800;
  }

  .total-cell strong,
  .save-state {
    display: block;
  }

  .save-state {
    margin-top: 1px;
    color: #475569;
    font-size: 10px;
    font-weight: 700;
    line-height: 1.1;
  }

  .save-state.is-draft,
  .total-tag.is-draft {
    color: #b45309;
  }

  .draft-alert {
    max-width: 1320px;
    margin: 0 auto 12px;
    border: 1px solid #fcd34d;
    border-radius: 8px;
    background: #fffbeb;
    color: #92400e;
    padding: 8px 12px;
    font-size: 12px;
    line-height: 1.45;
  }

  .summary-label,
  .summary-value {
    background: #d9ead3;
    font-weight: 800;
    padding: 0 8px;
  }

  .summary-label {
    text-align: right;
  }

  .summary-value {
    background: #fef3c7;
  }

  .final-score {
    color: #14532d;
    font-size: 13px;
  }

  .text-center {
    text-align: center;
  }

  .col-no {
    width: 48px;
  }

  .col-surah {
    width: 190px;
  }

  .col-juz {
    width: 70px;
  }

  .col-total {
    width: 90px;
  }
  
  .juz-selection-card {
    max-width: 600px;
    margin: 0 auto;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 24px;
    box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.05);
  }

  .juz-selection-header h2 {
    margin: 0 0 8px 0;
    font-size: 1.25rem;
    color: #1e293b;
  }

  .juz-selection-header p {
    margin: 0 0 24px 0;
    font-size: 0.875rem;
    color: #64748b;
  }

  .juz-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(80px, 1fr));
    gap: 12px;
    margin-bottom: 24px;
  }

  .juz-btn {
    padding: 10px;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    background: #f8fafc;
    color: #475569;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
    transition: all 0.2s;
  }

  .juz-btn:hover {
    border-color: #cbd5e1;
    background: #f1f5f9;
  }

  .juz-btn.active {
    background: #4f46e5;
    border-color: #4338ca;
    color: #fff;
  }

  .juz-actions {
    display: flex;
    justify-content: flex-end;
  }

  .btn-save-juz {
    padding: 10px 20px;
    background: #16a34a;
    color: #fff;
    border: none;
    border-radius: 8px;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
    transition: background 0.2s;
  }
  
  .btn-save-juz:hover:not(:disabled) {
    background: #15803d;
  }

  .btn-save-juz:disabled {
    background: #9ca3af;
    cursor: not-allowed;
  }

  .juz-edit-bar {
    padding: 12px 16px;
    background: #f8fafc;
    border-bottom: 1px solid #cbd5e1;
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 14px;
  }

  .btn-edit-juz {
    padding: 6px 12px;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 6px;
    font-size: 12px;
    font-weight: 600;
    color: #4f46e5;
    cursor: pointer;
    transition: all 0.2s;
  }

  .btn-edit-juz:hover {
    background: #eff6ff;
    border-color: #bfdbfe;
  }

  @media (max-width: 720px) {
    .sheet-page {
      padding: 12px;
    }

    .sheet-header {
      align-items: stretch;
      flex-direction: column;
    }

    .meta-box {
      text-align: left;
    }
  }
</style>
