<script>
  import { onMount } from 'svelte';
  import Icon from '$lib/components/ui/Icon.svelte';
  import TahsinTab from '$lib/components/guru/konfigurasi/TahsinTab.svelte';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let sekolahList = $state([]);
  let selectedSekolahId = $state(0);
  let tahunAjaranList = $state([]);
  let selectedTaId = $state(0);
  let selectedSemesterId = $state(0);
  let loadingSekolah = $state(true);
  let loadingConfig = $state(false);
  let loadError = $state('');

  let isConfigured = $state(true);
  let availableSourceYears = $state([]);
  let copySourceKey = $state('');
  let copyingConfig = $state(false);
  let applyingTemplate = $state(false);

  let indikators = $state([]);
  let tahfizBobotDrafts = $state({});
  let savingTahfizBobot = $state(false);
  let totalMaksPerMateri = $state(0);
  let stats = $state({ tahfiz: 0, tasmi: 0, tahsin: 0, total: 0 });

  let aktifSambungAyat = $state(false);
  let tahsinSkorMin = $state(1);
  let tahsinSkorMaks = $state(100);
  let savingPengaturan = $state(false);

  // Modal Tambah/Edit Indikator
  let showModal = $state(false);
  let isEditing = $state(false);
  let editId = $state(0);
  let savingIndikator = $state(false);
  let deletingId = $state(0);
  let formIndikator = $state({
    nama: '',
    skor_min: 0,
    skor_maks: 100,
    bobot_persen: 0,
    urutan: 1,
    aktif: true
  });

  const selectedSekolah = $derived(
    sekolahList.find((s) => Number(s.id) === Number(selectedSekolahId)) || null
  );

  const selectedTahunObj = $derived(
    tahunAjaranList.find((t) => Number(t.id) === Number(selectedTaId)) || null
  );

  const availableSemesters = $derived(
    Array.isArray(selectedTahunObj?.semesters) ? selectedTahunObj.semesters : []
  );

  const selectedSemesterObj = $derived(
    availableSemesters.find((s) => Number(s.id) === Number(selectedSemesterId)) || null
  );

  const activeIndikators = $derived(indikators.filter((i) => i.aktif));

  const activeTahfizBobotTotal = $derived.by(() => {
    let sum = 0;
    for (const item of activeIndikators) {
      sum += Number(tahfizBobotDrafts[item.id] ?? item.bobot_persen ?? 0);
    }
    return Math.round(sum * 100) / 100;
  });

  const tahfizBobotValid = $derived(
    activeIndikators.length > 0 && Math.abs(activeTahfizBobotTotal - 100) <= 0.05
  );

  const previewTotalMaks = $derived.by(() => {
    const newMaks = Number(formIndikator.skor_maks) || 0;
    const isActive = Boolean(formIndikator.aktif);
    let base = 0;
    for (const item of indikators) {
      if (isEditing && item.id === editId) continue;
      if (item.aktif) base += Number(item.skor_maks) || 0;
    }
    return isActive ? base + newMaks : base;
  });

  const previewWeightPct = $derived.by(() => {
    const explicitBobot = Number(formIndikator.bobot_persen) || 0;
    if (formIndikator.aktif && explicitBobot > 0) {
      return explicitBobot.toFixed(1);
    }
    const newMaks = Number(formIndikator.skor_maks) || 0;
    if (!formIndikator.aktif || newMaks <= 0 || previewTotalMaks <= 0) return '0.0';
    return ((newMaks / previewTotalMaks) * 100).toFixed(1);
  });

  function hasPaketAlquran(sekolah) {
    if (!sekolah?.fitur) return false;
    try {
      const parsed = typeof sekolah.fitur === 'string' ? JSON.parse(sekolah.fitur) : sekolah.fitur;
      return Array.isArray(parsed) && (
        parsed.includes('paket_alquran') ||
        parsed.includes('input_tahfiz') ||
        parsed.includes('input_tasmi') ||
        parsed.includes('input_tahsin')
      );
    } catch {
      return false;
    }
  }

  function calcWeightPct(item) {
    if (!item.aktif) return '0.0';
    const draft = tahfizBobotDrafts[item.id] ?? item.bobot_persen;
    if (Number(draft) > 0) return Number(draft).toFixed(1);
    if (totalMaksPerMateri <= 0) return '0.0';
    return ((Number(item.skor_maks) / totalMaksPerMateri) * 100).toFixed(1);
  }

  function pickDefaultSemesterId(taObj, preferredSemId = 0) {
    const sems = Array.isArray(taObj?.semesters) ? taObj.semesters : [];
    if (sems.length === 0) return 0;
    if (preferredSemId > 0) {
      const match = sems.find((s) => Number(s.id) === Number(preferredSemId));
      if (match) return Number(match.id);
    }
    const activeSem = sems.find((s) => s.status_aktif);
    return Number((activeSem || sems[0]).id);
  }

  async function loadSekolah() {
    loadingSekolah = true;
    loadError = '';
    try {
      const [res, taRes] = await Promise.all([
        fetch(`${apiUrl}/api/sekolah?limit=100`, { credentials: 'include' }),
        fetch(`${apiUrl}/api/tahun-ajaran`, { credentials: 'include' }).catch(() => null)
      ]);
      if (!res.ok) {
        loadError = res.status === 401 || res.status === 403
          ? 'Akses ditolak. Halaman ini khusus untuk Administrator.'
          : 'Gagal memuat daftar unit sekolah.';
        return;
      }
      const body = await res.json();
      const rows = Array.isArray(body?.data) ? body.data : Array.isArray(body) ? body : [];
      sekolahList = rows;

      if (taRes && taRes.ok) {
        const taBody = await taRes.json().catch(() => []);
        const taRows = Array.isArray(taBody?.data) ? taBody.data : Array.isArray(taBody) ? taBody : [];
        tahunAjaranList = taRows;
      }

      const params = new URLSearchParams(window.location.search);
      const queryTaId = Number(params.get('tahun_ajaran_id') || 0);
      const querySemId = Number(params.get('semester_id') || 0);
      const matchedTa = tahunAjaranList.find((t) => Number(t.id) === queryTaId);
      const activeTa = tahunAjaranList.find((t) => t.status === 'Active');
      const preferredTa = matchedTa || activeTa || tahunAjaranList[0];
      if (preferredTa) {
        selectedTaId = Number(preferredTa.id);
        selectedSemesterId = pickDefaultSemesterId(preferredTa, querySemId);
      }

      const querySid = Number(params.get('sekolah_id') || 0);
      const matchedQuery = rows.find((s) => Number(s.id) === querySid);
      const preferred = matchedQuery || rows.find(hasPaketAlquran) || rows[0];
      if (preferred) {
        selectedSekolahId = Number(preferred.id);
        await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
      }
    } catch {
      loadError = 'Gagal terhubung ke server.';
    } finally {
      loadingSekolah = false;
    }
  }

  async function loadSchoolConfig(sid, taId = selectedTaId, semId = selectedSemesterId) {
    if (!sid) return;
    loadingConfig = true;
    loadError = '';
    try {
      const parts = [];
      if (Number(taId) > 0) parts.push(`tahun_ajaran_id=${Number(taId)}`);
      if (Number(semId) > 0) parts.push(`semester_id=${Number(semId)}`);
      const qStr = parts.join('&');
      const res = await fetch(`${apiUrl}/api/guru/sekolah/${sid}/tahfiz/indikator${qStr ? `?${qStr}` : ''}`, {
        credentials: 'include'
      });
      if (!res.ok) {
        const errBody = await res.json().catch(() => ({}));
        throw new Error(errBody.message || 'Gagal memuat konfigurasi indikator Al-Qur\'an.');
      }
      const data = await res.json();
      if (Number(data?.tahun_ajaran_id) > 0 && !Number(taId)) {
        selectedTaId = Number(data.tahun_ajaran_id);
      }
      if (Number(data?.semester_id) > 0 && !Number(semId)) {
        selectedSemesterId = Number(data.semester_id);
      }
      indikators = Array.isArray(data?.indikator) ? data.indikator : [];
      const nextDrafts = {};
      for (const item of indikators) {
        nextDrafts[item.id] = Number(item.bobot_persen ?? 0);
      }
      tahfizBobotDrafts = nextDrafts;
      isConfigured = Boolean(data?.is_configured ?? (indikators.length > 0));
      availableSourceYears = Array.isArray(data?.available_source_years) ? data.available_source_years : [];
      copySourceKey = availableSourceYears.length > 0
        ? `${availableSourceYears[0].tahun_ajaran_id}:${availableSourceYears[0].semester_id || 0}`
        : '';
      totalMaksPerMateri = Number(data?.total_skor_maks_per_materi || 0);
      aktifSambungAyat = Boolean(data?.aktif_sambung_ayat);
      tahsinSkorMin = Number(data?.tahsin_skor_min || 1);
      tahsinSkorMaks = Number(data?.tahsin_skor_maks || 100);
      stats = data?.total_siswa_terdata || { tahfiz: 0, tasmi: 0, tahsin: 0, total: 0 };
    } catch (err) {
      loadError = err.message || 'Gagal memuat konfigurasi unit.';
    } finally {
      loadingConfig = false;
    }
  }

  function syncUrlPeriod(sid, taId, semId) {
    const url = new URL(window.location.href);
    if (Number(sid) > 0) url.searchParams.set('sekolah_id', String(Number(sid)));
    if (Number(taId) > 0) url.searchParams.set('tahun_ajaran_id', String(Number(taId)));
    if (Number(semId) > 0) {
      url.searchParams.set('semester_id', String(Number(semId)));
    } else {
      url.searchParams.delete('semester_id');
    }
    window.history.replaceState({}, '', url.toString());
  }

  async function selectSekolah(sid) {
    if (Number(sid) === Number(selectedSekolahId)) return;
    selectedSekolahId = Number(sid);
    syncUrlPeriod(selectedSekolahId, selectedTaId, selectedSemesterId);
    await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
  }

  async function selectTahunAjaran(taId) {
    const nextId = Number(taId);
    if (!nextId || nextId === Number(selectedTaId)) return;
    selectedTaId = nextId;
    const nextTaObj = tahunAjaranList.find((t) => Number(t.id) === nextId);
    selectedSemesterId = pickDefaultSemesterId(nextTaObj, 0);
    syncUrlPeriod(selectedSekolahId, selectedTaId, selectedSemesterId);
    await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
  }

  async function selectSemester(semId) {
    const nextSemId = Number(semId);
    if (!nextSemId || nextSemId === Number(selectedSemesterId)) return;
    selectedSemesterId = nextSemId;
    syncUrlPeriod(selectedSekolahId, selectedTaId, selectedSemesterId);
    await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
  }

  async function copyFromSourceYear() {
    if (!selectedSekolahId || !selectedTaId || !copySourceKey) return;
    const [srcTaStr, srcSemStr] = String(copySourceKey).split(':');
    const srcTaId = Number(srcTaStr || 0);
    const srcSemId = Number(srcSemStr || 0);
    if (!srcTaId) return;
    const srcObj = availableSourceYears.find(
      (y) => Number(y.tahun_ajaran_id) === srcTaId && Number(y.semester_id || 0) === srcSemId
    );
    const srcLabel = `${srcObj?.nama_tahun || ''}${srcObj?.tipe_semester ? ` - Semester ${srcObj.tipe_semester}` : ''}`;
    const targetLabel = `${selectedTahunObj?.nama_tahun || ''}${selectedSemesterObj?.tipe_semester ? ` - Semester ${selectedSemesterObj.tipe_semester}` : ''}`;
    const ok = await modalStore.show({
      title: `Salin Konfigurasi dari ${srcLabel}?`,
      message: `Seluruh pengaturan Al-Qur'an (Indikator & Bobot Tahfiz/Tasmi, Sambung Ayat, Skala & Bobot Tahsin, Target Lulus Sekolah, Kriteria Predikat, dan Materi Surah) akan disalin ke ${targetLabel} untuk unit ${selectedSekolah?.nama_sekolah || ''}. Perubahan di periode baru tidak akan mengubah periode sebelumnya.`,
      confirmText: 'Ya, Salin Sekarang',
      cancelText: 'Batal'
    });
    if (!ok) return;

    copyingConfig = true;
    try {
      const res = await fetch(`${apiUrl}/api/sekolah/${selectedSekolahId}/alquran/salin`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          source_tahun_ajaran_id: srcTaId,
          source_semester_id: srcSemId > 0 ? srcSemId : undefined,
          target_tahun_ajaran_id: Number(selectedTaId),
          target_semester_id: Number(selectedSemesterId) > 0 ? Number(selectedSemesterId) : undefined,
          replace_existing: false
        })
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(body.message || 'Gagal menyalin konfigurasi antar periode.');
      }
      toastStore.show(body.message || 'Konfigurasi berhasil disalin ke periode ini', 'success');
      await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      copyingConfig = false;
    }
  }

  async function applyDefaultTemplateYear() {
    if (!selectedSekolahId || !selectedTaId) return;
    const targetLabel = `${selectedTahunObj?.nama_tahun || ''}${selectedSemesterObj?.tipe_semester ? ` - Semester ${selectedSemesterObj.tipe_semester}` : ''}`;
    const ok = await modalStore.show({
      title: `Gunakan Template Standar untuk ${targetLabel}?`,
      message: `Menginisialisasi Indikator & Bobot standar unit ${selectedSekolah?.jenjang || ''}, 30 Juz Materi Surah, Kriteria Kelulusan, dan Template Iqro 1–6 pada periode ${targetLabel}.`,
      confirmText: 'Ya, Terapkan Template',
      cancelText: 'Batal'
    });
    if (!ok) return;

    applyingTemplate = true;
    try {
      const res = await fetch(`${apiUrl}/api/sekolah/${selectedSekolahId}/alquran/template`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          tahun_ajaran_id: Number(selectedTaId),
          semester_id: Number(selectedSemesterId) > 0 ? Number(selectedSemesterId) : undefined
        })
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(body.message || 'Gagal menerapkan template standar.');
      }
      toastStore.show(body.message || 'Template standar berhasil diterapkan', 'success');
      await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      applyingTemplate = false;
    }
  }

  function openCreateModal() {
    isEditing = false;
    editId = 0;
    const nextUrutan = indikators.reduce((acc, it) => Math.max(acc, Number(it.urutan) || 0), 0) + 1;
    const typicalMax = indikators.length > 0 ? Number(indikators[0].skor_maks) || 100 : 100;
    formIndikator = {
      nama: '',
      skor_min: 0,
      skor_maks: typicalMax,
      bobot_persen: 0,
      urutan: nextUrutan,
      aktif: true
    };
    showModal = true;
  }

  function openEditModal(item) {
    isEditing = true;
    editId = item.id;
    formIndikator = {
      nama: item.nama || '',
      skor_min: Number(item.skor_min ?? 0),
      skor_maks: Number(item.skor_maks ?? 100),
      bobot_persen: Number(item.bobot_persen ?? 0),
      urutan: Number(item.urutan ?? 1),
      aktif: Boolean(item.aktif)
    };
    showModal = true;
  }

  async function saveIndikator(e) {
    e?.preventDefault();
    const namaTrimmed = formIndikator.nama.trim();
    const sMin = Number(formIndikator.skor_min);
    const sMax = Number(formIndikator.skor_maks);
    if (!namaTrimmed) {
      toastStore.show('Nama indikator wajib diisi', 'error');
      return;
    }
    if (Number.isNaN(sMin) || sMin < 0 || Number.isNaN(sMax) || sMax <= sMin) {
      toastStore.show('Skor maksimal harus lebih besar dari skor minimal', 'error');
      return;
    }

    savingIndikator = true;
    try {
      const url = isEditing
        ? `${apiUrl}/api/tahfiz/indikator/${editId}`
        : `${apiUrl}/api/sekolah/${selectedSekolahId}/tahfiz/indikator`;
      const res = await fetch(url, {
        method: isEditing ? 'PUT' : 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          tahun_ajaran_id: Number(selectedTaId) || undefined,
          semester_id: Number(selectedSemesterId) > 0 ? Number(selectedSemesterId) : undefined,
          nama: namaTrimmed,
          skor_min: sMin,
          skor_maks: sMax,
          bobot_persen: Number(formIndikator.bobot_persen) || 0,
          urutan: Number(formIndikator.urutan) || 1,
          aktif: Boolean(formIndikator.aktif)
        })
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(body.message || 'Gagal menyimpan indikator');
      }
      toastStore.show(
        isEditing ? 'Indikator berhasil diperbarui' : 'Indikator baru berhasil ditambahkan',
        'success'
      );
      showModal = false;
      await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      savingIndikator = false;
    }
  }

  async function submitTahfizBobot(autoBalance = false) {
    if (!selectedSekolahId || activeIndikators.length === 0) return;
    if (!autoBalance && !tahfizBobotValid) {
      toastStore.show(`Total bobot indikator aktif harus tepat 100% (saat ini ${activeTahfizBobotTotal}%)`, 'error');
      return;
    }
    savingTahfizBobot = true;
    try {
      const weights = indikators.map((item) => ({
        id: item.id,
        bobot_persen: item.aktif ? Number(tahfizBobotDrafts[item.id] ?? item.bobot_persen ?? 0) : 0
      }));
      const res = await fetch(`${apiUrl}/api/sekolah/${selectedSekolahId}/tahfiz/indikator/bobot`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          tahun_ajaran_id: Number(selectedTaId) || undefined,
          semester_id: Number(selectedSemesterId) > 0 ? Number(selectedSemesterId) : undefined,
          auto_balance: autoBalance,
          weights
        })
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(body.message || 'Gagal menyimpan bobot indikator Tahfiz');
      }
      toastStore.show(
        autoBalance ? 'Bobot indikator berhasil dibagi rata 100%' : 'Bobot indikator Tahfiz/Tasmi\' berhasil disimpan',
        'success'
      );
      await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      savingTahfizBobot = false;
    }
  }

  async function toggleAktifIndikator(item) {
    if (item.aktif && activeIndikators.length <= 1) {
      toastStore.show('Minimal harus ada 1 indikator aktif pada unit sekolah ini', 'error');
      return;
    }
    try {
      const res = await fetch(`${apiUrl}/api/tahfiz/indikator/${item.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          nama: item.nama,
          skor_min: Number(item.skor_min ?? 0),
          skor_maks: Number(item.skor_maks ?? 100),
          bobot_persen: !item.aktif ? Number(tahfizBobotDrafts[item.id] ?? item.bobot_persen ?? 0) : 0,
          urutan: Number(item.urutan ?? 1),
          aktif: !item.aktif
        })
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(body.message || 'Gagal mengubah status indikator');
      }
      toastStore.show(
        `Indikator "${item.nama}" ${!item.aktif ? 'diaktifkan' : 'dinonaktifkan'}`,
        'success'
      );
      await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
    } catch (err) {
      toastStore.show(err.message, 'error');
    }
  }

  async function deleteIndikator(item) {
    if (item.aktif && activeIndikators.length <= 1) {
      toastStore.show('Tidak dapat menghapus satu-satunya indikator aktif', 'error');
      return;
    }
    const ok = await modalStore.show({
      title: `Hapus Indikator "${item.nama}"?`,
      message:
        'Nilai siswa yang sudah tersimpan tetap aman karena menyimpan snapshot indikator lama. Indikator ini tidak akan muncul lagi untuk penilaian berikutnya.',
      confirmText: 'Ya, Hapus',
      variant: 'danger'
    });
    if (!ok) return;

    deletingId = item.id;
    try {
      const res = await fetch(`${apiUrl}/api/tahfiz/indikator/${item.id}`, {
        method: 'DELETE',
        credentials: 'include'
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(body.message || 'Gagal menghapus indikator');
      }
      toastStore.show('Indikator berhasil dihapus (riwayat nilai lama tetap utuh)', 'success');
      await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      deletingId = 0;
    }
  }

  async function savePengaturanUnit(e) {
    e?.preventDefault();
    const minVal = Number(tahsinSkorMin);
    const maxVal = Number(tahsinSkorMaks);
    if (Number.isNaN(minVal) || minVal < 0 || Number.isNaN(maxVal) || maxVal <= minVal) {
      toastStore.show('Skor maksimal Tahsin harus lebih besar dari skor minimal', 'error');
      return;
    }

    savingPengaturan = true;
    try {
      const res = await fetch(`${apiUrl}/api/sekolah/${selectedSekolahId}/alquran/pengaturan`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          tahun_ajaran_id: Number(selectedTaId) || undefined,
          semester_id: Number(selectedSemesterId) > 0 ? Number(selectedSemesterId) : undefined,
          aktif_sambung_ayat: Boolean(aktifSambungAyat),
          tahsin_skor_min: minVal,
          tahsin_skor_maks: maxVal
        })
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(body.message || 'Gagal menyimpan pengaturan unit Al-Qur\'an');
      }
      toastStore.show('Pengaturan Sambung Ayat & Skala Tahsin berhasil disimpan', 'success');
      await loadSchoolConfig(selectedSekolahId, selectedTaId, selectedSemesterId);
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      savingPengaturan = false;
    }
  }

  function applyTahsinPreset(minVal, maxVal) {
    tahsinSkorMin = minVal;
    tahsinSkorMaks = maxVal;
  }

  onMount(() => {
    void loadSekolah();
  });
</script>

<svelte:head>
  <title>Konfigurasi Penilaian Al-Qur'an | Admin</title>
</svelte:head>

<div class="page-container">
  <div class="page-header">
    <div>
      <h1 class="page-title">Konfigurasi Penilaian Al-Qur'an</h1>
      <p class="page-subtitle">
        Kelola indikator penilaian terpadu (Tahfiz, Lulus Sekolah, Tasmi', Setoran Harian), Sambung Ayat, dan skala Tahsin per unit sekolah.
      </p>
    </div>
    {#if selectedSekolah}
      <a
        href="/guru/konfigurasi?sekolah_id={selectedSekolah.id}{selectedTaId ? `&tahun_ajaran_id=${selectedTaId}` : ''}{selectedSemesterId ? `&semester_id=${selectedSemesterId}` : ''}"
        class="btn-outline-link"
      >
        <Icon name="bookOpen" size={16} />
        Lihat Konfigurasi Guru ({selectedSekolah.jenjang || 'Unit'})
      </a>
    {/if}
  </div>

  {#if loadError}
    <div class="alert-error">
      <Icon name="alertCircle" size={18} />
      <span>{loadError}</span>
    </div>
  {/if}

  {#if loadingSekolah}
    <div class="card loading-box">Memuat unit sekolah...</div>
  {:else if sekolahList.length === 0}
    <div class="card empty-box">Belum ada unit sekolah yang terdaftar.</div>
  {:else}
    <!-- Pemilih Unit Sekolah -->
    <div class="school-tabs" role="tablist" aria-label="Pilih Unit Sekolah">
      {#each sekolahList as s (s.id)}
        <button
          type="button"
          role="tab"
          aria-selected={Number(s.id) === Number(selectedSekolahId)}
          class="school-tab {Number(s.id) === Number(selectedSekolahId) ? 'active' : ''}"
          onclick={() => selectSekolah(s.id)}
        >
          <span class="jenjang-pill">{s.jenjang || 'UNIT'}</span>
          <span class="school-name">{s.nama_sekolah}</span>
          {#if !hasPaketAlquran(s)}
            <span class="muted-tag">(Al-Qur'an off)</span>
          {/if}
        </button>
      {/each}
    </div>

    <!-- Pemilih Tahun Ajaran & Semester -->
    {#if tahunAjaranList.length > 0}
      <div class="year-bar">
        <div class="year-select-wrap">
          <label for="ta-select" class="year-label">
            <Icon name="calendar" size={16} />
            Periode Konfigurasi:
          </label>
          <select
            id="ta-select"
            class="year-select"
            value={selectedTaId}
            onchange={(e) => selectTahunAjaran(e.currentTarget.value)}
          >
            {#each tahunAjaranList as ta (ta.id)}
              <option value={ta.id}>
                {ta.nama_tahun} {ta.status === 'Active' ? '(Aktif)' : `(${ta.status || 'Arsip'})`}
              </option>
            {/each}
          </select>
          {#if availableSemesters.length > 0}
            <select
              id="sem-select"
              aria-label="Semester Konfigurasi"
              class="year-select"
              value={selectedSemesterId}
              onchange={(e) => selectSemester(e.currentTarget.value)}
            >
              {#each availableSemesters as sem (sem.id)}
                <option value={sem.id}>
                  Semester {sem.tipe_semester}{sem.status_aktif ? ' (Aktif)' : ''}
                </option>
              {/each}
            </select>
          {/if}
        </div>
        <div class="year-status-wrap">
          {#if isConfigured && indikators.length > 0}
            <span class="year-badge configured">
              <Icon name="check" size={14} /> Terkonfigurasi ({indikators.length} indikator)
            </span>
          {:else}
            <span class="year-badge unconfigured">
              <Icon name="alertTriangle" size={14} /> Belum Dikonfigurasi / Disalin
            </span>
          {/if}
        </div>
      </div>
    {/if}

    {#if loadingConfig}
      <div class="card loading-box">Memuat konfigurasi unit...</div>
    {:else}
      <!-- Onboarding Periode Baru Belum Dikonfigurasi (Eksplisit Salin vs Template Standar) -->
      {#if !isConfigured && indikators.length === 0}
        <div class="unconfigured-card">
          <div class="unconf-head">
            <div class="unconf-icon">
              <Icon name="alertTriangle" size={22} />
            </div>
            <div>
              <h3>
                {selectedTahunObj?.nama_tahun || ''} {selectedSemesterObj?.tipe_semester ? `— Semester ${selectedSemesterObj.tipe_semester}` : ''} Belum Memiliki Konfigurasi Al-Qur'an
              </h3>
              <p>
                Sistem <strong>tidak menyalin indikator secara otomatis</strong> antar semester/tahun agar Anda bisa menetapkan kebijakan penilaian baru atau menyalin secara sadar dari periode sebelumnya tanpa merusak data lama.
              </p>
            </div>
          </div>

          <div class="unconf-actions">
            {#if availableSourceYears.length > 0}
              <div class="copy-box">
                <label for="copy-source-ta" class="copy-label">Salin penuh dari Periode Sebelumnya:</label>
                <div class="copy-row">
                  <select id="copy-source-ta" class="year-select" bind:value={copySourceKey}>
                    {#each availableSourceYears as src (`${src.tahun_ajaran_id}:${src.semester_id || 0}`)}
                      <option value={`${src.tahun_ajaran_id}:${src.semester_id || 0}`}>
                        {src.nama_tahun}{src.tipe_semester ? ` - ${src.tipe_semester}` : ''} ({src.indikator_count} Ind. Tahfiz • {src.tahsin_indikator_count} Ind. Tahsin)
                      </option>
                    {/each}
                  </select>
                  <button
                    type="button"
                    class="btn-primary"
                    disabled={copyingConfig || applyingTemplate || !copySourceKey}
                    onclick={copyFromSourceYear}
                  >
                    <Icon name="save" size={15} />
                    {copyingConfig ? 'Menyalin...' : 'Salin dari Periode Ini'}
                  </button>
                </div>
              </div>
            {/if}

            <div class="or-actions">
              <button
                type="button"
                class="btn-secondary"
                disabled={copyingConfig || applyingTemplate}
                onclick={applyDefaultTemplateYear}
              >
                <Icon name="sparkles" size={15} />
                {applyingTemplate ? 'Menerapkan...' : 'Pakai Template Standar'}
              </button>
              <button type="button" class="btn-secondary" onclick={openCreateModal}>
                <Icon name="plus" size={15} />
                Tambah Indikator Manual
              </button>
            </div>
          </div>
        </div>
      {/if}

      <!-- Banner Keamanan Snapshot & Data Siswa -->
      <div class="snapshot-banner">
        <div class="banner-icon">
          <Icon name="shield" size={20} />
        </div>
        <div class="banner-content">
          <div class="banner-title">
            Perlindungan Riwayat Nilai Aktif — Total {stats.total} Siswa Terdata pada Periode Ini
          </div>
          <p class="banner-desc">
            Data periode ini: <strong>{stats.tahfiz} siswa Tahfiz</strong>, <strong>{stats.tasmi} siswa Tasmi'</strong>, dan <strong>{stats.tahsin} siswa Tahsin</strong>.
            Setiap periode menyimpan salinan konfigurasi sendiri. Mengatur ulang skala atau bobot persen pada periode ini <strong>tidak memengaruhi semester/tahun ajaran lainnya</strong>.
          </p>
        </div>
      </div>

      <!-- Bagian 1: Indikator Tahfiz / Lulus Sekolah / Tasmi -->
      <section class="card section-card">
        <div class="card-header-flex">
          <div>
            <h2>Indikator Penilaian Tahfiz, Lulus Sekolah & Tasmi'</h2>
            <p class="card-sub">
              Guru cukup mengetik angka sesuai <strong>Skor Min–Maks</strong> (mis. 0–5 atau 0–100); hasil akhir dinormalisasi otomatis ke <strong>0–100</strong> berdasarkan <strong>Bobot (%)</strong> manual berikut.
            </p>
          </div>
          <div class="header-right">
            <div class="stat-pills">
              <span class="stat-pill">
                Aktif: <strong>{activeIndikators.length}</strong> indikator
              </span>
              <span class="stat-pill {tahfizBobotValid ? 'accent' : 'warn'}">
                Total Bobot Aktif: <strong>{activeTahfizBobotTotal.toFixed(2)}%</strong>
              </span>
            </div>
            <button
              type="button"
              class="btn-secondary"
              disabled={savingTahfizBobot || activeIndikators.length === 0}
              onclick={() => submitTahfizBobot(true)}
            >
              Bagi Rata 100%
            </button>
            <button
              type="button"
              class="btn-secondary"
              disabled={savingTahfizBobot || !tahfizBobotValid}
              onclick={() => submitTahfizBobot(false)}
            >
              <Icon name="save" size={15} />
              {savingTahfizBobot ? 'Menyimpan...' : 'Simpan Bobot (%)'}
            </button>
            <button type="button" class="btn-primary" onclick={openCreateModal}>
              <Icon name="plus" size={16} />
              Tambah Indikator
            </button>
          </div>
        </div>

        <div class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 72px;">Urutan</th>
                <th>Nama Indikator</th>
                <th>Skor Min – Maks</th>
                <th style="width: 240px;">Bobot Penilaian (%)</th>
                <th style="width: 120px;">Status</th>
                <th style="width: 170px; text-align: right;">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {#each indikators as item (item.id)}
                <tr class:inactive-row={!item.aktif}>
                  <td class="mono-num">{item.urutan}</td>
                  <td>
                    <div class="ind-name">{item.nama}</div>
                    <div class="ind-code">{item.kode}</div>
                  </td>
                  <td>
                    <span class="range-badge">{item.skor_min} – {item.skor_maks}</span>
                  </td>
                  <td>
                    {#if item.aktif}
                      <div class="weight-cell">
                        <div class="weight-bar-bg">
                          <div class="weight-bar-fill" style="width: {Math.min(100, Number(calcWeightPct(item)))}%"></div>
                        </div>
                        <div class="bobot-inline-wrap">
                          <input
                            type="number"
                            class="bobot-inline-input"
                            min="0"
                            max="100"
                            step="0.01"
                            aria-label={`Bobot ${item.nama}`}
                            value={tahfizBobotDrafts[item.id] ?? item.bobot_persen ?? 0}
                            oninput={(e) => {
                              tahfizBobotDrafts = { ...tahfizBobotDrafts, [item.id]: Number(e.currentTarget.value) };
                            }}
                          />
                          <span class="weight-pct-sym">%</span>
                        </div>
                      </div>
                    {:else}
                      <span class="muted-small">Tidak dihitung (0%)</span>
                    {/if}
                  </td>
                  <td>
                    <button
                      type="button"
                      class="status-pill {item.aktif ? 'on' : 'off'}"
                      onclick={() => toggleAktifIndikator(item)}
                      title="Klik untuk ubah status aktif/nonaktif"
                    >
                      {item.aktif ? 'Aktif' : 'Nonaktif'}
                    </button>
                  </td>
                  <td style="text-align: right;">
                    <div class="row-actions">
                      <button type="button" class="btn-icon edit" onclick={() => openEditModal(item)}>
                        <Icon name="edit" size={15} />
                        Edit
                      </button>
                      <button
                        type="button"
                        class="btn-icon del"
                        disabled={deletingId === item.id || (item.aktif && activeIndikators.length <= 1)}
                        onclick={() => deleteIndikator(item)}
                      >
                        <Icon name="trash" size={15} />
                        Hapus
                      </button>
                    </div>
                  </td>
                </tr>
              {:else}
                <tr>
                  <td colspan="6" class="empty-cell">Belum ada indikator terdaftar pada periode ini.</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </section>

      <!-- Bagian 2: Pengaturan Sambung Ayat & Skala Tahsin -->
      <section class="card section-card">
        <div class="card-header-flex">
          <div>
            <h2>Pengaturan Sambung Ayat & Skala Input Tahsin</h2>
            <p class="card-sub">
              Skala input guru Tahsin ({tahsinSkorMin}–{tahsinSkorMaks}); seluruh nilai akhir Tahsin dinormalisasi otomatis ke skala <strong>0–100</strong> dan menggunakan <strong>predikat Arab Al-Qur'an</strong>.
            </p>
          </div>
        </div>

        <form class="pengaturan-form" onsubmit={savePengaturanUnit}>
          <div class="setting-grid">
            <div class="setting-box">
              <div class="setting-label-row">
                <div>
                  <h3>Penilaian Sambung Ayat (Tahfiz & Lulus Sekolah)</h3>
                  <p class="muted-small">
                    Jika diaktifkan, guru memiliki kolom/panel input Sambung Ayat (skor 0–100 per Juz) saat menilai Tahfiz Semester & Ujian Lulus Sekolah.
                  </p>
                </div>
                <label class="switch-label">
                  <input type="checkbox" bind:checked={aktifSambungAyat} />
                  <span>{aktifSambungAyat ? 'Aktif' : 'Nonaktif'}</span>
                </label>
              </div>
            </div>

            <div class="setting-box">
              <div class="setting-title-row">
                <h3>Rentang Skala Penilaian Tahsin</h3>
                <div class="preset-btns">
                  <button type="button" class="btn-preset" onclick={() => applyTahsinPreset(1, 5)}>
                    Preset 1 – 5
                  </button>
                  <button type="button" class="btn-preset" onclick={() => applyTahsinPreset(1, 100)}>
                    Preset 1 – 100
                  </button>
                </div>
              </div>
              <div class="tahsin-inputs">
                <div class="field">
                  <label for="tahsin-min">Skor Minimum</label>
                  <input id="tahsin-min" type="number" min="0" bind:value={tahsinSkorMin} required />
                </div>
                <div class="field">
                  <label for="tahsin-maks">Skor Maksimum</label>
                  <input id="tahsin-maks" type="number" min="1" bind:value={tahsinSkorMaks} required />
                </div>
              </div>
            </div>
          </div>

          <div class="form-footer">
            <button type="submit" class="btn-primary" disabled={savingPengaturan}>
              <Icon name="save" size={16} />
              {savingPengaturan ? 'Menyimpan...' : 'Simpan Pengaturan Unit'}
            </button>
          </div>
        </form>
      </section>

      <!-- Bagian 3: Bobot & Indikator Tahsin (Iqro 1–6) -->
      {#if selectedSekolahId}
        <section class="card section-card">
          <TahsinTab
            sekolahId={selectedSekolahId}
            tahunAjaranId={selectedTaId}
            semesterId={selectedSemesterId}
            {tahsinSkorMin}
            {tahsinSkorMaks}
            isAdmin={true}
            showAdminScaleLink={false}
          />
        </section>
      {/if}
    {/if}
  {/if}
</div>

{#if showModal}
  <div
    class="modal-backdrop"
    role="presentation"
    onclick={(e) => { if (e.target === e.currentTarget) showModal = false; }}
  >
    <div class="modal-card" role="dialog" aria-modal="true" aria-label={isEditing ? 'Edit Indikator' : 'Tambah Indikator'}>
      <div class="modal-header">
        <h3>{isEditing ? 'Edit Indikator Penilaian' : 'Tambah Indikator Penilaian'}</h3>
        <button type="button" class="close-btn" onclick={() => (showModal = false)}>
          <Icon name="x" size={18} />
        </button>
      </div>
      <form onsubmit={saveIndikator}>
        <div class="modal-body">
          <div class="field">
            <label for="ind-nama">Nama Indikator</label>
            <input
              id="ind-nama"
              type="text"
              placeholder="Contoh: Kelancaran, Tajwid, Adab Tilawah"
              bind:value={formIndikator.nama}
              required
            />
          </div>

          <div class="two-cols">
            <div class="field">
              <label for="ind-min">Skor Minimal (Input Guru)</label>
              <input id="ind-min" type="number" min="0" bind:value={formIndikator.skor_min} required />
            </div>
            <div class="field">
              <label for="ind-maks">Skor Maksimal (Input Guru)</label>
              <input id="ind-maks" type="number" min="1" bind:value={formIndikator.skor_maks} required />
            </div>
          </div>

          <div class="two-cols">
            <div class="field">
              <label for="ind-bobot">Bobot Penilaian (%)</label>
              <input id="ind-bobot" type="number" min="0" max="100" step="0.01" bind:value={formIndikator.bobot_persen} />
            </div>
            <div class="field">
              <label for="ind-urutan">Urutan Tampil</label>
              <input id="ind-urutan" type="number" min="1" bind:value={formIndikator.urutan} required />
            </div>
          </div>

          <div class="field checkbox-field">
            <label class="check-row">
              <input type="checkbox" bind:checked={formIndikator.aktif} />
              <span>Indikator Aktif</span>
            </label>
          </div>

          <div class="preview-box">
            <div>Pratinjau total poin maks / surah: <strong>{previewTotalMaks} poin</strong></div>
            <div>Estimasi porsi bobot indikator ini: <strong>{previewWeightPct}%</strong></div>
          </div>
        </div>

        <div class="modal-footer">
          <button type="button" class="btn-secondary" onclick={() => (showModal = false)}>Batal</button>
          <button type="submit" class="btn-primary" disabled={savingIndikator}>
            {savingIndikator ? 'Menyimpan...' : isEditing ? 'Perbarui Indikator' : 'Simpan Indikator'}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}

<style>
  .page-container {
    padding: 1.75rem 2rem;
    max-width: 1200px;
    margin: 0 auto;
  }

  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
    flex-wrap: wrap;
    margin-bottom: 1.5rem;
  }

  .page-title {
    margin: 0 0 0.35rem 0;
    font-size: 1.5rem;
    font-weight: 700;
    color: #0f172a;
  }

  .page-subtitle {
    margin: 0;
    color: #64748b;
    font-size: 0.92rem;
  }

  .btn-outline-link {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    padding: 0.55rem 0.95rem;
    border-radius: 8px;
    border: 1px solid #cbd5e1;
    background: #ffffff;
    color: #1e293b;
    text-decoration: none;
    font-size: 0.85rem;
    font-weight: 600;
  }
  .btn-outline-link:hover {
    background: #f8fafc;
    border-color: #94a3b8;
  }

  .alert-error {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    background: #fef2f2;
    border: 1px solid #fecaca;
    color: #b91c1c;
    padding: 0.85rem 1rem;
    border-radius: 10px;
    margin-bottom: 1rem;
    font-size: 0.9rem;
  }

  .school-tabs {
    display: flex;
    flex-wrap: wrap;
    gap: 0.6rem;
    margin-bottom: 1.25rem;
  }

  .school-tab {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.55rem 0.95rem;
    border-radius: 10px;
    border: 1px solid #e2e8f0;
    background: #ffffff;
    cursor: pointer;
    font-size: 0.88rem;
    font-weight: 600;
    color: #334155;
    transition: all 0.15s ease;
  }
  .school-tab:hover {
    border-color: #0d9488;
  }
  .school-tab.active {
    background: #0f766e;
    border-color: #0f766e;
    color: #ffffff;
  }
  .jenjang-pill {
    font-size: 0.72rem;
    padding: 0.15rem 0.45rem;
    border-radius: 999px;
    background: rgba(148, 163, 184, 0.2);
    font-weight: 700;
  }
  .school-tab.active .jenjang-pill {
    background: rgba(255, 255, 255, 0.22);
    color: #ffffff;
  }
  .muted-tag {
    font-size: 0.75rem;
    font-weight: 400;
    opacity: 0.75;
  }

  .snapshot-banner {
    display: flex;
    gap: 0.85rem;
    padding: 1rem 1.2rem;
    background: #eff6ff;
    border: 1px solid #bfdbfe;
    border-radius: 12px;
    margin-bottom: 1.25rem;
    color: #1e3a8a;
  }
  .banner-icon {
    flex-shrink: 0;
    color: #2563eb;
    padding-top: 0.15rem;
  }
  .banner-title {
    font-weight: 700;
    font-size: 0.94rem;
    margin-bottom: 0.25rem;
  }
  .banner-desc {
    margin: 0;
    font-size: 0.85rem;
    line-height: 1.5;
  }

  .card {
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.25rem 1.4rem;
    margin-bottom: 1.25rem;
    box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
  }
  .loading-box, .empty-box {
    text-align: center;
    padding: 2.5rem;
    color: #64748b;
  }

  .card-header-flex {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
    flex-wrap: wrap;
    margin-bottom: 1rem;
  }
  .card-header-flex h2 {
    margin: 0 0 0.25rem 0;
    font-size: 1.12rem;
    color: #0f172a;
  }
  .card-sub {
    margin: 0;
    color: #64748b;
    font-size: 0.85rem;
  }

  .header-right {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    flex-wrap: wrap;
  }
  .stat-pills {
    display: flex;
    gap: 0.5rem;
    flex-wrap: wrap;
  }
  .stat-pill {
    font-size: 0.82rem;
    padding: 0.35rem 0.7rem;
    border-radius: 999px;
    background: #f1f5f9;
    color: #334155;
  }
  .stat-pill.accent {
    background: #ccfbf1;
    color: #115e59;
  }

  .btn-primary {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    padding: 0.55rem 1rem;
    background: #0d9488;
    color: #ffffff;
    border: none;
    border-radius: 8px;
    font-weight: 600;
    font-size: 0.88rem;
    cursor: pointer;
  }
  .btn-primary:hover:not(:disabled) {
    background: #0f766e;
  }
  .btn-primary:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .table-wrap {
    overflow-x: auto;
  }
  .data-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.9rem;
  }
  .data-table th {
    text-align: left;
    padding: 0.7rem 0.8rem;
    background: #f8fafc;
    border-bottom: 1px solid #e2e8f0;
    color: #475569;
    font-weight: 600;
    font-size: 0.82rem;
  }
  .data-table td {
    padding: 0.75rem 0.8rem;
    border-bottom: 1px solid #f1f5f9;
    vertical-align: middle;
  }
  .inactive-row {
    opacity: 0.6;
    background: #fafafa;
  }
  .mono-num {
    font-family: ui-monospace, monospace;
    font-weight: 700;
    color: #475569;
  }
  .ind-name {
    font-weight: 600;
    color: #0f172a;
  }
  .ind-code {
    font-family: ui-monospace, monospace;
    font-size: 0.75rem;
    color: #94a3b8;
  }
  .range-badge {
    display: inline-block;
    padding: 0.2rem 0.6rem;
    border-radius: 6px;
    background: #f1f5f9;
    font-weight: 600;
    color: #1e293b;
  }
  .weight-cell {
    display: flex;
    align-items: center;
    gap: 0.55rem;
  }
  .weight-bar-bg {
    flex: 1;
    height: 8px;
    background: #e2e8f0;
    border-radius: 999px;
    overflow: hidden;
  }
  .weight-bar-fill {
    height: 100%;
    background: #0d9488;
    border-radius: 999px;
  }
  .weight-text {
    min-width: 48px;
    text-align: right;
    font-weight: 600;
    color: #0f766e;
    font-size: 0.85rem;
  }
  .status-pill {
    border: none;
    border-radius: 999px;
    padding: 0.25rem 0.7rem;
    font-size: 0.78rem;
    font-weight: 600;
    cursor: pointer;
  }
  .status-pill.on {
    background: #dcfce7;
    color: #166534;
  }
  .status-pill.off {
    background: #f1f5f9;
    color: #64748b;
  }

  .row-actions {
    display: inline-flex;
    gap: 0.45rem;
  }
  .btn-icon {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.35rem 0.6rem;
    border-radius: 6px;
    border: 1px solid #e2e8f0;
    background: #ffffff;
    font-size: 0.8rem;
    font-weight: 600;
    cursor: pointer;
  }
  .btn-icon.edit { color: #2563eb; }
  .btn-icon.edit:hover { background: #eff6ff; border-color: #93c5fd; }
  .btn-icon.del { color: #dc2626; }
  .btn-icon.del:hover:not(:disabled) { background: #fef2f2; border-color: #fca5a5; }
  .btn-icon:disabled { opacity: 0.4; cursor: not-allowed; }
  .empty-cell {
    text-align: center;
    color: #64748b;
    padding: 1.5rem;
  }

  .setting-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
    gap: 1rem;
  }
  .setting-box {
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    padding: 1rem;
    background: #f8fafc;
  }
  .setting-box h3 {
    margin: 0 0 0.35rem 0;
    font-size: 0.96rem;
    color: #0f172a;
  }
  .setting-label-row {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 1rem;
  }
  .switch-label {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    font-weight: 600;
    color: #0f766e;
    white-space: nowrap;
    cursor: pointer;
  }
  .setting-title-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 0.5rem;
    flex-wrap: wrap;
    margin-bottom: 0.75rem;
  }
  .preset-btns {
    display: flex;
    gap: 0.4rem;
  }
  .btn-preset {
    padding: 0.25rem 0.55rem;
    border: 1px solid #cbd5e1;
    border-radius: 6px;
    background: #ffffff;
    font-size: 0.76rem;
    font-weight: 600;
    cursor: pointer;
    color: #334155;
  }
  .btn-preset:hover {
    border-color: #0d9488;
    color: #0f766e;
  }
  .tahsin-inputs {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
  }
  .form-footer {
    display: flex;
    justify-content: flex-end;
    margin-top: 1rem;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    margin-bottom: 0.85rem;
  }
  .field label {
    font-size: 0.84rem;
    font-weight: 600;
    color: #334155;
  }
  .field input[type='text'],
  .field input[type='number'] {
    padding: 0.5rem 0.7rem;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    font-size: 0.92rem;
    background: #ffffff;
  }
  .muted-small {
    margin: 0;
    font-size: 0.82rem;
    color: #64748b;
    line-height: 1.4;
  }

  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(15, 23, 42, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    padding: 1rem;
  }
  .modal-card {
    background: #ffffff;
    border-radius: 14px;
    width: 100%;
    max-width: 480px;
    box-shadow: 0 20px 25px -5px rgba(15, 23, 42, 0.2);
    overflow: hidden;
  }
  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.25rem;
    border-bottom: 1px solid #e2e8f0;
  }
  .modal-header h3 {
    margin: 0;
    font-size: 1.05rem;
    color: #0f172a;
  }
  .close-btn {
    background: none;
    border: none;
    cursor: pointer;
    color: #64748b;
  }
  .modal-body {
    padding: 1.25rem;
  }
  .two-cols {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
  }
  .checkbox-field {
    justify-content: flex-end;
    padding-bottom: 0.45rem;
  }
  .check-row {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    cursor: pointer;
  }
  .preview-box {
    background: #f0fdfa;
    border: 1px solid #99f6e4;
    color: #115e59;
    padding: 0.75rem 0.9rem;
    border-radius: 8px;
    font-size: 0.85rem;
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
  }
  .modal-footer {
    display: flex;
    justify-content: flex-end;
    gap: 0.65rem;
    padding: 0.9rem 1.25rem;
    background: #f8fafc;
    border-top: 1px solid #e2e8f0;
  }
  .btn-secondary {
    padding: 0.55rem 1rem;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    background: #ffffff;
    font-weight: 600;
    color: #334155;
    cursor: pointer;
  }

  @media (max-width: 640px) {
    .page-container {
      padding: 1rem;
    }
    .two-cols, .tahsin-inputs {
      grid-template-columns: 1fr;
    }
  }

  .year-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem 1.25rem;
    background: #ffffff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 0.75rem 1rem;
    margin-bottom: 1rem;
  }
  .year-select-wrap {
    display: flex;
    align-items: center;
    gap: 0.65rem;
    flex-wrap: wrap;
  }
  .year-label {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    font-size: 0.88rem;
    font-weight: 600;
    color: #334155;
  }
  .year-select {
    padding: 0.45rem 0.75rem;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    background: #f8fafc;
    color: #0f172a;
    font-size: 0.88rem;
    font-weight: 600;
  }
  .year-badge {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.3rem 0.75rem;
    border-radius: 999px;
    font-size: 0.78rem;
    font-weight: 700;
  }
  .year-badge.configured {
    background: #dcfce7;
    color: #166534;
    border: 1px solid #86efac;
  }
  .year-badge.unconfigured {
    background: #fef3c7;
    color: #92400e;
    border: 1px solid #fcd34d;
  }
  .unconfigured-card {
    background: #fffbeb;
    border: 1px solid #f59e0b;
    border-radius: 14px;
    padding: 1.15rem 1.25rem;
    margin-bottom: 1.25rem;
  }
  .unconf-head {
    display: flex;
    gap: 0.85rem;
    align-items: flex-start;
  }
  .unconf-icon {
    width: 40px;
    height: 40px;
    border-radius: 10px;
    background: #fef3c7;
    color: #b45309;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }
  .unconf-head h3 {
    margin: 0 0 0.25rem 0;
    font-size: 1rem;
    font-weight: 700;
    color: #78350f;
  }
  .unconf-head p {
    margin: 0;
    font-size: 0.86rem;
    line-height: 1.5;
    color: #92400e;
  }
  .unconf-actions {
    margin-top: 1rem;
    display: flex;
    flex-direction: column;
    gap: 0.85rem;
  }
  .copy-box {
    background: #ffffff;
    border: 1px solid #fde68a;
    border-radius: 10px;
    padding: 0.75rem 0.9rem;
  }
  .copy-label {
    display: block;
    font-size: 0.82rem;
    font-weight: 600;
    color: #475569;
    margin-bottom: 0.45rem;
  }
  .copy-row {
    display: flex;
    flex-wrap: wrap;
    gap: 0.65rem;
    align-items: center;
  }
  .or-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 0.65rem;
  }
  .stat-pill.warn {
    background: #fef3c7;
    color: #92400e;
    border-color: #fcd34d;
  }
  .bobot-inline-wrap {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
  }
  .bobot-inline-input {
    width: 68px;
    padding: 0.28rem 0.4rem;
    border: 1px solid #cbd5e1;
    border-radius: 6px;
    font-size: 0.82rem;
    font-weight: 700;
    text-align: right;
    color: #0f172a;
    background: #ffffff;
  }
  .weight-pct-sym {
    font-size: 0.82rem;
    font-weight: 700;
    color: #0f766e;
  }
</style>
