<script>
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { SvelteURLSearchParams } from 'svelte/reactivity';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { mapTahsinMasalStudentEntry } from '$lib/components/guru/tahfizSyncHelpers.js';
  import { syncManager } from '$lib/syncManager.svelte.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let kelasId = $derived($page.params.kelasId);
  let kelasLabel = $derived($page.url.searchParams.get('kelas') || `Kelas #${kelasId}`);
  let rombel = $derived($page.url.searchParams.get('rombel') || '__kosong__');
  let rombelText = $derived(rombel === '__kosong__' ? 'Tanpa Rombel' : `Rombel ${rombel}`);
  let sekolahId = $derived($page.url.searchParams.get('sekolah_id') || '1');
  let jenisPenilaian = $derived($page.url.searchParams.get('jenis_penilaian') || 'semester');
  let tahunAjaranId = $derived($page.url.searchParams.get('tahun_ajaran_id'));
  let semesterId = $derived($page.url.searchParams.get('semester_id'));

  let siswaList = $state([]);
  let loading = $state(false);
  let error = $state('');
  let searchQuery = $state('');
  let statusFilter = $state('all'); // 'all' | 'graded' | 'draft' | 'ungraded'

  function getStatusNilai(s) {
    return s.statusNilai || (s.sudahDinilai ? 'graded' : 'ungraded');
  }

  // Reactive Stats
  let totalSiswa = $derived(siswaList.length);
  let jumlahDinilai = $derived(siswaList.filter((s) => getStatusNilai(s) === 'graded').length);
  let jumlahDraft = $derived(siswaList.filter((s) => getStatusNilai(s) === 'draft').length);
  let belumDinilai = $derived(siswaList.filter((s) => getStatusNilai(s) === 'ungraded').length);
  let progressPercent = $derived(
    totalSiswa > 0 ? Math.min(100, Math.round((jumlahDinilai / totalSiswa) * 100)) : 0
  );

  let filteredSiswa = $derived(
    siswaList.filter((s) => {
      const q = searchQuery.trim().toLowerCase();
      const matchSearch =
        !q ||
        (s.nama || '').toLowerCase().includes(q) ||
        (s.nisn && s.nisn.includes(q));
      if (!matchSearch) return false;

      const st = getStatusNilai(s);
      if (statusFilter === 'graded') return st === 'graded';
      if (statusFilter === 'draft') return st === 'draft';
      if (statusFilter === 'ungraded') return st === 'ungraded';
      return true;
    })
  );

  onMount(loadSiswa);

  async function loadSiswa() {
    siswaList = [];
    loading = true;
    error = '';
    try {
      const params = new SvelteURLSearchParams({
        mata_pelajaran: 'Tahsin',
        jenis_penilaian: jenisPenilaian,
        rombel
      });
      if (tahunAjaranId) params.append('tahun_ajaran_id', tahunAjaranId);
      if (semesterId) params.append('semester_id', semesterId);

      // Fetch masal tahsin V2
      let fetchedList = [];
      let masalLoaded = false;
      const resMasal = await fetch(
        `${apiUrl}/api/guru/kelas/${kelasId}/tahsin-v2-masal?${params.toString()}`,
        { credentials: 'include' }
      );

      if (resMasal.ok) {
        const rawMasal = await resMasal.json();
        if (Array.isArray(rawMasal)) {
          masalLoaded = true;
          fetchedList = rawMasal.map((item) =>
            mapTahsinMasalStudentEntry(item, {
              detailSegment: '/nilai-tahsin-v2/detail',
              jilidSegment: '/nilai-tahsin-v2/jilid',
              queue: syncManager.queue
            })
          );
        }
      }

      // Fallback endpoint hanya jika tahsin-v2-masal gagal
      if (!masalLoaded) {
        const res = await fetch(
          `${apiUrl}/api/guru/kelas/${kelasId}/nilai?${params.toString()}`,
          { credentials: 'include' }
        );
        if (!res.ok) {
          const body = await res.json().catch(() => ({}));
          throw new Error(body.message || 'Gagal memuat data siswa.');
        }
        const body = await res.json();
        fetchedList = (body.siswa || []).map((s) => ({
          id: s.siswa_id,
          nama: s.nama_lengkap || '-',
          nisn: s.nisn || '-',
          jilid: 1,
          sudahDinilai: false,
          nilai: null
        }));
      }

      siswaList = fetchedList;
    } catch (err) {
      if (siswaList.length === 0) {
        error = err.message || 'Gagal memuat data siswa.';
      }
    } finally {
      loading = false;
    }
  }

  function getInitials(name) {
    if (!name) return '?';
    const words = name.trim().split(/\s+/);
    if (words.length === 1) return words[0].slice(0, 2).toUpperCase();
    return (words[0][0] + words[1][0]).toUpperCase();
  }
