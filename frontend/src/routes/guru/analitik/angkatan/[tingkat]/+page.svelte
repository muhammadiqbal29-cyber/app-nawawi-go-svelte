<script>
  import { page } from '$app/stores';
  import { goto, replaceState } from '$app/navigation';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { guruState } from '$lib/guruState.svelte.js';
  import { auth } from '$lib/auth.svelte.js';
  import { toastStore } from '$lib/toast.svelte.js';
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

  let tingkat = $derived($page.params.tingkat);

  let dataDiniyah = $state([]);
  let loadingData = $state(false);
  let error = $state('');

  // AI Meso
  let aiHtmlMeso = $state('');
  let loadingAiMeso = $state(false);
  let errorAiMeso = $state('');

  // AI Mikro
  let selectedSiswa = $state(null);
  let aiHtmlSiswa = $state('');
  let loadingAiSiswa = $state(false);
  let errorAiSiswa = $state('');

  // Filters
  let selectedMapel = $state('');
  let selectedRombel = $state('all');
  let mapelList = $state([]);
  let rombelList = $state([]);

  // Drilldown
  let drilledCategory = $state('');
  let searchQuery = $state('');

  let loadToken = 0;
  let mesoToken = 0;
  let siswaToken = 0;

  let selectedSekolah = $derived(
    guruState.sekolahList.find((s) => s.id == guruState.activeSekolahId) || null
  );
  let accessStatus = $derived(
    resolveDiniyahAccess(selectedSekolah, guruState.aksesMap, auth.role)
  );
  let aksesLoaded = $derived(accessStatus.aksesLoaded);
  let hasDiniyahAccess = $derived(accessStatus.hasDiniyahAccess);

  function resetViewState() {
    dataDiniyah = [];
    mapelList = [];
    rombelList = [];
    selectedMapel = '';
    selectedRombel = 'all';
    drilledCategory = '';
    searchQuery = '';
    selectedSiswa = null;
    aiHtmlMeso = '';
    errorAiMeso = '';
    aiHtmlSiswa = '';
    errorAiSiswa = '';
  }

  $effect(() => {
    const sekolahId = guruState.activeSekolahId;
    const taId = guruState.activeTahunId;
    const semId = guruState.activeSemesterId;
    const currentTingkat = tingkat;
    const canView = hasDiniyahAccess && aksesLoaded;

    if (!sekolahId || !canView) {
      loadToken++;
      mesoToken++;
      siswaToken++;
      untrack(() => {
        resetViewState();
        loadingData = false;
        error = '';
      });
      return;
    }

    if (Number(taId) > 0 && Number(semId) > 0 && currentTingkat) {
      untrack(() => loadData(sekolahId, taId, semId, currentTingkat));
    }
  });

  async function loadData(sekolahId, taId, semId, currentTingkat) {
    const reqToken = ++loadToken;
    mesoToken++;
    siswaToken++;
    resetViewState();
    loadingData = true;
    error = '';

    try {
      const params = new SvelteURLSearchParams();
      if (Number(taId) > 0) params.append('tahun_ajaran_id', String(taId));
      if (Number(semId) > 0) params.append('semester_id', String(semId));

      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${sekolahId}/dashboard/diniyah?${params.toString()}`,
        { credentials: 'include' }
      );
      if (!res.ok) {
        throw new Error(await extractApiError(res, 'Gagal memuat data diniyah'));
      }

      const rawData = await res.json();
      if (reqToken !== loadToken) return;

      const allData = Array.isArray(rawData) ? rawData.map(normalizeDiniyahRow) : [];
      const targetTingkat = normalizeTingkat(currentTingkat);

      // Hanya ambil yang sesuai Tingkat (Angkatan) ini
      dataDiniyah = allData.filter((d) => normalizeTingkat(d.tingkat) === targetTingkat);

      // Extract unique Mapels & Rombels
      mapelList = [...new Set(dataDiniyah.map((d) => d.mapel || 'Tanpa Mapel'))].sort();
      rombelList = [...new Set(dataDiniyah.map((d) => d.rombel || '-'))].sort();

      if (mapelList.length > 0 && typeof window !== 'undefined') {
        const urlParams = new URLSearchParams(window.location.search);
        const mapelParam = urlParams.get('mapel');
        const rombelParam = urlParams.get('rombel');
        const kategoriParam = urlParams.get('kategori');
        const siswaIdParam = urlParams.get('siswa_id');

        if (mapelParam && mapelList.includes(mapelParam)) {
          selectedMapel = mapelParam;
        } else {
          selectedMapel = mapelList[0];
        }

        if (rombelParam && rombelList.includes(rombelParam)) {
          selectedRombel = rombelParam;
        }

        if (kategoriParam) {
          handleDrilldown(kategoriParam, false);
        }

        if (siswaIdParam) {
          const sId = Number.parseInt(siswaIdParam, 10);
          const s =
            dataDiniyah.find(
              (x) => x.id === sId && (x.mapel || 'Tanpa Mapel') === selectedMapel
            ) || dataDiniyah.find((x) => x.id === sId);
          if (s) {
            selectedMapel = s.mapel || mapelList[0];
            handleSiswaClick(s, false);
          }
        }
      } else if (mapelList.length > 0) {
        selectedMapel = mapelList[0];
      }
    } catch (err) {
      if (reqToken === loadToken) {
        error = err.message;
      }
    } finally {
      if (reqToken === loadToken) {
        loadingData = false;
      }
    }
  }

  // Derived filtered data for KPI & Chart
  let activeData = $derived.by(() => {
    return dataDiniyah.filter(d => 
      (d.mapel || 'Tanpa Mapel') === selectedMapel &&
      (selectedRombel === 'all' || (d.rombel || '-') === selectedRombel)
    );
  });

  // KPI
  let kpiAvg = $derived.by(() => {
    const d = activeData;
    if (d.length === 0) return 0;
    return d.reduce((acc, curr) => acc + curr.nilai, 0) / d.length;
  });

  let kpiTuntas = $derived.by(() => {
    const d = activeData;
    if (d.length === 0) return 0;
    const count = d.filter(x => x.nilai >= 70).length;
    return (count / d.length) * 100;
  });

  let kpiRisiko = $derived.by(() => {
    return activeData.filter(x => x.nilai >= 60 && x.nilai < 70).length;
  });

  let kpiRemedial = $derived.by(() => {
    return activeData.filter(x => x.nilai < 60).length;
  });

  // Histogram
  function getColor(val) {
    if (val >= 90) return '#4ade80';
    if (val >= 80) return '#a3e635';
    if (val >= 70) return '#facc15';
    if (val >= 60) return '#fb923c';
    return '#ef4444';
  }

  let histogramData = $derived.by(() => {
    const d = activeData;
    let bins = [
      { label: 'Sangat Baik (90-100)', min: 90, max: 100, value: 0, color: '#4ade80' },
      { label: 'Baik (80-89)', min: 80, max: 89.99, value: 0, color: '#a3e635' },
      { label: 'Cukup (70-79)', min: 70, max: 79.99, value: 0, color: '#facc15' },
      { label: 'Risiko (60-69)', min: 60, max: 69.99, value: 0, color: '#fb923c' },
      { label: 'Remedial (<60)', min: 0, max: 59.99, value: 0, color: '#ef4444' }
    ];

    d.forEach(student => {
      const n = student.nilai;
      if (n >= 90) bins[0].value++;
      else if (n >= 80) bins[1].value++;
      else if (n >= 70) bins[2].value++;
      else if (n >= 60) bins[3].value++;
      else bins[4].value++;
    });

    return bins;
  });

  let maxHistogramValue = $derived.by(() => {
    return Math.max(1, ...histogramData.map(b => b.value)) * 1.2;
  });

  function handleBarClick(item) {
    const categoryMap = {
      'Sangat Baik (90-100)': 'Sangat Baik',
      'Baik (80-89)': 'Baik',
      'Cukup (70-79)': 'Cukup',
      'Risiko (60-69)': 'Risiko',
      'Remedial (<60)': 'Remedial'
    };
    handleDrilldown(categoryMap[item.label] || item.label);
  }

  let drilledStudents = $derived.by(() => {
    if (!drilledCategory) return [];
    return activeData.filter((s) => {
      if (drilledCategory === 'Sangat Baik') return s.nilai >= 90;
      if (drilledCategory === 'Baik') return s.nilai >= 80 && s.nilai < 90;
      if (drilledCategory === 'Cukup') return s.nilai >= 70 && s.nilai < 80;
      if (drilledCategory === 'Risiko') return s.nilai >= 60 && s.nilai < 70;
      if (drilledCategory === 'Remedial') return s.nilai < 60;
      return true;
    });
  });

  let filteredDrilledStudents = $derived.by(() => {
    if (!searchQuery) return drilledStudents;
    const q = searchQuery.toLowerCase();
    return drilledStudents.filter((s) => (s.nama || '').toLowerCase().includes(q));
  });

  let activeSiswaRecord = $derived.by(() => {
    if (!selectedSiswa) return null;
    const targetMapel = selectedSiswa.mapel || selectedMapel || 'Tanpa Mapel';
    return (
      dataDiniyah.find(
        (d) => d.id === selectedSiswa.id && (d.mapel || 'Tanpa Mapel') === targetMapel
      ) || selectedSiswa
    );
  });

  let studentMapelRows = $derived.by(() => {
    if (!selectedSiswa) return [];
    return dataDiniyah
      .filter((d) => d.id === selectedSiswa.id)
      .sort((a, b) => (a.mapel || '').localeCompare(b.mapel || ''));
  });

  function formatScore(val) {
    if (val === null || val === undefined || Number.isNaN(Number(val))) return '-';
    return Number(Number(val).toFixed(2)).toString();
  }

  function sanitizeAiHtml(raw) {
    if (!raw || typeof raw !== 'string') return '';
    if (typeof window === 'undefined' || typeof DOMParser === 'undefined') {
      return raw
        .replace(/<script[\s\S]*?>[\s\S]*?<\/script>/gi, '')
        .replace(/<style[\s\S]*?>[\s\S]*?<\/style>/gi, '')
        .replace(/\son\w+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)/gi, '');
    }

    const allowedTags = new Set(['UL', 'OL', 'LI', 'P', 'BR', 'STRONG', 'B', 'EM', 'I', 'SPAN', 'SMALL', 'CODE']);
    const dropTags = new Set(['SCRIPT', 'STYLE', 'IFRAME', 'OBJECT', 'EMBED', 'SVG', 'MATH', 'FORM', 'INPUT', 'TEXTAREA', 'SELECT', 'BUTTON', 'LINK', 'META', 'BASE']);
    const doc = new DOMParser().parseFromString(raw, 'text/html');

    function cleanNode(node) {
      if (node.nodeType === Node.TEXT_NODE) {
        return doc.createTextNode(node.textContent || '');
      }
      if (node.nodeType !== Node.ELEMENT_NODE) {
        return doc.createDocumentFragment();
      }
      const tag = node.tagName.toUpperCase();
      if (dropTags.has(tag)) {
        return doc.createDocumentFragment();
      }
      const frag = doc.createDocumentFragment();
      if (allowedTags.has(tag)) {
        const el = doc.createElement(tag.toLowerCase());
        for (const child of Array.from(node.childNodes)) {
          el.appendChild(cleanNode(child));
        }
        frag.appendChild(el);
        return frag;
      }
      for (const child of Array.from(node.childNodes)) {
        frag.appendChild(cleanNode(child));
      }
      return frag;
    }

    const container = doc.createElement('div');
    for (const child of Array.from(doc.body.childNodes)) {
      container.appendChild(cleanNode(child));
    }
    return container.innerHTML;
  }

  function handleDrilldown(kategori, updateUrl = true) {
    drilledCategory = kategori;
    searchQuery = '';

    if (updateUrl && typeof window !== 'undefined') {
      const url = new URL(window.location.href);
      url.searchParams.set('kategori', kategori);
      if (selectedMapel) url.searchParams.set('mapel', selectedMapel);
      if (selectedRombel !== 'all') url.searchParams.set('rombel', selectedRombel);
      else url.searchParams.delete('rombel');
      replaceState(url, {});
    }

    if (updateUrl && typeof document !== 'undefined') {
      setTimeout(() => {
        document.getElementById('drilledSection')?.scrollIntoView({ behavior: 'smooth' });
      }, 50);
    }
  }

  function handleSiswaClick(siswa, updateUrl = true) {
    selectedSiswa = siswa;

    if (updateUrl && typeof window !== 'undefined') {
      const url = new URL(window.location.href);
      url.searchParams.set('siswa_id', String(siswa.id));
      if (selectedMapel) url.searchParams.set('mapel', selectedMapel);
      if (selectedRombel !== 'all') url.searchParams.set('rombel', selectedRombel);
      else url.searchParams.delete('rombel');
      if (drilledCategory) url.searchParams.set('kategori', drilledCategory);
      replaceState(url, {});
    }

    runAiSiswa(siswa.id);
    if (typeof document !== 'undefined') {
      setTimeout(() => {
        document.getElementById('studentProfile')?.scrollIntoView({ behavior: 'smooth' });
      }, 50);
    }
  }

  $effect(() => {
    void selectedMapel;
    void selectedRombel;
    aiHtmlMeso = '';
    errorAiMeso = '';
  });

  // AI Functions
  async function runAiMeso(force = false) {
    if (activeData.length === 0) {
      toastStore.show('Belum ada data siswa pada filter ini untuk dianalisis AI.', 'warning');
      return;
    }

    const reqToken = ++mesoToken;
    loadingAiMeso = true;
    errorAiMeso = '';
    aiHtmlMeso = '';

    const payload = {
      filter_judul: `Tingkat ${tingkat} - ${selectedMapel} (${selectedRombel === 'all' ? 'Semua Rombel' : 'Rombel ' + selectedRombel})`,
      total_siswa: activeData.length,
      sangat_baik: histogramData[0].value,
      baik: histogramData[1].value,
      cukup: histogramData[2].value,
      risiko: histogramData[3].value,
      remedial: histogramData[4].value
    };

    try {
      const sekolahId = guruState.activeSekolahId;
      const params = new SvelteURLSearchParams();
      if (guruState.activeTahunId) params.set('tahun_ajaran_id', String(guruState.activeTahunId));
      if (guruState.activeSemesterId) params.set('semester_id', String(guruState.activeSemesterId));
      if (force) params.set('force', 'true');

      const url = `${apiUrl}/api/guru/sekolah/${sekolahId}/analitik-meso-diniyah?${params.toString()}`;
      const res = await fetch(url, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(payload),
        credentials: 'include'
      });
      if (!res.ok) {
        throw new Error(await extractApiError(res, 'Ringkasan AI belum dapat dimuat saat ini. Silakan coba lagi sebentar.'));
      }
      const data = await res.json();
      if (reqToken !== mesoToken) return;

      aiHtmlMeso = data.ai_html || '';
    } catch (err) {
      if (reqToken === mesoToken) {
        errorAiMeso = err.message;
      }
    } finally {
      if (reqToken === mesoToken) {
        loadingAiMeso = false;
      }
    }
  }

  async function runAiSiswa(siswaId, force = false) {
    const reqToken = ++siswaToken;
    loadingAiSiswa = true;
    errorAiSiswa = '';
    aiHtmlSiswa = '';

    try {
      const sekolahId = guruState.activeSekolahId;
      const taId = guruState.activeTahunId;
      const semId = guruState.activeSemesterId;
      const params = new SvelteURLSearchParams();
      if (taId) params.set('tahun_ajaran_id', String(taId));
      if (semId) params.set('semester_id', String(semId));
      if (force) params.set('force', 'true');

      const url = `${apiUrl}/api/guru/sekolah/${sekolahId}/siswa/${siswaId}/analitik-diniyah?${params.toString()}`;
      const res = await fetch(url, { credentials: 'include' });
      if (!res.ok) {
        throw new Error(await extractApiError(res, 'Ringkasan AI belum dapat dimuat saat ini. Silakan coba lagi sebentar.'));
      }
      const data = await res.json();
      if (reqToken !== siswaToken) return;

      aiHtmlSiswa = data.ai_html || '';
    } catch (err) {
      if (reqToken === siswaToken) {
        errorAiSiswa = err.message;
      }
    } finally {
      if (reqToken === siswaToken) {
        loadingAiSiswa = false;
      }
    }
  }
</script>

<svelte:head>
  <title>Rincian Analitik Kelas {tingkat} - SIAKAD</title>
</svelte:head>

{#if !guruState.activeSekolahId}
  <div class="empty-state">
    <Icon name="grid" size={48} />
    <h3>Pilih Jenjang Sekolah</h3>
    <p>Silakan pilih jenjang sekolah terlebih dahulu untuk melihat rincian analitik kelas.</p>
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
  <div class="page-container" style="display: {selectedSiswa ? 'none' : 'flex'}">
    <button type="button" class="back-button" onclick={() => goto('/guru/analitik')}>
      <Icon name="arrowLeft" size={18} /> Kembali ke Dashboard Utama
    </button>

    <div class="header">
      <div>
        <h1 class="page-title">Rincian Analitik: Kelas {tingkat}</h1>
        <p class="page-subtitle">
          Bedah tuntas ketuntasan belajar per mata pelajaran hingga individu siswa
          {#if selectedSekolah?.nama_sekolah}
            — <strong>{selectedSekolah.nama_sekolah}</strong>
          {/if}.
        </p>
      </div>
      <div class="filters">
        <div class="select-input">{guruState.activeTahunName}</div>
        <button
          type="button"
          class="btn-detail"
          onclick={() =>
            loadData(guruState.activeSekolahId, guruState.activeTahunId, guruState.activeSemesterId, tingkat)}
          disabled={loadingData}
        >
          <Icon name="refreshCw" size={15} />
          {loadingData ? 'Memuat...' : 'Muat Ulang'}
        </button>
      </div>
    </div>

    {#if loadingData}
      <div class="loading-state">
        <Icon name="refreshCw" size={24} class="spin" />
        <p>Memuat rincian...</p>
      </div>
    {:else if error}
      <div class="alert-error">{error}</div>
    {:else if dataDiniyah.length === 0}
      <div class="empty-state">
        <Icon name="pieChart" size={44} />
        <h3>Belum Ada Data Nilai</h3>
        <p>Belum ada nilai Diniyah yang tercatat untuk Kelas {tingkat} pada periode aktif ini.</p>
      </div>
    {:else}
      <div class="section-divider">
        <h2>Analisis Rinci per Mata Pelajaran</h2>
        <div class="line"></div>
        <select
          class="select-input highlight"
          aria-label="Pilih mata pelajaran Diniyah"
          bind:value={selectedMapel}
        >
          {#each mapelList as m (m)}
            <option value={m}>Pilih Mapel: {m}</option>
          {/each}
        </select>
      </div>

      <div class="kpi-grid">
        <div class="kpi-card">
          <div class="kpi-title">Rata-Rata ({selectedRombel === 'all' ? 'Semua Rombel' : selectedRombel}) <Icon name="info" size={16}/></div>
          <div class="kpi-value" style="color: {getColor(kpiAvg)}">{kpiAvg.toFixed(2)}</div>
        </div>
        <div class="kpi-card">
          <div class="kpi-title">Siswa Tuntas (&ge;70) <Icon name="checkCircle" size={16}/></div>
          <div class="kpi-value" style="color: #4ade80">{Math.round(kpiTuntas)}%</div>
        </div>
        <div class="kpi-card">
          <div class="kpi-title">Siswa Risiko (60-69) <Icon name="alertTriangle" size={16}/></div>
          <div class="kpi-value" style="color: #fb923c">{kpiRisiko} Siswa</div>
        </div>
        <div class="kpi-card">
          <div class="kpi-title">Siswa Remedial (&lt;60) <Icon name="alertTriangle" size={16}/></div>
          <div class="kpi-value" style="color: #ef4444">{kpiRemedial} Siswa</div>
        </div>
      </div>

      <div class="chart-card">
        <div class="chart-header">
          <div>
            <h2 class="chart-title">Distribusi Nilai Siswa</h2>
            <p class="chart-subtitle">Lihat sebaran nilai akhir. <b>Klik pada batang grafik untuk melihat daftar siswa.</b></p>
          </div>
          <select
            class="select-input"
            aria-label="Filter rombel kelas"
            bind:value={selectedRombel}
          >
            <option value="all">Semua Rombel</option>
            {#each rombelList as r (r)}
              <option value={r}>Rombel {r}</option>
            {/each}
          </select>
        </div>

        <!-- AI MESO -->
        <div class="ai-insight-box">
          <div class="ai-header-flex">
            <div class="ai-title"><Icon name="pieChart" size={20} /> Evaluasi Mengajar Kelas (AI)</div>
            <div style="display:flex; gap:0.5rem; flex-wrap:wrap;">
              <button
                type="button"
                class="btn-ai"
                onclick={() => runAiMeso(Boolean(aiHtmlMeso))}
                disabled={loadingAiMeso || activeData.length === 0}
              >
                <Icon name="refreshCw" size={16} /> {aiHtmlMeso ? 'Perbarui Analisis' : 'Evaluasi Kelas Ini'}
              </button>
            </div>
          </div>
          <p style="font-size: 0.85rem; color: var(--color-text-muted); margin-bottom: 1rem;">
            Gunakan kecerdasan buatan Gemini untuk menganalisis bentuk distribusi nilai seisi kelas dan mengevaluasi efektivitas metode mengajar guru.
          </p>

          {#if loadingAiMeso}
            <div class="ai-skeleton">
              <div class="skel-line w-100"></div>
              <div class="skel-line w-100"></div>
              <div class="skel-line w-80"></div>
            </div>
          {:else if errorAiMeso}
            <div class="alert-error">
              <Icon name="alertTriangle" size={20} /> {errorAiMeso}
            </div>
          {:else if aiHtmlMeso}
            <div class="ai-result">
              <ul style="padding-left:1.2rem; margin:0;">
                <!-- Disanitasi melalui sanitizeAiHtml() sebelum dirender -->
                <!-- eslint-disable-next-line svelte/no-at-html-tags -->
                {@html sanitizeAiHtml(aiHtmlMeso)}
              </ul>
            </div>
          {/if}
        </div>

        <div style="margin-top: 1.5rem; min-height: 350px;">
          <BarChart
            data={histogramData}
            max={maxHistogramValue}
            labelFormat={(v) => v + ' Siswa'}
            onBarClick={handleBarClick}
          />
        </div>

        {#if drilledCategory}
          <div id="drilledSection" class="drilled-students-container">
            <div style="display:flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 1rem;">
              <div>
                <h3 style="font-size: 1rem; color: var(--color-text-main); margin:0;">
                  Daftar Siswa Kategori: <span>{drilledCategory}</span> ({drilledStudents.length} siswa)
                </h3>
                <p style="font-size: 0.85rem; color: var(--color-text-muted); margin-top:0.25rem;">Klik kartu siswa untuk membuka Halaman Profil Rinci.</p>
              </div>
              <div class="autocomplete-container" style="margin: 0; width: 250px;">
                <Icon name="search" size={16} class="search-icon" />
                <input
                  type="text"
                  bind:value={searchQuery}
                  aria-label="Cari siswa dalam kategori"
                  class="student-search-input"
                  placeholder="Cari Siswa..."
                />
                {#if searchQuery}
                  <button
                    type="button"
                    class="search-clear-btn"
                    aria-label="Hapus pencarian"
                    onclick={() => (searchQuery = '')}
                  >
                    &times;
                  </button>
                {/if}
              </div>
            </div>

            <div class="drilled-students-grid">
              {#each filteredDrilledStudents as siswa (`${siswa.id}-${siswa.mapel || ''}`)}
                <button type="button" class="student-mini-card" onclick={() => handleSiswaClick(siswa)}>
                  <div style="text-align:left; min-width:0;">
                    <div class="smc-name">{siswa.nama}</div>
                    <div style="font-size: 0.8rem; color: #64748b;">Rombel {siswa.rombel || '-'}</div>
                  </div>
                  <div class="smc-score" style="color: {getColor(siswa.nilai)}">{formatScore(siswa.nilai)}</div>
                </button>
              {/each}
              {#if filteredDrilledStudents.length === 0}
                <div style="grid-column: 1/-1; padding: 2rem; text-align: center; color: #94a3b8; border: 1px dashed #cbd5e1; border-radius: 8px;">
                  Tidak ada siswa yang ditemukan.
                </div>
              {/if}
            </div>
          </div>
        {/if}
      </div>
    {/if}
  </div>

  <!-- ========================================== -->
  <!-- HALAMAN PROFIL SISWA (MUNCUL JIKA DIKLIK) -->
  <!-- ========================================== -->
  {#if activeSiswaRecord}
    <div id="studentProfile" class="page-container">
      <button
        type="button"
        class="back-button"
        onclick={() => {
          siswaToken++;
          selectedSiswa = null;
          loadingAiSiswa = false;
          if (typeof window !== 'undefined') {
            const url = new URL(window.location.href);
            url.searchParams.delete('siswa_id');
            replaceState(url, {});
          }
        }}
      >
        <Icon name="arrowLeft" size={18} /> Kembali ke Rincian Kelas
      </button>

      <div class="header">
        <div>
          <h1 class="page-title">{activeSiswaRecord.nama}</h1>
          <p class="page-subtitle">
            Kelas {tingkat} | Rombel: {activeSiswaRecord.rombel || '-'} | Mapel Terpilih: {activeSiswaRecord.mapel || selectedMapel}
          </p>
        </div>
      </div>

      <div class="chart-card" style="margin-top: 1.5rem;">
        <div class="chart-header">
          <div>
            <h2 class="chart-title">Rincian Komponen Nilai (Mikro)</h2>
            <p class="chart-subtitle">Lihat kontribusi nilai UH, PTS, dan PAS terhadap Nilai Akhir {activeSiswaRecord.mapel || selectedMapel}.</p>
          </div>
        </div>

        <div class="komponen-grid">
          <div class="komponen-card">
            <span class="komponen-label">Rata-Rata UH</span>
            <strong class="komponen-val">{formatScore(activeSiswaRecord.rata_uh)}</strong>
          </div>
          <div class="komponen-card">
            <span class="komponen-label">NA PTS</span>
            <strong class="komponen-val">{formatScore(activeSiswaRecord.na_pts)}</strong>
            <span class="komponen-sub">Murni PTS: {formatScore(activeSiswaRecord.murni_pts)}</span>
          </div>
          <div class="komponen-card">
            <span class="komponen-label">PAS</span>
            <strong class="komponen-val">{formatScore(activeSiswaRecord.pas)}</strong>
          </div>
          <div class="komponen-card highlight">
            <span class="komponen-label">Nilai Akhir Rapor</span>
            <strong class="komponen-val" style="color: {getColor(activeSiswaRecord.nilai)}">
              {formatScore(activeSiswaRecord.nilai)}
            </strong>
          </div>
        </div>

        {#if studentMapelRows.length > 1}
          <div class="student-mapel-section">
            <div class="student-mapel-title">Ringkasan Mapel Lain untuk {activeSiswaRecord.nama}:</div>
            <div class="student-mapel-list">
              {#each studentMapelRows as row (`${row.id}-${row.mapel || ''}`)}
                <button
                  type="button"
                  class="student-mapel-pill"
                  class:active={(row.mapel || 'Tanpa Mapel') === (activeSiswaRecord.mapel || selectedMapel)}
                  onclick={() => {
                    selectedMapel = row.mapel || mapelList[0];
                    selectedSiswa = row;
                  }}
                >
                  <span>{row.mapel || 'Tanpa Mapel'}</span>
                  <strong style="color: {getColor(row.nilai)}">{formatScore(row.nilai)}</strong>
                </button>
              {/each}
            </div>
          </div>
        {/if}

        <!-- AI MIKRO -->
        <div class="ai-insight-box">
          <div class="ai-header-flex">
            <div class="ai-title"><Icon name="pieChart" size={20} /> Evaluasi Progres Historis & Mikro (AI)</div>
            <button
              type="button"
              class="btn-ai"
              onclick={() => runAiSiswa(activeSiswaRecord.id, true)}
              disabled={loadingAiSiswa}
            >
              <Icon name="refreshCw" size={16} /> Analisis Pertumbuhan Siswa
            </button>
          </div>
          <p style="font-size: 0.85rem; color: var(--color-text-muted); margin-bottom: 1rem;">
            Gunakan Gemini AI untuk membandingkan data historis antar periode, mendeteksi anomali pertumbuhan, dan mengevaluasi efektivitas proses belajar.
          </p>

          {#if loadingAiSiswa}
            <div class="ai-skeleton">
              <div class="skel-line w-100"></div>
              <div class="skel-line w-100"></div>
              <div class="skel-line w-80"></div>
            </div>
          {:else if errorAiSiswa}
            <div class="alert-error">
              <Icon name="alertTriangle" size={20} /> {errorAiSiswa}
            </div>
          {:else if aiHtmlSiswa}
            <div class="ai-result">
              <ul style="padding-left:1.2rem; margin:0;">
                <!-- Disanitasi melalui sanitizeAiHtml() sebelum dirender -->
                <!-- eslint-disable-next-line svelte/no-at-html-tags -->
                {@html sanitizeAiHtml(aiHtmlSiswa)}
              </ul>
            </div>
          {/if}
        </div>
      </div>
    </div>
  {/if}
{/if}

<style>
  .page-container {
    display: flex;
    flex-direction: column;
    width: 100%;
    padding-bottom: 4rem;
  }
  .header {
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    margin-bottom: 2rem;
    padding-bottom: 1rem;
    border-bottom: 2px solid var(--color-border, #e2e8f0);
  }
  .page-title {
    margin: 0;
    font-size: 1.5rem;
    color: var(--color-text-main, #1e293b);
    font-weight: 700;
  }
  .page-subtitle {
    margin: 0.25rem 0 0;
    font-size: 0.9rem;
    color: var(--color-text-muted, #64748b);
  }
  .filters {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 0.75rem;
  }
  .select-input {
    padding: 0.6rem 1rem;
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.5rem;
    background: var(--color-surface, #ffffff);
    font-weight: 500;
    color: var(--color-text-main, #1e293b);
  }
  .select-input.highlight {
    background: #f8fafc;
    border-color: #94a3b8;
    font-weight: 700;
  }
  .back-button {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 1rem;
    background: var(--color-surface, #fff);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.5rem;
    font-weight: 600;
    color: var(--color-text-main, #1e293b);
    cursor: pointer;
    transition: all 0.2s;
    margin-bottom: 1.5rem;
    align-self: flex-start;
  }
  .back-button:hover {
    background: var(--color-bg-body, #f8fafc);
    border-color: var(--color-primary, #22c55e);
    color: var(--color-primary, #22c55e);
  }

  .section-divider {
    display: flex;
    align-items: center;
    margin: 0 0 1.5rem 0;
    gap: 1rem;
  }
  .section-divider h2 {
    font-size: 1.2rem;
    font-weight: 700;
    white-space: nowrap;
    margin: 0;
  }
  .section-divider .line {
    height: 1px;
    background: var(--color-border, #e2e8f0);
    flex: 1;
  }

  .kpi-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 1.5rem;
    margin-bottom: 2rem;
  }
  .kpi-card {
    background: var(--color-surface, #fff);
    padding: 1.25rem;
    border-radius: 0.75rem;
    border: 1px solid var(--color-border, #e2e8f0);
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    box-shadow: 0 1px 3px rgba(0,0,0,0.05);
  }
  .kpi-title {
    font-size: 0.85rem;
    color: var(--color-text-muted, #64748b);
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-weight: 600;
  }
  .kpi-value {
    font-size: 1.8rem;
    font-weight: 800;
  }

  .chart-card {
    background: var(--color-surface, #ffffff);
    padding: 1.5rem;
    border-radius: 0.75rem;
    border: 1px solid var(--color-border, #e2e8f0);
    margin-bottom: 2rem;
    box-shadow: 0 1px 3px rgba(0,0,0,0.05);
  }
  .chart-header {
    padding-bottom: 1rem;
    border-bottom: 1px dashed var(--color-border, #e2e8f0);
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
  }
  .chart-title {
    font-size: 1.25rem;
    font-weight: 700;
    margin: 0;
    color: var(--color-text-main, #1e293b);
  }
  .chart-subtitle {
    font-size: 0.9rem;
    color: var(--color-text-muted, #64748b);
    margin: 0.25rem 0 0 0;
  }

  .ai-insight-box {
    margin-top: 1.5rem;
    border: 1px solid #e0c8ff;
    background: linear-gradient(to right, #fbf7ff, #ffffff);
    border-radius: 0.75rem;
    padding: 1.5rem;
    box-shadow: 0 4px 15px -3px rgba(139, 92, 246, 0.1);
  }
  .ai-header-flex {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1rem;
  }
  .ai-title {
    font-weight: 700;
    color: #7c3aed;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 1.1rem;
  }
  .btn-ai {
    background: linear-gradient(135deg, #8b5cf6, #d946ef);
    color: white;
    border: none;
    padding: 0.5rem 1.25rem;
    border-radius: 2rem;
    font-weight: 600;
    font-size: 0.85rem;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    transition: transform 0.2s, box-shadow 0.2s;
  }
  .btn-ai:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(139, 92, 246, 0.3);
  }
  .btn-ai:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }
  .ai-skeleton {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    margin-top: 1rem;
  }
  .skel-line {
    height: 12px;
    background: #e2e8f0;
    border-radius: 4px;
    animation: pulse 1.5s infinite ease-in-out;
  }
  .skel-line.w-100 { width: 100%; }
  .skel-line.w-80 { width: 80%; }
  @keyframes pulse {
    0% { opacity: 0.5; }
    50% { opacity: 1; }
    100% { opacity: 0.5; }
  }
  .ai-result {
    margin-top: 1rem;
    font-size: 0.95rem;
    line-height: 1.6;
    color: var(--color-text-main, #1e293b);
  }
  .alert-error {
    margin-top: 1rem;
    padding: 1rem;
    background: #fef2f2;
    border: 1px solid #fecaca;
    border-radius: 0.5rem;
    color: #dc2626;
    font-size: 0.9rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .drilled-students-container {
    margin-top: 2rem;
    border-top: 1px dashed var(--color-border, #e2e8f0);
    padding-top: 2rem;
  }
  .autocomplete-container {
    position: relative;
    width: 100%;
  }
  :global(.search-icon) {
    position: absolute;
    left: 1rem;
    top: 50%;
    transform: translateY(-50%);
    color: var(--color-text-muted, #64748b);
    pointer-events: none;
  }
  .student-search-input {
    width: 100%;
    box-sizing: border-box;
    padding: 0.6rem 2.2rem 0.6rem 2.5rem;
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.5rem;
    background: var(--color-bg-body, #f8fafc);
    font-size: 0.9rem;
    outline: none;
  }
  .student-search-input:focus {
    border-color: var(--color-primary, #22c55e);
  }
  .search-clear-btn {
    position: absolute;
    right: 0.55rem;
    top: 50%;
    transform: translateY(-50%);
    width: 24px;
    height: 24px;
    border: none;
    border-radius: 999px;
    background: #e2e8f0;
    color: #475569;
    font-size: 1rem;
    line-height: 1;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }
  .search-clear-btn:hover {
    background: #cbd5e1;
    color: #0f172a;
  }
  .drilled-students-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    gap: 1rem;
    margin-top: 1rem;
  }
  .student-mini-card {
    width: 100%;
    text-align: left;
    font-family: inherit;
    background: var(--color-bg-body, #f8fafc);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.5rem;
    padding: 1rem;
    cursor: pointer;
    transition: all 0.2s;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 0.5rem;
  }
  .student-mini-card:hover {
    border-color: var(--color-primary, #22c55e);
    transform: translateY(-2px);
    box-shadow: 0 4px 6px -1px rgba(0,0,0,0.1);
  }
  .smc-name {
    font-weight: 600;
    font-size: 0.9rem;
    color: var(--color-text-main, #1e293b);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 120px;
  }
  .smc-score {
    font-size: 1.2rem;
    font-weight: 800;
  }

  .loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 4rem 2rem;
    gap: 1rem;
    color: #64748b;
  }
  :global(.spin) {
    animation: spin 1s linear infinite;
  }
  @keyframes spin {
    100% { transform: rotate(360deg); }
  }

  .btn-detail {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.6rem 1rem;
    border-radius: 0.5rem;
    border: 1px solid var(--color-border, #e2e8f0);
    background: var(--color-surface, #ffffff);
    color: var(--color-text-main, #1e293b);
    font-size: 0.875rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }
  .btn-detail:hover:not(:disabled) {
    border-color: var(--color-primary, #22c55e);
    color: var(--color-primary, #22c55e);
    background: var(--color-bg-body, #f8fafc);
  }
  .btn-detail:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    padding: 3.5rem 1.5rem;
    gap: 0.75rem;
    color: var(--color-text-muted, #64748b);
    background: var(--color-surface, #ffffff);
    border: 1px dashed var(--color-border, #cbd5e1);
    border-radius: 0.75rem;
    margin-top: 1.5rem;
  }
  .empty-state h3 {
    margin: 0;
    color: var(--color-text-main, #1e293b);
    font-size: 1.15rem;
  }
  .empty-state p {
    margin: 0;
    max-width: 480px;
    font-size: 0.9rem;
    line-height: 1.5;
  }
  .komponen-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 1rem;
    margin-top: 1.5rem;
  }
  .komponen-card {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    padding: 1.1rem 1rem;
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.65rem;
    background: var(--color-bg-body, #f8fafc);
  }
  .komponen-card.highlight {
    background: var(--color-surface, #ffffff);
    border-width: 2px;
  }
  .komponen-label {
    font-size: 0.8rem;
    font-weight: 600;
    color: var(--color-text-muted, #64748b);
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }
  .komponen-val {
    font-size: 1.85rem;
    font-weight: 800;
    color: var(--color-text-main, #1e293b);
    line-height: 1.15;
  }
  .komponen-sub {
    font-size: 0.78rem;
    color: var(--color-text-muted, #64748b);
  }
  .student-mapel-section {
    margin-top: 1.5rem;
    padding-top: 1.25rem;
    border-top: 1px dashed var(--color-border, #e2e8f0);
  }
  .student-mapel-title {
    font-size: 0.875rem;
    font-weight: 600;
    color: var(--color-text-main, #1e293b);
    margin-bottom: 0.75rem;
  }
  .student-mapel-list {
    display: flex;
    flex-wrap: wrap;
    gap: 0.65rem;
  }
  .student-mapel-pill {
    display: inline-flex;
    align-items: center;
    gap: 0.65rem;
    padding: 0.5rem 0.85rem;
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 0.5rem;
    background: var(--color-bg-body, #f8fafc);
    color: var(--color-text-main, #1e293b);
    font-size: 0.85rem;
    font-family: inherit;
    cursor: pointer;
    transition: all 0.2s;
  }
  .student-mapel-pill:hover {
    border-color: var(--color-primary, #22c55e);
  }
  .student-mapel-pill.active {
    border-color: var(--color-primary, #22c55e);
    background: var(--color-surface, #ffffff);
    box-shadow: 0 2px 6px rgba(34, 197, 94, 0.14);
    font-weight: 600;
  }

  @media (max-width: 768px) {
    .header { flex-direction: column; align-items: flex-start; gap: 0.75rem; }
    .filters { width: 100%; flex-wrap: wrap; }
    .kpi-grid { grid-template-columns: repeat(2, 1fr); }
    .komponen-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .chart-header { flex-direction: column; gap: 1rem; }
    .section-divider { flex-wrap: wrap; }
    .section-divider .select-input { width: 100%; }
    .drilled-students-grid { grid-template-columns: 1fr; }
  }
</style>
