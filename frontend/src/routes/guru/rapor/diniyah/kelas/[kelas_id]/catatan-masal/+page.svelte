<script>
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import Icon from '$lib/components/ui/Icon.svelte';
  import { goto } from '$app/navigation';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import { guruState } from '$lib/guruState.svelte.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let kelasId = $derived($page.params.kelas_id);
  let kelasLabel = $derived($page.url.searchParams.get('kelas') || `Kelas #${kelasId}`);
  let rombel = $derived($page.url.searchParams.get('rombel') || '__kosong__');
  let rombelText = $derived(rombel === '__kosong__' ? 'Tanpa Rombel' : `Rombel ${rombel}`);
  let sekolahId = $derived($page.url.searchParams.get('sekolah_id') || String(guruState.activeSekolahId || '1'));
  let paramTaId = $derived($page.url.searchParams.get('tahun_ajaran_id') || String(guruState.activeTahunId || ''));
  let paramSemId = $derived($page.url.searchParams.get('semester_id') || String(guruState.activeSemesterId || ''));

  let loading = $state(false);
  let generating = $state(false);
  let saving = $state(false);
  let hasUnsavedChanges = $state(false);
  let error = $state('');

  // data = [{ siswa_id, nama, nisn, rata_rata, predikat, mapelTertinggi, mapelTerendah, catatan }]
  let siswaData = $state([]);
  let bankCatatanList = $state([]);
  let searchQuery = $state('');
  let filteredSiswa = $derived(
    siswaData.filter((s) => (s.nama || '').toLowerCase().includes(searchQuery.toLowerCase()))
  );

  onMount(loadData);

  function scoreToPredicate(score, kriteriaArray = []) {
    if (kriteriaArray.length > 0) {
      for (const k of kriteriaArray) {
        if (score >= k.min && score <= k.max) {
          return k.indo || k.arab;
        }
      }
    }
    if (score >= 90) return 'Mumtaz';
    if (score >= 80) return 'Jayyid Jiddan';
    if (score >= 70) return 'Jayyid';
    if (score >= 60) return 'Maqbul';
    return "Dha'if";
  }

  async function loadData() {
    loading = true;
    error = '';
    hasUnsavedChanges = false;
    try {
      // 1. Ambil data rapor diniyah masal untuk kalkulasi rata-rata
      const params = new URLSearchParams({ rombel });
      if (paramTaId) params.set('tahun_ajaran_id', paramTaId);
      if (paramSemId) params.set('semester_id', paramSemId);
      const resRapor = await fetch(`${apiUrl}/api/guru/kelas/${kelasId}/rapor-diniyah-masal?${params.toString()}`, {
        credentials: 'include'
      });
      if (!resRapor.ok) throw new Error('Gagal memuat data rapor diniyah');
      const raporData = await resRapor.json();

      // 2. Ambil catatan rapor yang sudah ada
      const paramsCatatan = new URLSearchParams({
        jenis_rapor: 'diniyah',
        sekolah_id: sekolahId,
        rombel
      });
      if (paramTaId) paramsCatatan.set('tahun_ajaran_id', paramTaId);
      if (paramSemId) paramsCatatan.set('semester_id', paramSemId);
      const resCatatan = await fetch(`${apiUrl}/api/guru/kelas/${kelasId}/catatan-rapor?${paramsCatatan.toString()}`, {
        credentials: 'include'
      });
      let existingCatatan = [];
      if (resCatatan.ok) {
        const body = await resCatatan.json();
        existingCatatan = body.catatan || [];
      }

      // 3. Ambil kriteria penilaian diniyah & bank catatan diniyah
      let kriteriaPenilaian = [];
      try {
        const [resKriteria, resBank] = await Promise.all([
          fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/konfigurasi-nilai-diniyah`, { credentials: 'include' }),
          fetch(`${apiUrl}/api/guru/bank-catatan-diniyah`, { credentials: 'include' })
        ]);
        if (resKriteria.ok) {
          const konfigBody = await resKriteria.json();
          kriteriaPenilaian = konfigBody.kriteria_penilaian || [];
        }
        if (resBank.ok) {
          bankCatatanList = (await resBank.json()) || [];
        }
      } catch (err) {
        console.warn("Gagal mengambil kriteria/bank catatan diniyah, menggunakan fallback.", err);
      }

      // Map catatan
      const map = {};
      existingCatatan.forEach(c => {
        map[c.siswa_id] = c.catatan;
      });

      // Process data siswa & hitung rata-rata
      siswaData = (raporData || []).map(item => {
        const mapelNilai = item.mapel_nilai || [];
        let total = 0;
        let count = 0;
        let highestMapel = null;
        let lowestMapel = null;
        
        mapelNilai.forEach(mn => {
          if (mn.nilai && typeof mn.nilai.nilai_rapor === 'number') {
            total += mn.nilai.nilai_rapor;
            count++;
            if (!highestMapel || mn.nilai.nilai_rapor > highestMapel.nilai.nilai_rapor) highestMapel = mn;
            if (!lowestMapel || mn.nilai.nilai_rapor < lowestMapel.nilai.nilai_rapor) lowestMapel = mn;
          }
        });

        const rataRata = count > 0 ? (total / count) : 0;
        
        return {
          siswa_id: item.siswa.id,
          nama: item.siswa.nama_lengkap,
          nisn: item.siswa.nisn,
          rata_rata: rataRata,
          mapelTertinggi: highestMapel,
          mapelTerendah: lowestMapel,
          catatan: map[item.siswa.id] || '',
          predikat: scoreToPredicate(rataRata, kriteriaPenilaian)
        };
      }).sort((a, b) => a.nama.localeCompare(b.nama));

    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }

  async function generateAutoCatatan() {
    if (siswaData.some((s) => (s.catatan || '').trim().length > 0)) {
      const ok = await modalStore.show({
        title: 'Timpa Catatan Yang Ada?',
        message: 'Sebagian siswa sudah memiliki catatan. Generate Otomatis akan menimpa catatan dengan template yang sesuai. Lanjutkan?',
        confirmText: 'Ya, Generate & Timpa',
        cancelText: 'Batal',
        variant: 'warning'
      });
      if (!ok) return;
    }

    generating = true;
    try {
      if (bankCatatanList.length === 0) {
        const resBank = await fetch(`${apiUrl}/api/guru/bank-catatan-diniyah`, { credentials: 'include' });
        if (resBank.ok) {
          bankCatatanList = (await resBank.json()) || [];
        }
      }

      siswaData = siswaData.map(s => {
        let cat;
        const predTarget = (s.predikat || '').toLowerCase();
        const matchingBank = bankCatatanList.filter((b) => (b.predikat || '').toLowerCase() === predTarget);
        if (matchingBank.length > 0) {
          const picked = matchingBank[Math.floor(Math.random() * matchingBank.length)];
          cat = picked.teks_catatan || '';
        } else if (s.rata_rata >= 90) {
          cat = 'Alhamdulillah, pencapaian yang sangat baik dalam pelajaran Diniyah. Pertahankan dan tingkatkan terus belajarnya.';
        } else if (s.rata_rata >= 80) {
          cat = 'Pencapaian yang baik dalam pelajaran Diniyah. Terus semangat belajar dan murajaah.';
        } else if (s.rata_rata >= 70) {
          cat = 'Pencapaian cukup baik. Tingkatkan lagi kefokusan dan semangat belajarnya.';
        } else if (s.rata_rata > 0) {
          cat = 'Perlu bimbingan dan motivasi lebih dalam belajar Diniyah. Tetap semangat dan jangan menyerah.';
        } else {
          cat = s.catatan || '';
        }

        if (cat) {
          const mapelTertinggi = s.mapelTertinggi?.mapel?.nama_mapel || '-';
          const mapelTerendah = s.mapelTerendah?.mapel?.nama_mapel || '-';
          cat = cat
            .replaceAll('[MAPEL_TERTINGGI]', mapelTertinggi)
            .replaceAll('[MAPEL_TERENDAH]', mapelTerendah);
        }

        return { ...s, catatan: cat };
      });
      hasUnsavedChanges = true;
      toastStore.show('Catatan otomatis berhasil di-generate', 'success');
    } finally {
      generating = false;
    }
  }

  async function handleBack() {
    if (hasUnsavedChanges) {
      const ok = await modalStore.show({
        title: 'Perubahan Belum Disimpan',
        message: 'Perubahan catatan pada halaman ini belum disimpan. Kembali tanpa menyimpan?',
        confirmText: 'Ya, Keluar',
        cancelText: 'Batal',
        variant: 'warning'
      });
      if (!ok) return;
    }
    goto('/guru/rapor/diniyah');
  }

  async function simpanSemua() {
    saving = true;
    try {
      const payload = {
        tahun_ajaran_id: parseInt(paramTaId) || Number(guruState.activeTahunId) || 0,
        semester_id: parseInt(paramSemId) || Number(guruState.activeSemesterId) || 0,
        sekolah_id: Number(sekolahId),
        jenis_rapor: 'diniyah',
        data: siswaData.map(s => ({
          siswa_id: s.siswa_id,
          catatan: s.catatan || ''
        }))
      };

      const res = await fetch(`${apiUrl}/api/guru/catatan-rapor`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      });

      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal menyimpan catatan masal');
      }

      hasUnsavedChanges = false;
      toastStore.show('Catatan masal berhasil disimpan', 'success');
      setTimeout(() => {
        goto('/guru/rapor/diniyah');
      }, 800);
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      saving = false;
    }
  }
</script>

<svelte:head>
  <title>Catatan Masal Diniyah - {kelasLabel}</title>
</svelte:head>

<div class="page-container">
  <div class="page-header-actions">
    <div>
      <button
        type="button"
        class="back-link"
        onclick={handleBack}
      >
        <Icon name="arrowLeft" size={16} /> Kembali
      </button>
      <h1 class="page-title">Catatan Masal Diniyah</h1>
      <p class="page-subtitle">{kelasLabel} · {rombelText} · {siswaData.length} siswa</p>
    </div>

    <div class="action-buttons">
      <div class="search-bar">
        <Icon name="search" size={16} class="search-icon" />
        <input type="text" bind:value={searchQuery} placeholder="Cari nama siswa..." class="search-input" />
        {#if searchQuery}
          <button type="button" class="btn-clear-search" aria-label="Hapus pencarian" onclick={() => (searchQuery = '')}>
            ×
          </button>
        {/if}
      </div>
      <button type="button" class="btn-action-secondary" onclick={generateAutoCatatan} disabled={generating || loading || saving || siswaData.length === 0}>
        <Icon name="zap" size={16} /> {generating ? 'Memproses...' : 'Generate Otomatis'}
      </button>
      <button type="button" class="btn-action-primary" onclick={simpanSemua} disabled={saving || generating || loading || siswaData.length === 0}>
        <Icon name="save" size={16} /> {saving ? 'Menyimpan...' : 'Simpan Semua'}
      </button>
    </div>
  </div>

  {#if error}
    <div class="alert-error">{error}</div>
  {/if}

  {#if loading}
    <div class="loading-state">Memuat data...</div>
  {:else if siswaData.length === 0}
    <div class="empty-state-feature">
      <Icon name="users" size={48} />
      <h3>Tidak Ada Siswa</h3>
      <p>Belum ada siswa atau data rapor di kelas ini.</p>
    </div>
  {:else if filteredSiswa.length === 0}
    <div class="empty-state-feature">
      <Icon name="search" size={40} />
      <h3>Tidak ada siswa yang cocok dengan "{searchQuery}"</h3>
      <button type="button" class="btn-reset-filter" onclick={() => (searchQuery = '')}>
        Reset Pencarian
      </button>
    </div>
  {:else}
    <div class="table-container">
      <table class="data-table">
        <thead>
          <tr>
            <th style="width: 5%;">No</th>
            <th style="width: 25%;">Nama Siswa</th>
            <th style="width: 10%; text-align: center;">Rata-rata Nilai</th>
            <th style="width: 60%;">Catatan Rapor</th>
          </tr>
        </thead>
        <tbody>
          {#each filteredSiswa as siswa, index (siswa.siswa_id)}
            <tr>
              <td class="text-center">{index + 1}</td>
              <td>
                <div class="siswa-nama">{siswa.nama}</div>
                <div class="siswa-nisn">NISN: {siswa.nisn}</div>
              </td>
              <td class="text-center">
                <span class="badge {siswa.rata_rata >= 70 ? 'badge-success' : 'badge-warning'}">
                  {siswa.rata_rata.toFixed(1)}
                </span>
              </td>
              <td>
                <textarea
                  class="form-input"
                  style="width: 100%; resize: vertical; min-height: 60px;"
                  rows="2"
                  placeholder="Ketik catatan di sini..."
                  bind:value={siswa.catatan}
                  oninput={() => (hasUnsavedChanges = true)}
                ></textarea>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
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
    align-items: flex-end;
    gap: 1rem;
    margin-bottom: 1.5rem;
  }

  .back-link {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    margin-bottom: 0.75rem;
    color: #475569;
    font-size: 0.85rem;
    font-weight: 800;
    text-decoration: none;
    background: none;
    border: none;
    padding: 0;
    cursor: pointer;
    font-family: inherit;
  }

  .back-link:hover {
    color: #6366f1;
  }

  .search-bar {
    display: inline-flex;
    align-items: center;
    background: #fff;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    padding: 0.5rem 0.85rem;
    gap: 0.5rem;
    width: 250px;
    box-shadow: 0 1px 2px rgba(0,0,0,0.05);
  }
  :global(.search-icon) {
    color: #94a3b8;
    flex-shrink: 0;
  }
  .btn-clear-search {
    background: #e2e8f0;
    color: #475569;
    border: none;
    border-radius: 50%;
    width: 20px;
    height: 20px;
    font-size: 0.85rem;
    line-height: 1;
    cursor: pointer;
    flex-shrink: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }
  .btn-clear-search:hover {
    background: #cbd5e1;
  }
  .btn-reset-filter {
    margin-top: 0.75rem;
    background: #4f46e5;
    color: #fff;
    border: none;
    border-radius: 8px;
    padding: 0.55rem 1.1rem;
    font-weight: 700;
    font-size: 0.875rem;
    cursor: pointer;
    font-family: inherit;
  }
  .search-input {
    border: none;
    background: transparent;
    font-size: 0.95rem;
    font-family: inherit;
    color: #1e293b;
    width: 100%;
    outline: none;
  }

  .page-title {
    margin: 0;
    font-size: 1.5rem;
    color: var(--color-text, #1e293b);
    font-weight: 800;
  }

  .page-subtitle {
    margin: 0.25rem 0 0;
    font-size: 0.9rem;
    color: var(--color-text-muted, #64748b);
    font-weight: 700;
  }
  
  .action-buttons {
    display: flex;
    gap: 0.5rem;
  }

  .btn-action-primary {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.6rem 1.25rem;
    border-radius: 8px;
    border: none;
    font-weight: 800;
    font-size: 0.9rem;
    font-family: inherit;
    cursor: pointer;
    background: var(--color-primary, #4f46e5);
    color: #fff;
    transition: all 0.2s;
  }
  
  .btn-action-primary:disabled {
    background: #94a3b8;
    cursor: not-allowed;
  }
  
  .btn-action-secondary {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.6rem 1.25rem;
    border-radius: 8px;
    border: 1px solid var(--color-primary, #4f46e5);
    font-weight: 800;
    font-size: 0.9rem;
    font-family: inherit;
    cursor: pointer;
    background: #fff;
    color: var(--color-primary, #4f46e5);
    transition: all 0.2s;
  }
  
  .btn-action-secondary:disabled {
    border-color: #cbd5e1;
    color: #94a3b8;
    cursor: not-allowed;
  }

  .form-input {
    background-color: var(--color-background, #f8fafc);
    border: 1px solid var(--color-border, #e2e8f0);
    color: var(--color-text, #1e293b);
    font-size: 0.9rem;
    border-radius: 8px;
    padding: 0.55rem 0.9rem;
    outline: none;
    transition: all 0.2s;
    font-family: inherit;
  }

  .form-input:focus {
    border-color: var(--color-primary, #4f46e5);
    box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
  }

  .table-container {
    background: #fff;
    border-radius: 12px;
    border: 1px solid #e2e8f0;
    overflow-x: auto;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.02);
  }

  .data-table {
    width: 100%;
    border-collapse: collapse;
    text-align: left;
  }

  .data-table th,
  .data-table td {
    padding: 1rem 1.25rem;
    border-bottom: 1px solid #e2e8f0;
  }

  .data-table th {
    background: #f8fafc;
    font-weight: 800;
    color: #475569;
    font-size: 0.85rem;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .data-table tbody tr:hover {
    background: #f8fafc;
  }

  .siswa-nama {
    font-weight: 800;
    color: #1e293b;
    font-size: 0.95rem;
    margin-bottom: 0.2rem;
  }

  .siswa-nisn {
    font-size: 0.8rem;
    color: #64748b;
    font-weight: 600;
  }

  .text-center {
    text-align: center;
  }
  
  .badge {
    display: inline-block;
    padding: 0.25rem 0.6rem;
    border-radius: 9999px;
    font-size: 0.85rem;
    font-weight: 800;
  }
  
  .badge-success {
    background-color: #dcfce7;
    color: #166534;
  }
  
  .badge-warning {
    background-color: #fef9c3;
    color: #854d0e;
  }

  .loading-state,
  .empty-state-feature {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 260px;
    text-align: center;
    color: #64748b;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 2rem;
    font-weight: 700;
  }

  .empty-state-feature h3 {
    margin: 1rem 0 0.35rem;
    color: #1e293b;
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
    .page-header-actions {
      flex-direction: column;
      align-items: stretch;
    }
    
    .action-buttons {
      width: 100%;
      flex-direction: column;
    }
    
    .btn-action-primary, .btn-action-secondary {
      width: 100%;
      justify-content: center;
    }
  }

  /* --- Mobile Card Layout Injected --- */
  @media (max-width: 768px) {
    .table-container {
      background: transparent !important;
      border: none !important;
      box-shadow: none !important;
      padding: 0 !important;
    }
    .data-table, .data-table tbody, .data-table tr, .data-table td {
      display: block;
      width: 100%;
    }
    .data-table thead {
      display: none;
    }
    .data-table tr {
      margin-bottom: 1.25rem;
      border: 1px solid #cbd5e1;
      border-radius: 12px;
      background: #fff;
      box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.05);
      overflow: hidden;
    }
    .data-table td {
      padding: 1rem;
      border-bottom: 1px solid #f1f5f9;
      text-align: left !important;
    }
    .data-table td:last-child {
      border-bottom: none;
      background-color: #f8fafc;
    }
    .siswa-nama {
      font-size: 1.1rem;
      color: #0f172a;
    }
    .search-bar {
      width: 100%;
    }
    textarea, .form-input {
      width: 100% !important;
      min-width: 0 !important;
    }
  }
</style>