</script>

<div class="page-container">
  <!-- TOP BREADCRUMB & HEADER -->
  <div class="page-header-actions">
    <div>
      <a class="back-link" href="/guru/input-nilai/tahsin-v2">
        <Icon name="arrowLeft" size={16} /> Kembali ke Pilih Kelas
      </a>
      <h1 class="page-title">{kelasLabel}</h1>
      <p class="page-subtitle">{rombelText} · {totalSiswa} siswa di rombel ini · Ujian Tahsin</p>
    </div>
  </div>

  {#if error}
    <div class="alert-error">{error}</div>
  {/if}

  <!-- PROGRESS HERO CARD KELAS -->
  <div class="class-progress-hero">
    <div class="progress-hero-top">
      <div class="hero-left">
        <span class="hero-tag">Progress Penilaian Tahsin</span>
        <h2 class="hero-title">{jumlahDinilai} dari {totalSiswa} Siswa Selesai Dinilai</h2>
        <p class="hero-desc">
          {#if totalSiswa === 0}
            Belum ada siswa terdaftar di kelas ini.
          {:else if progressPercent === 100}
            Alhamdulillah! Seluruh siswa di kelas ini sudah selesai dinilai tahsin.
          {:else if jumlahDraft > 0}
            Tersisa <strong>{belumDinilai} siswa</strong> belum dinilai dan <strong>{jumlahDraft} siswa</strong> berstatus draft (belum lengkap).
          {:else}
            Tersisa <strong>{belumDinilai} siswa</strong> yang belum memiliki nilai tahsin.
          {/if}
        </p>
      </div>
      <div class="hero-badge-container">
        <span class="hero-percent-badge" class:badge-all-done={progressPercent === 100 && totalSiswa > 0}>
          {progressPercent}% Selesai
        </span>
      </div>
    </div>
    <div class="hero-bar-track">
      <div
        class="hero-bar-fill"
        class:bar-all-done={progressPercent === 100 && totalSiswa > 0}
        style="width: {progressPercent}%"
      ></div>
    </div>
  </div>

  <!-- TOOLBAR: FILTER & SEARCH -->
  <div class="toolbar-section">
    <div class="filter-pills" role="tablist" aria-label="Filter status penilaian tahsin">
      <button
        type="button"
        role="tab"
        aria-selected={statusFilter === 'all'}
        class="filter-pill"
        class:active={statusFilter === 'all'}
        onclick={() => (statusFilter = 'all')}
      >
        Semua <span class="pill-count">{totalSiswa}</span>
      </button>

      <button
        type="button"
        role="tab"
        aria-selected={statusFilter === 'graded'}
        class="filter-pill"
        class:active={statusFilter === 'graded'}
        onclick={() => (statusFilter = 'graded')}
      >
        <span class="pill-icon">✓</span> Sudah Dinilai <span class="pill-count">{jumlahDinilai}</span>
      </button>

      {#if jumlahDraft > 0 || statusFilter === 'draft'}
        <button
          type="button"
          role="tab"
          aria-selected={statusFilter === 'draft'}
          class="filter-pill pill-draft"
          class:active={statusFilter === 'draft'}
          onclick={() => (statusFilter = 'draft')}
        >
          <span class="pill-icon">⚠️</span> Draft <span class="pill-count">{jumlahDraft}</span>
        </button>
      {/if}

      <button
        type="button"
        role="tab"
        aria-selected={statusFilter === 'ungraded'}
        class="filter-pill"
        class:active={statusFilter === 'ungraded'}
        onclick={() => (statusFilter = 'ungraded')}
      >
        <span class="pill-icon">⏳</span> Belum Dinilai <span class="pill-count">{belumDinilai}</span>
      </button>
    </div>

    <div class="search-box">
      <Icon name="search" size={16} class="search-icon" />
      <input
        type="text"
        placeholder="Cari nama siswa atau NISN..."
        class="form-input search-input"
        bind:value={searchQuery}
      />
      {#if searchQuery}
        <button
          type="button"
          class="search-clear-btn"
          onclick={() => (searchQuery = '')}
          aria-label="Hapus pencarian"
        >
          ×
        </button>
      {/if}
    </div>
  </div>

  <!-- STUDENT LIST -->
  {#if loading}
    <div class="loading-state">
      <div class="loading-spinner"></div>
      <span>Memuat data siswa kelas...</span>
    </div>
  {:else}
    <div class="student-list">
      {#each filteredSiswa as siswa (siswa.id)}
        {@const status = getStatusNilai(siswa)}
        <div
          class="student-row"
          class:row-graded={status === 'graded'}
          class:row-draft={status === 'draft'}
        >
          <div class="student-info-group">
            <div
              class="avatar-circle"
              class:avatar-graded={status === 'graded'}
              class:avatar-draft={status === 'draft'}
            >
              {getInitials(siswa.nama)}
            </div>
            <div class="student-text">
              <h3 class="student-nama">{siswa.nama}</h3>
              <p class="student-meta">
                {kelasLabel} · {rombelText} · NISN: {siswa.nisn}
                {#if (status === 'graded' || status === 'draft') && siswa.nilai}
                  · <span class="jilid-meta">Iqro {siswa.nilai.jilid || 1}</span>
                {/if}
              </p>
            </div>
          </div>

          <div class="student-right-actions">
            {#if status === 'graded'}
              <span class="status-badge badge-graded">
                <Icon name="check" size={13} /> Sudah Dinilai (Iqro {siswa.nilai?.jilid || siswa.jilid || 1})
                {#if siswa.nilai?.nilai_akhir}
                  · Skor: {siswa.nilai.nilai_akhir}
                {/if}
              </span>
              <a
                class="btn-action btn-edit"
                href={`/guru/input-nilai-tahsin-v2/${siswa.id}?kelas=${encodeURIComponent(`${kelasLabel} - ${rombelText}`)}&nama=${encodeURIComponent(siswa.nama)}&sekolah_id=${sekolahId}&kelas_id=${kelasId}&rombel=${encodeURIComponent(rombel)}&kelas_label=${encodeURIComponent(kelasLabel)}&jenis_penilaian=${encodeURIComponent(jenisPenilaian)}${tahunAjaranId ? `&tahun_ajaran_id=${tahunAjaranId}` : ''}${semesterId ? `&semester_id=${semesterId}` : ''}`}
              >
                <Icon name="edit" size={14} /> Edit Nilai
              </a>
            {:else if status === 'draft'}
              <span class="status-badge badge-draft">
                <Icon name="alertTriangle" size={13} /> Draft ({siswa.filledCount}/{siswa.totalCount} · Iqro {siswa.nilai?.jilid || siswa.jilid || 1})
              </span>
              <a
                class="btn-action btn-draft"
                href={`/guru/input-nilai-tahsin-v2/${siswa.id}?kelas=${encodeURIComponent(`${kelasLabel} - ${rombelText}`)}&nama=${encodeURIComponent(siswa.nama)}&sekolah_id=${sekolahId}&kelas_id=${kelasId}&rombel=${encodeURIComponent(rombel)}&kelas_label=${encodeURIComponent(kelasLabel)}&jenis_penilaian=${encodeURIComponent(jenisPenilaian)}${tahunAjaranId ? `&tahun_ajaran_id=${tahunAjaranId}` : ''}${semesterId ? `&semester_id=${semesterId}` : ''}`}
              >
                <Icon name="edit" size={14} /> Lanjutkan Nilai
              </a>
            {:else}
              <span class="status-badge badge-ungraded">
                <Icon name="clock" size={13} /> Belum Dinilai
              </span>
              <a
                class="btn-action btn-input"
                href={`/guru/input-nilai-tahsin-v2/${siswa.id}?kelas=${encodeURIComponent(`${kelasLabel} - ${rombelText}`)}&nama=${encodeURIComponent(siswa.nama)}&sekolah_id=${sekolahId}&kelas_id=${kelasId}&rombel=${encodeURIComponent(rombel)}&kelas_label=${encodeURIComponent(kelasLabel)}&jenis_penilaian=${encodeURIComponent(jenisPenilaian)}${tahunAjaranId ? `&tahun_ajaran_id=${tahunAjaranId}` : ''}${semesterId ? `&semester_id=${semesterId}` : ''}`}
              >
                <Icon name="plus" size={14} /> Input Nilai
              </a>
            {/if}
          </div>
        </div>
      {:else}
        <div class="empty-state">
          <Icon name="search" size={40} />
          <h4>Tidak Ada Siswa Ditemukan</h4>
          <p>
            {#if searchQuery}
              Tidak ada siswa yang cocok dengan "{searchQuery}".
            {:else if statusFilter === 'graded'}
              Belum ada siswa yang sudah selesai dinilai tahsin di kelas ini.
            {:else if statusFilter === 'draft'}
              Tidak ada siswa dengan nilai tahsin berstatus draft.
            {:else if statusFilter === 'ungraded'}
              Semua siswa di kelas ini sudah dinilai tahsin.
            {:else}
              Belum ada siswa yang terdaftar di kelas ini.
            {/if}
          </p>
          {#if searchQuery || statusFilter !== 'all'}
            <button
              type="button"
              class="btn-reset-filter"
              onclick={() => { searchQuery = ''; statusFilter = 'all'; }}
            >
              Reset Filter &amp; Pencarian
            </button>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .page-container {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    padding-bottom: 3rem;
  }

  .back-link {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    font-size: 0.85rem;
    font-weight: 600;
    color: #0b7c3d;
    text-decoration: none;
    margin-bottom: 0.5rem;
  }
  .back-link:hover {
    text-decoration: underline;
  }

  .page-title {
    margin: 0;
    font-size: 1.6rem;
    font-weight: 800;
    color: #0f172a;
  }

  .page-subtitle {
    margin: 0.25rem 0 0;
    font-size: 0.9rem;
    color: #64748b;
  }

  /* TOOLBAR */
  .toolbar-section {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 1rem;
    flex-wrap: wrap;
  }

  .filter-pills {
    display: flex;
    gap: 0.5rem;
    background: #f1f5f9;
    padding: 0.25rem;
    border-radius: 10px;
    border: 1px solid #e2e8f0;
  }

  .filter-pill {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.4rem 0.85rem;
    border-radius: 8px;
    border: none;
    background: transparent;
    font-size: 0.85rem;
    font-weight: 600;
    color: #64748b;
    cursor: pointer;
    transition: all 0.2s;
  }

  .filter-pill.active {
    background: #ffffff;
    color: #0f172a;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
  }

  .pill-count {
    font-size: 0.75rem;
    background: #e2e8f0;
    padding: 0.1rem 0.45rem;
    border-radius: 9999px;
  }

  .filter-pill.active .pill-count {
    background: #f1f5f9;
    color: #0f172a;
  }

  .search-box {
    position: relative;
    display: flex;
    align-items: center;
    min-width: 280px;
  }

  :global(.search-icon) {
    position: absolute;
    left: 0.85rem;
    color: #94a3b8;
    pointer-events: none;
  }

  .search-input {
    width: 100%;
    padding: 0.55rem 2rem 0.55rem 2.4rem;
    border-radius: 10px;
    border: 1px solid #cbd5e1;
    font-size: 0.88rem;
    outline: none;
    transition: border-color 0.2s;
    background: #fff;
  }

  .search-input:focus {
    border-color: #0b7c3d;
  }

  .search-clear-btn {
    position: absolute;
    right: 0.6rem;
    background: transparent;
    border: none;
    color: #94a3b8;
    font-size: 1.2rem;
    cursor: pointer;
    padding: 0 0.3rem;
  }

  /* STUDENT LIST */
  .student-list {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .student-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.25rem;
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    transition: all 0.2s ease;
  }

  .student-row:hover {
    border-color: #cbd5e1;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  }

  .student-row.row-graded {
    border-left: 4px solid #0b7c3d;
  }

  .student-row.row-draft {
    border-left: 4px solid #f59e0b;
  }

  .student-info-group {
    display: flex;
    align-items: center;
    gap: 1rem;
  }

  .avatar-circle {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    background: #f1f5f9;
    color: #475569;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 800;
    font-size: 0.95rem;
    flex-shrink: 0;
  }

  .avatar-circle.avatar-graded {
    background: #e6f7ec;
    color: #0b7c3d;
  }

  .avatar-circle.avatar-draft {
    background: #fffbeb;
    color: #d97706;
    border: 1px solid #fde68a;
  }

  .student-nama {
    margin: 0;
    font-size: 1rem;
    font-weight: 700;
    color: #0f172a;
  }

  .student-meta {
    margin: 0.2rem 0 0;
    font-size: 0.82rem;
    color: #64748b;
  }

  .jilid-meta {
    font-weight: 700;
    color: #0b7c3d;
  }

  .student-right-actions {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }

  .status-badge {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    font-size: 0.78rem;
    font-weight: 700;
    padding: 0.3rem 0.75rem;
    border-radius: 9999px;
    white-space: nowrap;
  }

  .badge-graded {
    background: #ecfdf5;
    color: #059669;
    border: 1px solid #a7f3d0;
  }
  .badge-draft {
    background: #fffbeb;
    color: #b45309;
    border: 1px solid #fde68a;
  }
  .badge-ungraded {
    background: #f8fafc;
    color: #64748b;
    border: 1px solid #cbd5e1;
  }
  .class-progress-hero {
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 14px;
    padding: 1.25rem;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.02);
  }
  .progress-hero-top {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
    margin-bottom: 0.9rem;
    flex-wrap: wrap;
  }
  .hero-tag {
    display: inline-block;
    font-size: 0.72rem;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: #059669;
    background: #ecfdf5;
    padding: 0.2rem 0.55rem;
    border-radius: 999px;
    margin-bottom: 0.35rem;
  }
  .hero-title {
    margin: 0;
    font-size: 1.15rem;
    font-weight: 800;
    color: #0f172a;
  }
  .hero-desc {
    margin: 0.25rem 0 0;
    font-size: 0.85rem;
    color: #64748b;
  }
  .hero-percent-badge {
    display: inline-flex;
    align-items: center;
    padding: 0.35rem 0.75rem;
    border-radius: 999px;
    background: #f1f5f9;
    color: #334155;
    font-size: 0.82rem;
    font-weight: 800;
  }
  .hero-percent-badge.badge-all-done {
    background: #dcfce7;
    color: #15803d;
  }
  .hero-bar-track {
    width: 100%;
    height: 9px;
    background: #f1f5f9;
    border-radius: 999px;
    overflow: hidden;
  }
  .hero-bar-fill {
    height: 100%;
    background: #10b981;
    border-radius: 999px;
    transition: width 0.35s ease;
  }
  .hero-bar-fill.bar-all-done {
    background: #059669;
  }
  .alert-error {
    background: #fef2f2;
    color: #dc2626;
    border: 1px solid #fecaca;
    padding: 0.85rem 1rem;
    border-radius: 10px;
    font-size: 0.9rem;
    font-weight: 600;
  }
  .btn-reset-filter {
    margin-top: 0.85rem;
    padding: 0.5rem 1rem;
    border-radius: 8px;
    border: 1px solid #cbd5e1;
    background: #ffffff;
    color: #334155;
    font-size: 0.85rem;
    font-weight: 700;
    cursor: pointer;
  }

  .btn-action {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.5rem 1rem;
    border-radius: 8px;
    font-size: 0.85rem;
    font-weight: 700;
    text-decoration: none;
    transition: all 0.2s;
    cursor: pointer;
    white-space: nowrap;
  }

  .btn-input {
    background: #0b7c3d;
    color: #ffffff;
    border: 1px solid #0b7c3d;
  }

  .btn-input:hover {
    background: #096833;
  }

  .btn-draft {
    background: #fffbeb;
    color: #b45309;
    border: 1px solid #fcd34d;
  }

  .btn-draft:hover {
    background: #fef3c7;
    border-color: #f59e0b;
    color: #92400e;
  }

  .btn-edit {
    background: #f8fafc;
    color: #334155;
    border: 1px solid #cbd5e1;
  }

  .btn-edit:hover {
    background: #f1f5f9;
    color: #0f172a;
  }

  .empty-state {
    text-align: center;
    padding: 3rem 1rem;
    color: #94a3b8;
  }
  .empty-state h4 {
    margin: 0.75rem 0 0.25rem;
    color: #334155;
  }
  .empty-state p {
    margin: 0;
    font-size: 0.88rem;
  }

  .loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 3rem;
    gap: 0.75rem;
    color: #64748b;
  }
  .loading-spinner {
    width: 32px;
    height: 32px;
    border: 3px solid #e2e8f0;
    border-top-color: #0b7c3d;
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }
  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  @media (max-width: 720px) {
    .page-header-actions {
      flex-direction: column;
      align-items: stretch;
    }

    .toolbar-section {
      flex-direction: column;
      align-items: stretch;
      gap: 0.75rem;
    }

    .filter-pills {
      width: 100%;
      display: flex;
    }

    .filter-pill {
      flex: 1;
      justify-content: center;
    }

    .search-box {
      width: 100%;
      min-width: 0;
    }

    .student-row {
      flex-direction: column;
      align-items: stretch;
      gap: 0.85rem;
      padding: 1rem;
    }

    .student-right-actions {
      width: 100%;
      justify-content: space-between;
      border-top: 1px solid #f1f5f9;
      padding-top: 0.75rem;
      flex-wrap: wrap;
      gap: 0.5rem;
    }

    .btn-action {
      flex: 1;
      justify-content: center;
    }
  }
</style>
