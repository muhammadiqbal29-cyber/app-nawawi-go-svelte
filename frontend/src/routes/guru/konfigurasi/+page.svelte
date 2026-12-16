<script>
  import { page } from '$app/stores';
  import { toastStore } from '$lib/toast.svelte.js';
  import { modalStore } from '$lib/modal.svelte.js';
  import { SvelteMap } from 'svelte/reactivity';
  import { guruState } from '$lib/guruState.svelte.js';
  import { auth } from '$lib/auth.svelte.js';
  import Icon from '$lib/components/ui/Icon.svelte';
  import TahsinTab from '$lib/components/guru/konfigurasi/TahsinTab.svelte';
  import RaporKopHeader from '$lib/components/rapor/RaporKopHeader.svelte';
  import { parseKopConfig, serializeKopConfig } from '$lib/components/rapor/raporUtils.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let urlSekolahId = $derived(Number($page.url.searchParams.get('sekolah_id') || 0));
  let urlTaId = $derived(Number($page.url.searchParams.get('tahun_ajaran_id') || 0));
  let urlSemId = $derived(Number($page.url.searchParams.get('semester_id') || 0));
  let activeKonfigTaId = $derived(urlTaId || Number(guruState.activeTahunId || 0));
  let activeKonfigSemId = $derived(urlSemId || Number(guruState.activeSemesterId || 0));

  // --- Derived State: Sekolah Terpilih ---
  let selectedSekolah = $derived(
    guruState.sekolahList.find((s) => s.id == (urlSekolahId || guruState.activeSekolahId)) || null
  );

  function detectJenjangKey(sekolah) {
    const jenjang = (sekolah?.jenjang || '').trim().toUpperCase();
    if (['SD', 'MI'].includes(jenjang)) return 'sd';
    if (['SMP', 'MTS'].includes(jenjang)) return 'smp';
    if (['SMA', 'MA', 'SMK'].includes(jenjang)) return 'sma';
    const nama = (sekolah?.nama_sekolah || sekolah?.nama || '').toUpperCase();
    if (nama.includes('SMA') || nama.includes('SMK') || /\bMA\b/.test(nama)) return 'sma';
    if (nama.includes('SMP') || nama.includes('MTS')) return 'smp';
    if (nama.includes('SD') || /\bMI\b/.test(nama)) return 'sd';
    return 'umum';
  }

  function getDefaultJuzForJenjang(sekolah) {
    const key = detectJenjangKey(sekolah);
    if (key === 'sd') return [29, 30];
    if (key === 'sma') return [28, 29, 30];
    if (key === 'smp') return [26, 27, 28, 29, 30];
    return [29, 30];
  }

  function getDefaultKopLines(sekolah) {
    const namaSekolah = (sekolah?.nama_sekolah || sekolah?.nama || 'SEKOLAH ISLAM IMAM NAWAWI').toUpperCase();
    const alamat = sekolah?.alamat || 'Alamat Sekolah';
    const contact = [
      sekolah?.email ? `Email: ${sekolah.email}` : '',
      sekolah?.website ? `Web: ${sekolah.website}` : ''
    ]
      .filter(Boolean)
      .join(' | ');
    const lines = [
      { text: 'YAYASAN IMAM NAWAWI', color: '#558b2f', size: 18, bold: true, italic: false, margin_top: 4, margin_bottom: 4 },
      { text: namaSekolah, color: '#1565c0', size: 16, bold: true, italic: false, margin_top: 4, margin_bottom: 4 },
      { text: alamat, color: '#000000', size: 12, bold: false, italic: false, margin_top: 0, margin_bottom: 0 }
    ];
    if (contact) {
      lines.push({ text: contact, color: '#000000', size: 12, bold: false, italic: false, margin_top: 0, margin_bottom: 0 });
    }
    return lines;
  }

  // --- Derived State: Izin Guru Per Sekolah ---
  let aksesLoaded = $derived(
    auth.role === 'admin' ||
      !selectedSekolah ||
      Object.prototype.hasOwnProperty.call(guruState.aksesMap, selectedSekolah.id)
  );
  let hasKonfigurasiAccess = $derived(
    auth.role === 'admin' ||
      !selectedSekolah ||
      !aksesLoaded ||
      (guruState.aksesMap[selectedSekolah.id] || []).includes('konfigurasi_materi')
  );

  // --- Derived State: Fitur ---
  let selectedFeatures = $derived(
    (() => {
      if (!selectedSekolah || !selectedSekolah.fitur) return [];
      try {
        return JSON.parse(selectedSekolah.fitur);
      } catch {
        return [];
      }
    })()
  );
  let hasTahfiz = $derived(
    selectedFeatures.includes('paket_alquran') ||
      selectedFeatures.includes('input_tahfiz') ||
      selectedFeatures.includes('input_tahfiz_v2') ||
      selectedFeatures.includes('input_tasmi') ||
      selectedFeatures.includes('input_tasmi_v2')
  );
  let hasTahsin = $derived(
    hasTahfiz ||
      selectedFeatures.includes('input_tahsin') ||
      selectedFeatures.includes('input_tahsin_v2')
  );
  let hasDiniyah = $derived(selectedFeatures.includes('input_diniyah'));
  let hasKeseharian = $derived(selectedFeatures.includes('rapor_keseharian'));

  // --- State: Materi ---
  let materiList = $state([]);
  let loadingMateri = $state(false);
  let errorMateri = $state('');

  // --- State: Filter/Cari Surah ---
  let surahSearch = $state('');
  let surahJuzFilter = $state(0);
  let filteredMateriList = $derived(
    materiList.filter((m) => {
      const matchSearch = !surahSearch || m.nama_materi.toLowerCase().includes(surahSearch.toLowerCase());
      const matchJuz = !surahJuzFilter || m.juz === Number(surahJuzFilter);
      return matchSearch && matchJuz;
    })
  );

  // --- State: Konfigurasi nilai kelulusan ---
  let loadingKonfigurasi = $state(false);
  let konfigurasiError = $state('');
  let konfigurasiSuccess = $state('');
  let konfigurasiSaving = $state(false);
  let kelasKelulusanOptions = $state([]);
  let selectedTingkatKelulusan = $state([]);
  let kriteriaPenilaian = $state([]);
  let originalKriteriaPenilaian = $state([]);
  let selectedJuzKelulusan = $state([29, 30]);
  let originalJuzKelulusan = $state('');
  let originalTingkatKelulusan = $state([]);
  let originalPembagi = $state(1);
  let totalSiswaKelulusan = $state(0);
  let showConfirmChangeModal = $state(false);
  let alquranYearConfigured = $state(true);
  let indikatorTahfizList = $state([]);
  let totalSkorMaksPerMateri = $state(0);
  let aktifSambungAyat = $state(false);
  let tahsinSkorMin = $state(1);
  let tahsinSkorMaks = $state(100);

  let savedJuzKelulusanList = $derived(
    originalJuzKelulusan
      ? originalJuzKelulusan
          .split(',')
          .map((s) => parseInt(s.trim(), 10))
          .filter((n) => !isNaN(n))
      : []
  );

  let computedPembagi = $derived(
    materiList.filter(m => selectedJuzKelulusan.includes(m.juz) && m.aktif).length || (selectedJuzKelulusan.length > 0 ? selectedJuzKelulusan.length : 1)
  );

  function toggleJuzKelulusan(juzNum) {
    if (selectedJuzKelulusan.includes(juzNum)) {
      selectedJuzKelulusan = selectedJuzKelulusan.filter(j => j !== juzNum);
    } else {
      selectedJuzKelulusan = [...selectedJuzKelulusan, juzNum].sort((a, b) => a - b);
    }
  }

  // --- State: Tab ---
  let activeTab = $state('tahfiz');
  let activeSubTab = $state('keseharian');
  let tahfizActiveTab = $state('kelulusan'); // 'kelulusan', 'kriteria'

  // --- State: Mapel Diniyah ---
  let diniyahList = $state([]);
  let loadingDiniyah = $state(false);
  let errorDiniyah = $state('');
  let showDiniyahForm = $state(false);
  let diniyahFormNama = $state('');
  let diniyahFormNamaArab = $state('');
  let diniyahFormKategori = $state('tes_tulis');
  let diniyahFormUrutan = $state('');
  let diniyahFormLoading = $state(false);
  let diniyahFormError = $state('');
  let isTranslatingDiniyahForm = $state(false);
  let diniyahEditingId = $state(null);
  let diniyahEditNama = $state('');
  let diniyahEditNamaArab = $state('');
  let diniyahEditKategori = $state('tes_tulis');
  let diniyahEditUrutan = $state('');
  let diniyahEditLoading = $state(false);
  let diniyahDeletingId = $state(null);

  // --- State: Konfigurasi Diniyah ---
  let diniyahActiveTab = $state('mapel'); // 'mapel', 'kriteria'
  let diniyahKriteriaPenilaian = $state([]);
  let diniyahKonfigurasiLoading = $state(false);
  let diniyahKonfigurasiSaving = $state(false);
  let diniyahKonfigurasiError = $state('');
  let diniyahKonfigurasiSuccess = $state('');

  // --- State: Keseharian ---

  let keseharianKriteriaPenilaian = $state([]);
  let keseharianKonfigurasiLoading = $state(false);
  let keseharianKonfigurasiSaving = $state(false);
  let keseharianKonfigurasiError = $state('');
  let keseharianKonfigurasiSuccess = $state('');

  let indikators = $state([]);
  let loadingKeseharian = $state(false);
  let errorKeseharian = $state('');

  // Import Keseharian
  let fileInputKeseharian = $state(null);
  let loadingImportKeseharian = $state(false);

  // Form Tambah Indikator
  let showKeseharianForm = $state(false);
  let keseharianFormNama = $state('');
  let keseharianFormNilaiPengurang = $state(1);
  let keseharianFormLoading = $state(false);
  let keseharianFormError = $state('');

  // Inline Edit Indikator
  let keseharianEditingId = $state(null);
  let keseharianEditNama = $state('');
  let keseharianEditNilaiPengurang = $state(1);
  let keseharianEditLoading = $state(false);
  let keseharianDeletingId = $state(null);

  // --- State: Kop & Logo Rapor ---
  let customLogoUrl = $state('');
  let logoX = $state(600);
  let logoY = $state(20);
  let logoSize = $state(80);
  let dividerThickness = $state(3);
  let kopSpacingTop = $state(0);
  let kopSpacingBottom = $state(16);
  let dividerSpacingBottom = $state(24);
  let tampilkanRombelRapor = $state(true);

  let isDragging = $state(false);
  let startX = 0,
    startY = 0;
  let initialLogoX = 0,
    initialLogoY = 0;
  let isSavingLogo = $state(false);

  let kopLines = $state([]);
  let lastLoadedKey = '';
  const sekolahDetailLogoCache = new SvelteMap();

  function resetTransientState() {
    surahSearch = '';
    surahJuzFilter = 0;
    konfigurasiError = '';
    konfigurasiSuccess = '';
    showConfirmChangeModal = false;
    showDiniyahForm = false;
    diniyahEditingId = null;
    diniyahFormError = '';
    diniyahKonfigurasiError = '';
    diniyahKonfigurasiSuccess = '';
    showKeseharianForm = false;
    keseharianEditingId = null;
    keseharianFormError = '';
    keseharianKonfigurasiError = '';
    keseharianKonfigurasiSuccess = '';
    showPelanggaranForm = false;
    pelanggaranEditingId = null;
    pelanggaranFormError = '';
    errorPelanggaran = '';
    showIqobForm = false;
    iqobEditingId = null;
    iqobFormError = '';
    errorIqob = '';
    errorMateri = '';
    errorDiniyah = '';
    errorKeseharian = '';
  }

  $effect(() => {
    if (!selectedSekolah) {
      lastLoadedKey = '';
      return;
    }
    if (!hasKonfigurasiAccess || !aksesLoaded) return;

    const validTabs = [
      hasTahfiz && 'tahfiz',
      hasTahsin && 'tahsin',
      hasDiniyah && 'diniyah',
      hasKeseharian && 'keseharian',
      (hasTahfiz || hasTahsin || hasDiniyah || hasKeseharian) && 'kop_logo'
    ].filter(Boolean);
    if (validTabs.length > 0 && !validTabs.includes(activeTab)) {
      activeTab = validTabs[0];
    }

    const loadKey = `${selectedSekolah.id}:${activeKonfigTaId}:${activeKonfigSemId}:${hasTahfiz ? 1 : 0}:${hasDiniyah ? 1 : 0}:${hasKeseharian ? 1 : 0}`;
    if (loadKey === lastLoadedKey) return;
    lastLoadedKey = loadKey;

    resetTransientState();
    materiList = [];
    kelasKelulusanOptions = [];
    selectedTingkatKelulusan = [];
    originalTingkatKelulusan = [];
    kriteriaPenilaian = [];
    selectedJuzKelulusan = getDefaultJuzForJenjang(selectedSekolah);
    originalJuzKelulusan = '';
    totalSiswaKelulusan = 0;
    diniyahList = [];
    diniyahKriteriaPenilaian = [];
    indikators = [];
    pelanggaranList = [];
    iqobList = [];
    keseharianKriteriaPenilaian = [];

    if (hasTahfiz || hasTahsin) {
      loadKonfigurasiNilaiTahfiz();
    }
    if (hasTahfiz) {
      loadMateri();
      loadKelasKelulusanOptions();
    }
    if (hasDiniyah) {
      loadDiniyah();
      loadKonfigurasiNilaiDiniyah();
    }
    if (hasKeseharian) {
      loadIndikators();
      loadPelanggaran();
      loadIqob();
      loadKonfigurasiKeseharian();
    }
  });

  $effect(() => {
    if (activeTab === 'kop_logo' && selectedSekolah?.id) {
      loadKopLogoData();
    }
  });

  async function loadKopLogoData() {
    if (!selectedSekolah || activeTab !== 'kop_logo') return;

    const sekolahId = selectedSekolah.id;
    const selectedSchool = selectedSekolah;
    let detail = sekolahDetailLogoCache.get(sekolahId);
    if (!detail) {
      try {
        const res = await fetch(`${apiUrl}/api/guru/sekolah/${sekolahId}`, { credentials: 'include' });
        if (res.ok) detail = await res.json();
      } catch (err) {
        console.error('Gagal mengambil detail sekolah untuk kop/logo', err);
      }
      if (detail) sekolahDetailLogoCache.set(sekolahId, detail);
    }
    if (selectedSekolah?.id !== sekolahId || activeTab !== 'kop_logo') return;

    const source = detail || selectedSchool;
    customLogoUrl = source.logo_base64 || '';
    logoX = source.logo_x ?? 600;
    logoY = source.logo_y ?? 20;
    logoSize = source.logo_size || 80;
    dividerThickness = source.divider_thickness || 3;

    const kopConfig = parseKopConfig(source.kop_surat, getDefaultKopLines(source));
    kopLines = kopConfig.lines;
    kopSpacingTop = kopConfig.spacing_top;
    kopSpacingBottom = kopConfig.spacing_bottom;
    dividerSpacingBottom = kopConfig.divider_spacing_bottom;
    tampilkanRombelRapor = kopConfig.tampilkan_rombel;
  }

  function handleLogoUpload(e) {
    const file = e.target.files[0];
    if (file) {
      const reader = new FileReader();
      reader.onload = (evt) => {
        customLogoUrl = evt.target.result;
      };
      reader.readAsDataURL(file);
    }
  }

  function clearLogo() {
    customLogoUrl = '';
  }

  function onLogoPointerDown(e) {
    e.preventDefault();
    isDragging = true;
    startX = e.clientX;
    startY = e.clientY;
    initialLogoX = logoX;
    initialLogoY = logoY;
    window.addEventListener('pointermove', onLogoPointerMove);
    window.addEventListener('pointerup', onLogoPointerUp);
    window.addEventListener('pointercancel', onLogoPointerUp);
  }

  function onLogoPointerMove(e) {
    if (!isDragging) return;
    const dx = e.clientX - startX;
    const dy = e.clientY - startY;
    logoX = Math.round(initialLogoX + dx);
    logoY = Math.round(initialLogoY + dy);
  }

  function onLogoPointerUp() {
    isDragging = false;
    window.removeEventListener('pointermove', onLogoPointerMove);
    window.removeEventListener('pointerup', onLogoPointerUp);
    window.removeEventListener('pointercancel', onLogoPointerUp);
  }

  function addKopLine() {
    kopLines.push({
      text: 'Teks Baru',
      color: '#000000',
      size: 14,
      bold: false,
      italic: false,
      margin_top: 0,
      margin_bottom: 0
    });
  }

  function removeKopLine(index) {
    kopLines.splice(index, 1);
  }

  async function saveLogoSettings() {
    isSavingLogo = true;
    try {
      const payload = {
        logo_base64: customLogoUrl,
        logo_x: logoX,
        logo_y: logoY,
        logo_size: logoSize,
        kop_surat: serializeKopConfig(kopLines, {
          spacing_top: kopSpacingTop,
          spacing_bottom: kopSpacingBottom,
          divider_spacing_bottom: dividerSpacingBottom,
          tampilkan_rombel: tampilkanRombelRapor
        }),
        divider_thickness: dividerThickness
      };
      const res = await fetch(`${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/rapor-logo`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      });
      if (!res.ok) throw new Error('Gagal menyimpan pengaturan rapor');
      toastStore.show('Pengaturan Kop dan Logo Rapor berhasil disimpan', 'success');

      const cachedDetail = sekolahDetailLogoCache.get(selectedSekolah.id);
      sekolahDetailLogoCache.set(selectedSekolah.id, {
        ...(cachedDetail || selectedSekolah),
        logo_base64: customLogoUrl,
        logo_x: logoX,
        logo_y: logoY,
        logo_size: logoSize,
        kop_surat: payload.kop_surat,
        divider_thickness: dividerThickness
      });

      // Update local state directly so it persists if we don't refetch sekolah list immediately
      guruState.sekolahList = guruState.sekolahList.map((s) => {
        if (s.id === selectedSekolah.id) {
          return {
            ...s,
            logo_base64: customLogoUrl,
            logo_x: logoX,
            logo_y: logoY,
            logo_size: logoSize,
            kop_surat: payload.kop_surat,
            divider_thickness: dividerThickness
          };
        }
        return s;
      });
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      isSavingLogo = false;
    }
  }

  function buildKonfigPeriodQuery() {
    const parts = [];
    if (activeKonfigTaId > 0) parts.push(`tahun_ajaran_id=${activeKonfigTaId}`);
    if (activeKonfigSemId > 0) parts.push(`semester_id=${activeKonfigSemId}`);
    return parts.length > 0 ? `?${parts.join('&')}` : '';
  }

  async function loadMateri() {
    if (!selectedSekolah) return;
    loadingMateri = true;
    errorMateri = '';
    try {
      const periodQuery = buildKonfigPeriodQuery();
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/materi-tahfiz/all${periodQuery}`,
        {
          credentials: 'include'
        }
      );
      if (!res.ok) throw new Error('Gagal memuat materi');
      materiList = await res.json();
    } catch (err) {
      errorMateri = err.message;
    } finally {
      loadingMateri = false;
    }
  }

  async function loadKonfigurasiNilaiTahfiz() {
    if (!selectedSekolah) return;
    loadingKonfigurasi = true;
    konfigurasiError = '';
    konfigurasiSuccess = '';
    try {
      const periodQuery = buildKonfigPeriodQuery();
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/konfigurasi-nilai-tahfiz${periodQuery}`,
        {
          credentials: 'include'
        }
      );
      if (!res.ok) throw new Error('Gagal memuat pengaturan nilai kelulusan');
      const payload = await res.json();
      alquranYearConfigured = Boolean(payload.is_configured ?? (Array.isArray(payload.indikator_tahfiz) && payload.indikator_tahfiz.length > 0));
      originalPembagi = payload.pembagi || 1;
      selectedTingkatKelulusan = payload.tingkat_level_kelulusan || [];
      originalTingkatKelulusan = [...selectedTingkatKelulusan];
      kriteriaPenilaian = payload.kriteria_penilaian || [];
      originalKriteriaPenilaian = kriteriaPenilaian.map((k) => ({ ...k }));

      if (payload.juz_kelulusan) {
        selectedJuzKelulusan = payload.juz_kelulusan
          .split(',')
          .map((s) => parseInt(s.trim()))
          .filter((n) => !isNaN(n));
      } else {
        selectedJuzKelulusan = getDefaultJuzForJenjang(selectedSekolah);
      }
      originalJuzKelulusan = selectedJuzKelulusan.slice().sort((a, b) => a - b).join(',');
      totalSiswaKelulusan = payload.total_siswa_kelulusan || 0;
      indikatorTahfizList = Array.isArray(payload.indikator_tahfiz) ? payload.indikator_tahfiz : [];
      totalSkorMaksPerMateri = Number(payload.total_skor_maks_per_materi || 0);
      aktifSambungAyat = Boolean(payload.aktif_sambung_ayat);
      tahsinSkorMin = Number(payload.tahsin_skor_min || 1);
      tahsinSkorMaks = Number(payload.tahsin_skor_maks || 100);
    } catch (err) {
      konfigurasiError = err.message;
    } finally {
      loadingKonfigurasi = false;
    }
  }

  async function loadKelasKelulusanOptions() {
    if (!selectedSekolah) return;
    try {
      const taQuery = activeKonfigTaId > 0 ? `?tahun_ajaran_id=${activeKonfigTaId}` : '';
      const res = await fetch(`${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/kelas${taQuery}`, {
        credentials: 'include'
      });
      if (!res.ok) throw new Error('Gagal memuat daftar kelas');
      const kelasData = await res.json();
      const levelMap = new SvelteMap();
      for (const kelas of kelasData || []) {
        const level = Number(kelas.tingkat_level || 0);
        if (level <= 0 || levelMap.has(level)) continue;
        levelMap.set(level, {
          level,
          label: kelas.tingkat ? `Kelas ${kelas.tingkat}` : `Tingkat ${level}`
        });
      }
      kelasKelulusanOptions = Array.from(levelMap.values()).sort((a, b) => a.level - b.level);
    } catch (err) {
      konfigurasiError = err.message;
    }
  }

  async function simpanKonfigurasiNilaiTahfiz(force = false) {
    if (selectedJuzKelulusan.length === 0) {
      konfigurasiError = 'Wajib memilih minimal 1 Juz pada tab Target Ujian Lulus Sekolah.';
      konfigurasiSuccess = '';
      return;
    }
    if (selectedTingkatKelulusan.length === 0) {
      konfigurasiError = 'Pilih minimal 1 tingkat kelas pada tab Target Ujian Lulus Sekolah sebelum menyimpan.';
      konfigurasiSuccess = '';
      return;
    }

    const currentJuzStr = selectedJuzKelulusan.slice().sort((a, b) => a - b).join(',');
    
    // Anti-Human-Error: Peringatan jika mengubah target saat santri sudah dinilai
    if (!force && totalSiswaKelulusan > 0 && originalJuzKelulusan && currentJuzStr !== originalJuzKelulusan) {
      showConfirmChangeModal = true;
      return;
    }
    showConfirmChangeModal = false;

    konfigurasiSaving = true;
    konfigurasiError = '';
    konfigurasiSuccess = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/konfigurasi-nilai-tahfiz`,
        {
          method: 'POST',
          credentials: 'include',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            tahun_ajaran_id: activeKonfigTaId > 0 ? activeKonfigTaId : undefined,
            semester_id: activeKonfigSemId > 0 ? activeKonfigSemId : undefined,
            jenis_penilaian: 'kelulusan',
            pembagi: computedPembagi,
            juz_kelulusan: currentJuzStr,
            tingkat_level_kelulusan: selectedTingkatKelulusan,
            kriteria_penilaian: originalKriteriaPenilaian
          })
        }
      );
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal menyimpan pengaturan nilai kelulusan');
      }
      const payload = await res.json();
      originalJuzKelulusan = currentJuzStr;
      originalTingkatKelulusan = [...(payload.tingkat_level_kelulusan || selectedTingkatKelulusan)];
      originalPembagi = payload.pembagi || computedPembagi;
      selectedTingkatKelulusan = [...originalTingkatKelulusan];
      originalKriteriaPenilaian = (payload.kriteria_penilaian || originalKriteriaPenilaian).map((k) => ({ ...k }));
      konfigurasiSuccess = 'Pengaturan nilai ujian kelulusan berhasil disimpan.';
      toastStore.show('Konfigurasi ujian kelulusan berhasil disimpan.', 'success');
    } catch (err) {
      konfigurasiError = err.message;
      toastStore.show(err.message || 'Gagal menyimpan pengaturan nilai kelulusan', 'error');
    } finally {
      konfigurasiSaving = false;
    }
  }

  async function simpanKriteriaTahfiz() {
    if (!selectedSekolah) return;
    const savedJuzStr =
      originalJuzKelulusan ||
      (selectedJuzKelulusan.length > 0
        ? selectedJuzKelulusan.slice().sort((a, b) => a - b).join(',')
        : getDefaultJuzForJenjang(selectedSekolah).join(','));

    konfigurasiSaving = true;
    konfigurasiError = '';
    konfigurasiSuccess = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/konfigurasi-nilai-tahfiz`,
        {
          method: 'POST',
          credentials: 'include',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            tahun_ajaran_id: activeKonfigTaId > 0 ? activeKonfigTaId : undefined,
            semester_id: activeKonfigSemId > 0 ? activeKonfigSemId : undefined,
            jenis_penilaian: 'kelulusan',
            pembagi: originalPembagi || computedPembagi || 1,
            juz_kelulusan: savedJuzStr,
            tingkat_level_kelulusan: originalTingkatKelulusan,
            kriteria_penilaian: kriteriaPenilaian
          })
        }
      );
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal menyimpan kriteria penilaian Tahfiz');
      }
      const payload = await res.json();
      kriteriaPenilaian = payload.kriteria_penilaian || kriteriaPenilaian;
      originalKriteriaPenilaian = kriteriaPenilaian.map((k) => ({ ...k }));
      konfigurasiSuccess = 'Predikat nilai rapor Tahfiz, Tasmi\', dan Lulus Sekolah berhasil disimpan.';
      toastStore.show('Predikat nilai rapor berhasil disimpan.', 'success');
    } catch (err) {
      konfigurasiError = err.message;
      toastStore.show(err.message || 'Gagal menyimpan kriteria penilaian Tahfiz', 'error');
    } finally {
      konfigurasiSaving = false;
    }
  }

  async function downloadTemplateBlob(urlPath, fallbackFilename) {
    try {
      const res = await fetch(urlPath, { credentials: 'include' });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal mengunduh template.');
      }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = fallbackFilename;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      URL.revokeObjectURL(url);
      toastStore.show('Template berhasil diunduh.', 'success');
    } catch (err) {
      toastStore.show(err.message || 'Gagal mengunduh template.', 'error');
    }
  }

  async function toggleAktif(materi) {
    try {
      const aktifBaru = !materi.aktif;
      const res = await fetch(`${apiUrl}/api/guru/materi-tahfiz/${materi.id}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nama_materi: materi.nama_materi,
          juz: materi.juz,
          urutan: materi.urutan,
          aktif: aktifBaru
        })
      });
      if (!res.ok) throw new Error('Gagal mengubah status surah');
      await loadMateri();
      toastStore.show(
        `${materi.nama_materi} ${aktifBaru ? 'diaktifkan' : 'dinonaktifkan'}.`,
        'success'
      );
    } catch (err) {
      errorMateri = err.message;
      toastStore.show(err.message || 'Gagal mengubah status surah', 'error');
    }
  }

  function toggleTingkatKelulusan(level) {
    if (selectedTingkatKelulusan.includes(level)) {
      selectedTingkatKelulusan = selectedTingkatKelulusan.filter((item) => item !== level);
    } else {
      selectedTingkatKelulusan = [...selectedTingkatKelulusan, level].sort((a, b) => a - b);
    }
  }

  function tambahKriteria() {
    kriteriaPenilaian = [...kriteriaPenilaian, { min: 0, max: 0, arab: '', indo: '' }];
  }

  function hapusKriteria(index) {
    kriteriaPenilaian = kriteriaPenilaian.filter((_, i) => i !== index);
  }

  // ===== DINIYAH FUNCTIONS =====
  async function loadDiniyah() {
    if (!selectedSekolah) return;
    loadingDiniyah = true;
    errorDiniyah = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/mapel-diniyah/all`,
        {
          credentials: 'include'
        }
      );
      if (!res.ok) throw new Error('Gagal memuat mapel diniyah');
      diniyahList = await res.json();
    } catch (err) {
      errorDiniyah = err.message;
    } finally {
      loadingDiniyah = false;
    }
  }

  async function loadKonfigurasiNilaiDiniyah() {
    if (!selectedSekolah) return;
    diniyahKonfigurasiLoading = true;
    diniyahKonfigurasiError = '';
    diniyahKonfigurasiSuccess = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/konfigurasi-nilai-diniyah`,
        {
          credentials: 'include'
        }
      );
      if (!res.ok) throw new Error('Gagal memuat pengaturan kriteria penilaian diniyah');
      const payload = await res.json();
      diniyahKriteriaPenilaian = payload.kriteria_penilaian || [];
    } catch (err) {
      diniyahKonfigurasiError = err.message;
    } finally {
      diniyahKonfigurasiLoading = false;
    }
  }

  async function simpanKonfigurasiNilaiDiniyah() {
    diniyahKonfigurasiSaving = true;
    diniyahKonfigurasiError = '';
    diniyahKonfigurasiSuccess = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/konfigurasi-nilai-diniyah`,
        {
          method: 'POST',
          credentials: 'include',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            kriteria_penilaian: diniyahKriteriaPenilaian
          })
        }
      );
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal menyimpan pengaturan nilai diniyah');
      }
      const payload = await res.json();
      diniyahKriteriaPenilaian = payload.kriteria_penilaian || diniyahKriteriaPenilaian;
      diniyahKonfigurasiSuccess = 'Pengaturan kriteria penilaian diniyah berhasil disimpan.';
      toastStore.show('Kriteria penilaian diniyah berhasil disimpan.', 'success');
    } catch (err) {
      diniyahKonfigurasiError = err.message;
      toastStore.show(err.message || 'Gagal menyimpan pengaturan nilai diniyah', 'error');
    } finally {
      diniyahKonfigurasiSaving = false;
    }
  }

  function tambahKriteriaDiniyah() {
    diniyahKriteriaPenilaian = [
      ...diniyahKriteriaPenilaian,
      { min: 0, max: 0, arab: '', indo: '' }
    ];
  }

  function hapusKriteriaDiniyah(index) {
    diniyahKriteriaPenilaian = diniyahKriteriaPenilaian.filter((_, i) => i !== index);
  }

  async function translateDiniyahForm() {
    if (!diniyahFormNama.trim()) return;
    isTranslatingDiniyahForm = true;
    try {
      const res = await fetch(
        `https://translate.googleapis.com/translate_a/single?client=gtx&sl=id&tl=ar&dt=t&q=${encodeURIComponent(diniyahFormNama)}`
      );
      const data = await res.json();
      if (data && data[0] && data[0][0] && data[0][0][0]) {
        diniyahFormNamaArab = data[0][0][0];
      } else {
        toastStore.show('Gagal menerjemahkan teks.', 'error');
      }
    } catch (err) {
      console.error('Translation error:', err);
      toastStore.show('Terjadi kesalahan jaringan saat menerjemahkan.', 'error');
    } finally {
      isTranslatingDiniyahForm = false;
    }
  }

  async function tambahDiniyah() {
    if (!diniyahFormNama.trim()) {
      diniyahFormError = 'Nama mapel wajib diisi.';
      return;
    }
    diniyahFormLoading = true;
    diniyahFormError = '';
    try {
      const res = await fetch(`${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/mapel-diniyah`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nama_mapel: diniyahFormNama.trim(),
          nama_mapel_arab: diniyahFormNamaArab.trim(),
          kategori: diniyahFormKategori,
          urutan: diniyahFormUrutan ? Number(diniyahFormUrutan) : 0
        })
      });
      if (!res.ok) {
        const b = await res.json().catch(() => ({}));
        throw new Error(b.message || 'Gagal menambahkan mapel');
      }
      diniyahFormNama = '';
      diniyahFormNamaArab = '';
      diniyahFormKategori = 'tes_tulis';
      diniyahFormUrutan = '';
      showDiniyahForm = false;
      await loadDiniyah();
      toastStore.show('Mapel diniyah berhasil ditambahkan.', 'success');
    } catch (err) {
      diniyahFormError = err.message;
      toastStore.show(err.message || 'Gagal menambahkan mapel', 'error');
    } finally {
      diniyahFormLoading = false;
    }
  }

  function startDiniyahEdit(m) {
    diniyahEditingId = m.id;
    diniyahEditNama = m.nama_mapel;
    diniyahEditNamaArab = m.nama_mapel_arab || '';
    diniyahEditKategori = m.kategori || 'tes_tulis';
    diniyahEditUrutan = m.urutan > 0 ? String(m.urutan) : '';
  }

  function cancelDiniyahEdit() {
    diniyahEditingId = null;
  }

  async function simpanDiniyahEdit(m) {
    if (!diniyahEditNama.trim()) return;
    diniyahEditLoading = true;
    try {
      const res = await fetch(`${apiUrl}/api/guru/mapel-diniyah/${m.id}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nama_mapel: diniyahEditNama.trim(),
          nama_mapel_arab: diniyahEditNamaArab.trim(),
          kategori: diniyahEditKategori,
          urutan: diniyahEditUrutan ? Number(diniyahEditUrutan) : 0
        })
      });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal menyimpan');
      }
      diniyahEditingId = null;
      await loadDiniyah();
      toastStore.show('Mapel diniyah berhasil diperbarui.', 'success');
    } catch (err) {
      errorDiniyah = err.message;
      toastStore.show(err.message || 'Gagal menyimpan mapel diniyah', 'error');
    } finally {
      diniyahEditLoading = false;
    }
  }

  async function toggleDiniyahAktif(m) {
    try {
      const res = await fetch(`${apiUrl}/api/guru/mapel-diniyah/${m.id}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nama_mapel: m.nama_mapel,
          nama_mapel_arab: m.nama_mapel_arab || '',
          kategori: m.kategori || 'tes_tulis',
          urutan: m.urutan || 0,
          aktif: !m.aktif
        })
      });
      if (!res.ok) throw new Error('Gagal mengubah status');
      await loadDiniyah();
      toastStore.show(`Status ${m.nama_mapel} diperbarui.`, 'success');
    } catch (err) {
      errorDiniyah = err.message;
      toastStore.show(err.message || 'Gagal mengubah status', 'error');
    }
  }

  async function hapusDiniyah(id) {
    if (
      !(await modalStore.show({
        title: 'Hapus Mapel Diniyah',
        message: 'Yakin ingin menghapus mapel ini?',
        confirmText: 'Ya, Hapus',
        variant: 'danger'
      }))
    ) {
      return;
    }
    diniyahDeletingId = id;
    try {
      const res = await fetch(`${apiUrl}/api/guru/mapel-diniyah/${id}`, {
        method: 'DELETE',
        credentials: 'include'
      });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal menghapus');
      }
      await loadDiniyah();
      toastStore.show('Mapel diniyah dihapus.', 'success');
    } catch (err) {
      errorDiniyah = err.message;
      toastStore.show(err.message || 'Gagal menghapus mapel diniyah', 'error');
    } finally {
      diniyahDeletingId = null;
    }
  }

  function batalDiniyahForm() {
    showDiniyahForm = false;
    diniyahFormNama = '';
    diniyahFormNamaArab = '';
    diniyahFormKategori = 'tes_tulis';
    diniyahFormUrutan = '';
    diniyahFormError = '';
  }

  // ==== INDIKATOR KESEHARIAN ACTIONS ====
  async function loadIndikators() {
    if (!selectedSekolah) return;
    loadingKeseharian = true;
    errorKeseharian = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/keseharian/indikator`,
        {
          credentials: 'include'
        }
      );
      if (!res.ok) throw new Error('Gagal memuat indikator keseharian.');

      const body = await res.json();
      indikators = body.data || [];
    } catch (err) {
      errorKeseharian = err.message;
    } finally {
      loadingKeseharian = false;
    }
  }

  function handleDownloadTemplateKeseharian() {
    if (!selectedSekolah) return;
    downloadTemplateBlob(
      `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/keseharian/indikator/template`,
      'template_indikator_keseharian.xlsx'
    );
  }

  async function handleImportKeseharian(event) {
    if (!selectedSekolah) return;
    const file = event.target.files[0];
    if (!file) return;

    loadingImportKeseharian = true;
    errorKeseharian = '';
    const formData = new FormData();
    formData.append('file', file);

    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/keseharian/indikator/import`,
        {
          method: 'POST',
          credentials: 'include',
          body: formData
        }
      );
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.message || 'Gagal melakukan import indikator');
      }
      toastStore.show(data.message || 'Import indikator keseharian berhasil', 'success');
      await loadIndikators();
    } catch (err) {
      errorKeseharian = err.message;
      toastStore.show(errorKeseharian, 'error');
    } finally {
      loadingImportKeseharian = false;
      if (fileInputKeseharian) {
        fileInputKeseharian.value = '';
      }
    }
  }

  function startKeseharianEdit(ind) {
    keseharianEditingId = ind.id;
    keseharianEditNama = ind.nama;
    keseharianEditNilaiPengurang = ind.nilai_pengurang || 1;
  }

  function cancelKeseharianEdit() {
    keseharianEditingId = null;
    keseharianEditNama = '';
    keseharianEditNilaiPengurang = 1;
  }

  async function simpanKeseharianEdit(ind) {
    if (!keseharianEditNama.trim()) return;
    keseharianEditLoading = true;
    try {
      const res = await fetch(`${apiUrl}/api/guru/keseharian/indikator/${ind.id}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nama: keseharianEditNama.trim(),
          nilai_pengurang: Number(keseharianEditNilaiPengurang) || 1,
          aktif: ind.aktif
        })
      });
      if (!res.ok) throw new Error('Gagal menyimpan perubahan');
      await loadIndikators();
      cancelKeseharianEdit();
      toastStore.show('Indikator keseharian diperbarui', 'success');
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      keseharianEditLoading = false;
    }
  }

  async function toggleKeseharianAktif(ind) {
    try {
      const res = await fetch(`${apiUrl}/api/guru/keseharian/indikator/${ind.id}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ nama: ind.nama, nilai_pengurang: ind.nilai_pengurang, aktif: !ind.aktif })
      });
      if (!res.ok) throw new Error('Gagal mengubah status');
      await loadIndikators();
    } catch (err) {
      toastStore.show(err.message, 'error');
    }
  }

  async function hapusKeseharian(id) {
    if (!(await modalStore.show({ message: 'Hapus indikator ini?', variant: 'danger', confirmText: 'Ya, Hapus' }))) return;
    keseharianDeletingId = id;
    try {
      const res = await fetch(`${apiUrl}/api/guru/keseharian/indikator/${id}`, {
        method: 'DELETE',
        credentials: 'include'
      });
      if (!res.ok) throw new Error('Gagal menghapus');
      await loadIndikators();
      toastStore.show('Indikator dihapus.', 'success');
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      keseharianDeletingId = null;
    }
  }

  function batalKeseharianForm() {
    showKeseharianForm = false;
    keseharianFormNama = '';
    keseharianFormNilaiPengurang = 1;
    keseharianFormError = '';
  }

  async function tambahKeseharian() {
    if (!keseharianFormNama.trim()) {
      keseharianFormError = 'Nama indikator harus diisi';
      return;
    }
    keseharianFormLoading = true;
    keseharianFormError = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/keseharian/indikator`,
        {
          method: 'POST',
          credentials: 'include',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            nama: keseharianFormNama.trim(),
            nilai_pengurang: Number(keseharianFormNilaiPengurang) || 1,
            aktif: true
          })
        }
      );
      if (!res.ok) throw new Error('Gagal menyimpan indikator');
      await loadIndikators();
      batalKeseharianForm();
      toastStore.show('Indikator keseharian ditambahkan.', 'success');
    } catch (err) {
      keseharianFormError = err.message;
      toastStore.show(err.message, 'error');
    } finally {
      keseharianFormLoading = false;
    }
  }

  // ==== KESEHARIAN KONFIGURASI KRITERIA ====
  async function loadKonfigurasiKeseharian() {
    if (!selectedSekolah) return;
    keseharianKonfigurasiLoading = true;
    keseharianKonfigurasiError = '';
    keseharianKonfigurasiSuccess = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/konfigurasi-nilai-keseharian`,
        {
          credentials: 'include'
        }
      );
      if (!res.ok) throw new Error('Gagal memuat pengaturan kriteria penilaian keseharian');
      const payload = await res.json();
      keseharianKriteriaPenilaian = payload.kriteria_penilaian || [];
    } catch (err) {
      keseharianKonfigurasiError = err.message;
    } finally {
      keseharianKonfigurasiLoading = false;
    }
  }

  async function simpanKeseharianKonfigurasi() {
    keseharianKonfigurasiSaving = true;
    keseharianKonfigurasiError = '';
    keseharianKonfigurasiSuccess = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/konfigurasi-nilai-keseharian`,
        {
          method: 'POST',
          credentials: 'include',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            kriteria_penilaian: keseharianKriteriaPenilaian
          })
        }
      );
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        throw new Error(body.message || 'Gagal menyimpan pengaturan nilai keseharian');
      }
      const payload = await res.json();
      keseharianKriteriaPenilaian = payload.kriteria_penilaian || keseharianKriteriaPenilaian;
      keseharianKonfigurasiSuccess = 'Pengaturan kriteria penilaian keseharian berhasil disimpan.';
      toastStore.show('Kriteria penilaian keseharian berhasil disimpan.', 'success');
    } catch (err) {
      keseharianKonfigurasiError = err.message;
      toastStore.show(err.message || 'Gagal menyimpan kriteria keseharian', 'error');
    } finally {
      keseharianKonfigurasiSaving = false;
    }
  }

  function tambahKeseharianKriteria() {
    keseharianKriteriaPenilaian = [
      ...keseharianKriteriaPenilaian,
      { min: 0, max: 0, arab: '', indo: '' }
    ];
  }

  function hapusKeseharianKriteria(index) {
    keseharianKriteriaPenilaian = keseharianKriteriaPenilaian.filter((_, i) => i !== index);
  }

  // ==== PELANGGARAN CRUD ====
  let pelanggaranList = $state([]);
  let loadingPelanggaran = $state(false);
  let errorPelanggaran = $state('');
  let showPelanggaranForm = $state(false);

  let iqobList = $state([]);
  let iqobFormNama = $state('');
  let iqobFormPoin = $state(0);
  let iqobFormKeterangan = $state('');
  let iqobFormLoading = $state(false);
  let iqobFormError = $state('');
  let iqobEditingId = $state(null);
  let iqobEditNama = $state('');
  let iqobEditPoin = $state(0);
  let iqobEditKeterangan = $state('');
  let iqobEditLoading = $state(false);
  let iqobDeletingId = $state(null);
  let loadingIqob = $state(false);
  let errorIqob = $state('');
  let showIqobForm = $state(false);
  let pelanggaranFormNama = $state('');
  let pelanggaranFormPoin = $state(0);
  let pelanggaranFormLoading = $state(false);
  let pelanggaranFormError = $state('');
  let pelanggaranEditingId = $state(null);
  let pelanggaranEditNama = $state('');
  let pelanggaranEditPoin = $state(0);
  let pelanggaranEditLoading = $state(false);
  let pelanggaranDeletingId = $state(null);

  // Import Pelanggaran
  let fileInputPelanggaran = $state(null);
  let loadingImportPelanggaran = $state(false);

  // Import Iqob
  let fileInputIqob = $state(null);
  let loadingImportIqob = $state(false);
  async function loadPelanggaran() {
    if (!selectedSekolah) return;
    loadingPelanggaran = true;
    errorPelanggaran = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/pelanggaran/jenis`,
        { credentials: 'include' }
      );
      if (!res.ok) throw new Error('Gagal memuat jenis pelanggaran.');
      const body = await res.json();
      pelanggaranList = body.data || [];
    } catch (err) {
      errorPelanggaran = err.message;
    } finally {
      loadingPelanggaran = false;
    }
  }

  async function tambahPelanggaran() {
    if (!pelanggaranFormNama.trim()) {
      pelanggaranFormError = 'Nama pelanggaran harus diisi';
      return;
    }
    pelanggaranFormLoading = true;
    pelanggaranFormError = '';
    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/pelanggaran/jenis`,
        {
          method: 'POST',
          credentials: 'include',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            nama: pelanggaranFormNama.trim(),
            poin: Number(pelanggaranFormPoin) || 0,
            aktif: true
          })
        }
      );
      if (!res.ok) throw new Error('Gagal menyimpan jenis pelanggaran');
      await loadPelanggaran();
      pelanggaranFormNama = '';
      pelanggaranFormPoin = 0;
      showPelanggaranForm = false;
      toastStore.show('Jenis pelanggaran ditambahkan.', 'success');
    } catch (err) {
      pelanggaranFormError = err.message;
      toastStore.show(err.message, 'error');
    } finally {
      pelanggaranFormLoading = false;
    }
  }

  function handleDownloadTemplatePelanggaran() {
    if (!selectedSekolah) return;
    downloadTemplateBlob(
      `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/pelanggaran/jenis/template`,
      'template_jenis_pelanggaran.xlsx'
    );
  }

  async function handleImportPelanggaran(event) {
    if (!selectedSekolah) return;
    const file = event.target.files[0];
    if (!file) return;

    loadingImportPelanggaran = true;
    errorPelanggaran = '';
    const formData = new FormData();
    formData.append('file', file);

    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/pelanggaran/jenis/import`,
        {
          method: 'POST',
          credentials: 'include',
          body: formData
        }
      );
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.message || 'Gagal melakukan import');
      }
      toastStore.show(data.message || 'Import berhasil', 'success');
      await loadPelanggaran();
    } catch (err) {
      errorPelanggaran = err.message;
      toastStore.show(err.message || 'Gagal melakukan import', 'error');
    } finally {
      loadingImportPelanggaran = false;
      if (fileInputPelanggaran) {
        fileInputPelanggaran.value = '';
      }
    }
  }

  function startPelanggaranEdit(p) {
    pelanggaranEditingId = p.id;
    pelanggaranEditNama = p.nama;
    pelanggaranEditPoin = p.poin || 0;
  }
  function cancelPelanggaranEdit() {
    pelanggaranEditingId = null;
  }

  async function simpanPelanggaranEdit(p) {
    if (!pelanggaranEditNama.trim()) return;
    pelanggaranEditLoading = true;
    try {
      const res = await fetch(`${apiUrl}/api/guru/pelanggaran/jenis/${p.id}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nama: pelanggaranEditNama.trim(),
          poin: Number(pelanggaranEditPoin) || 0,
          aktif: p.aktif
        })
      });
      if (!res.ok) throw new Error('Gagal menyimpan perubahan');
      await loadPelanggaran();
      cancelPelanggaranEdit();
      toastStore.show('Jenis pelanggaran diperbarui', 'success');
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      pelanggaranEditLoading = false;
    }
  }

  async function togglePelanggaranAktif(p) {
    try {
      const res = await fetch(`${apiUrl}/api/guru/pelanggaran/jenis/${p.id}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ nama: p.nama, poin: p.poin, aktif: !p.aktif })
      });
      if (!res.ok) throw new Error('Gagal mengubah status');
      await loadPelanggaran();
    } catch (err) {
      toastStore.show(err.message, 'error');
    }
  }

  async function loadIqob() {
    if (!selectedSekolah) return;
    loadingIqob = true;
    errorIqob = '';
    try {
      const res = await fetch(`${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/iqob/jenis`, {
        credentials: 'include'
      });
      if (!res.ok) throw new Error('Gagal memuat jenis iqob.');
      const body = await res.json();
      iqobList = body.data || [];
    } catch (err) {
      errorIqob = err.message;
    } finally {
      loadingIqob = false;
    }
  }

  async function tambahIqob() {
    if (!iqobFormNama.trim()) {
      iqobFormError = 'Nama iqob harus diisi';
      return;
    }
    iqobFormLoading = true;
    iqobFormError = '';
    try {
      const res = await fetch(`${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/iqob/jenis`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nama: iqobFormNama.trim(),
          poin: Number(iqobFormPoin) || 0,
          keterangan: iqobFormKeterangan.trim(),
          aktif: true
        })
      });
      if (!res.ok) throw new Error('Gagal menyimpan jenis iqob');
      await loadIqob();
      await loadKonfigurasiKeseharian();


      iqobFormNama = '';
      iqobFormPoin = 0;
      iqobFormKeterangan = '';
      showIqobForm = false;
      toastStore.show('Jenis Iqob berhasil ditambahkan', 'success');
    } catch (err) {
      iqobFormError = err.message;
    } finally {
      iqobFormLoading = false;
    }
  }

  function handleDownloadTemplateIqob() {
    if (!selectedSekolah) return;
    downloadTemplateBlob(
      `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/iqob/jenis/template`,
      'template_jenis_iqob.xlsx'
    );
  }

  async function handleImportIqob(event) {
    if (!selectedSekolah) return;
    const file = event.target.files[0];
    if (!file) return;

    loadingImportIqob = true;
    errorIqob = '';
    const formData = new FormData();
    formData.append('file', file);

    try {
      const res = await fetch(
        `${apiUrl}/api/guru/sekolah/${selectedSekolah.id}/iqob/jenis/import`,
        {
          method: 'POST',
          credentials: 'include',
          body: formData
        }
      );
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.message || 'Gagal melakukan import');
      }
      toastStore.show(data.message || 'Import berhasil', 'success');
      await loadIqob();
    } catch (err) {
      errorIqob = err.message;
      toastStore.show(err.message || 'Gagal melakukan import', 'error');
    } finally {
      loadingImportIqob = false;
      if (fileInputIqob) {
        fileInputIqob.value = '';
      }
    }
  }

  function startIqobEdit(p) {
    iqobEditingId = p.id;
    iqobEditNama = p.nama;
    iqobEditPoin = p.poin;
    iqobEditKeterangan = p.keterangan || '';
  }

  function cancelIqobEdit() {
    iqobEditingId = null;
    iqobEditLoading = false;
  }

  async function simpanIqobEdit(p) {
    iqobEditLoading = true;
    try {
      const res = await fetch(`${apiUrl}/api/guru/iqob/jenis/${p.id}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nama: iqobEditNama.trim(),
          poin: Number(iqobEditPoin) || 0,
          keterangan: iqobEditKeterangan.trim(),
          aktif: p.aktif
        })
      });
      if (!res.ok) throw new Error('Gagal mengupdate iqob');
      await loadIqob();
      cancelIqobEdit();
      toastStore.show('Jenis Iqob berhasil diupdate', 'success');
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      iqobEditLoading = false;
    }
  }

  async function toggleIqobAktif(p) {
    try {
      const res = await fetch(`${apiUrl}/api/guru/iqob/jenis/${p.id}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nama: p.nama,
          poin: p.poin,
          keterangan: p.keterangan,
          aktif: !p.aktif
        })
      });
      if (!res.ok) throw new Error('Gagal mengubah status');
      await loadIqob();
      toastStore.show('Status iqob berhasil diubah', 'success');
    } catch (err) {
      toastStore.show(err.message, 'error');
    }
  }

  async function hapusIqob(id) {
    if (!(await modalStore.show({ message: 'Yakin ingin menghapus iqob ini?', variant: 'danger', confirmText: 'Ya, Hapus' }))) return;
    iqobDeletingId = id;
    try {
      const res = await fetch(`${apiUrl}/api/guru/iqob/jenis/${id}`, {
        method: 'DELETE',
        credentials: 'include'
      });
      if (!res.ok) throw new Error('Gagal menghapus iqob');
      await loadIqob();
      toastStore.show('Iqob berhasil dihapus', 'success');
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      iqobDeletingId = null;
    }
  }

  async function hapusPelanggaran(id) {
    if (!(await modalStore.show({ message: 'Hapus jenis pelanggaran ini?', variant: 'danger', confirmText: 'Ya, Hapus' }))) return;
    pelanggaranDeletingId = id;
    try {
      const res = await fetch(`${apiUrl}/api/guru/pelanggaran/jenis/${id}`, {
        method: 'DELETE',
        credentials: 'include'
      });
      if (!res.ok) throw new Error('Gagal menghapus');
      await loadPelanggaran();
      toastStore.show('Jenis pelanggaran dihapus.', 'success');
    } catch (err) {
      toastStore.show(err.message, 'error');
    } finally {
      pelanggaranDeletingId = null;
    }
  }
</script>

<svelte:window
  onkeydown={(e) => {
    if (e.key === 'Escape' && showConfirmChangeModal) showConfirmChangeModal = false;
  }}
/>

<svelte:head>
  <title>Konfigurasi Penilaian & Rapor - SIAKAD</title>
</svelte:head>

<div class="page-container">
  <!-- Pilih Sekolah via Layout -->
  {#if !selectedSekolah}
    <div class="empty-state">
      <Icon name="grid" size={48} />
      <h3>Pilih Jenjang Sekolah</h3>
      <p>Silakan pilih jenjang sekolah terlebih dahulu untuk mengatur konfigurasi.</p>
      <button type="button" class="btn-primary" onclick={() => (guruState.showJenjangModal = true)}>
        Pilih Jenjang Sekarang
      </button>
    </div>
  {:else if aksesLoaded && !hasKonfigurasiAccess}
    <div class="empty-state">
      <Icon name="shield" size={48} />
      <h3>Akses Konfigurasi Terbatas</h3>
      <p>
        Akun Anda tidak memiliki izin pengelolaan konfigurasi untuk jenjang
        <strong>{selectedSekolah.nama_sekolah}</strong>. Silakan pilih jenjang yang menjadi tugas
        Anda.
      </p>
      <button type="button" class="btn-primary" onclick={() => (guruState.showJenjangModal = true)}>
        Pilih Jenjang Lain
      </button>
    </div>
  {:else}
    <div class="page-header">
      <div>
        <h1 class="page-title">Konfigurasi Penilaian & Rapor</h1>
        <p class="page-subtitle">
          Jenjang aktif: <strong>{selectedSekolah.nama_sekolah}</strong>
          {#if selectedSekolah.jenjang}
            <span class="badge-jenjang">{selectedSekolah.jenjang}</span>
          {/if}
        </p>
      </div>
    </div>

    <!-- Tabs -->
    <div class="tabs-header" role="tablist" aria-label="Kategori konfigurasi">
      {#if hasTahfiz}
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'tahfiz'}
          class="tab-link"
          class:active={activeTab === 'tahfiz'}
          onclick={() => (activeTab = 'tahfiz')}
        >
          <div class="icon-wrapper"><Icon name="bookOpen" size={18} /></div>
          <span>Tahfiz &amp; Tasmi'</span>
        </button>
      {/if}
      {#if hasTahsin}
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'tahsin'}
          class="tab-link"
          class:active={activeTab === 'tahsin'}
          onclick={() => (activeTab = 'tahsin')}
        >
          <div class="icon-wrapper"><Icon name="bookmark" size={18} /></div>
          <span>Indikator Tahsin</span>
        </button>
      {/if}
      {#if hasDiniyah}
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'diniyah'}
          class="tab-link"
          class:active={activeTab === 'diniyah'}
          onclick={() => (activeTab = 'diniyah')}
        >
          <div class="icon-wrapper"><Icon name="book" size={18} /></div>
          <span>Mapel Diniyah</span>
        </button>
      {/if}
      {#if hasKeseharian}
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'keseharian'}
          class="tab-link"
          class:active={activeTab === 'keseharian'}
          onclick={() => (activeTab = 'keseharian')}
        >
          <div class="icon-wrapper"><Icon name="smile" size={18} /></div>
          <span>Keseharian</span>
        </button>
      {/if}
      {#if hasTahfiz || hasTahsin || hasDiniyah || hasKeseharian}
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'kop_logo'}
          class="tab-link"
          class:active={activeTab === 'kop_logo'}
          onclick={() => (activeTab = 'kop_logo')}
        >
          <div class="icon-wrapper"><Icon name="image" size={18} /></div>
          <span>Kop & Logo Rapor</span>
        </button>
      {/if}
    </div>

    {#if !hasTahfiz && !hasTahsin && !hasDiniyah && !hasKeseharian}
      <div class="empty-state">
        <Icon name="slash" size={48} />
        <h3>Tidak Ada Program Khusus</h3>
        <p>
          Sekolah ini tidak memiliki pengaturan program Tahfiz, Diniyah, ataupun Keseharian. Silakan
          aktifkan melalui Pengaturan Institusi jika diperlukan.
        </p>
      </div>
    {:else}
      {#if activeTab === 'tahfiz' && hasTahfiz}
        <!-- ======= TAB TAHFIZ ======= -->
        <!-- Info Ringkas Indikator & Skala Aktif (Read-Only, Dikelola Admin) -->
        {#if !loadingKonfigurasi}
          <div class="readonly-alquran-card">
            <div class="readonly-alquran-head">
              <div>
                <div class="readonly-title">
                  <Icon name="sliders" size={16} />
                  <span>Indikator &amp; Skala Penilaian Aktif ({selectedSekolah?.nama_sekolah || ''})</span>
                </div>
                <p class="readonly-desc">
                  Mengatur skala penilaian Tahfiz, Ujian Lulus Sekolah, dan Tasmi' per surah (total maks {totalSkorMaksPerMateri} poin, dinormalisasi ke 0–100).
                  Sambung Ayat: <strong>{aktifSambungAyat ? 'Aktif (0–100/Juz)' : 'Nonaktif'}</strong> • Skala Tahsin: <strong>{tahsinSkorMin}–{tahsinSkorMaks}</strong>.
                </p>
              </div>
              {#if auth.role === 'admin'}
                <a href="/admin/konfigurasi-alquran?sekolah_id={selectedSekolah.id}{activeKonfigTaId ? `&tahun_ajaran_id=${activeKonfigTaId}` : ''}{activeKonfigSemId ? `&semester_id=${activeKonfigSemId}` : ''}" class="btn-admin-edit-link">
                  <Icon name="settings" size={14} />
                  Kelola di Admin
                </a>
              {:else}
                <span class="readonly-lock-tag">Dikelola Admin</span>
              {/if}
            </div>
            {#if !alquranYearConfigured && indikatorTahfizList.length === 0}
              <div class="alert-error" style="margin-top: 0.75rem; background: #fffbeb; border-color: #f59e0b; color: #92400e;">
                Periode ini belum memiliki konfigurasi indikator Al-Qur'an (tidak diwarisi otomatis). Silakan Admin menyalin konfigurasi dari periode sebelumnya atau memilih template standar di menu <strong>Konfigurasi Al-Qur'an (Admin)</strong>.
              </div>
            {/if}
            {#if indikatorTahfizList.length > 0}
              <div class="readonly-indikator-pills">
                {#each indikatorTahfizList.filter((i) => i.aktif) as ind (ind.id)}
                  {@const pct = Number(ind.bobot_persen || 0) > 0 ? Number(ind.bobot_persen) : (totalSkorMaksPerMateri > 0 ? Math.round((ind.skor_maks / totalSkorMaksPerMateri) * 100) : 0)}
                  <span class="ind-pill">
                    <strong>{ind.nama}</strong>
                    <span class="ind-pill-meta">{ind.skor_min}–{ind.skor_maks} ({pct.toFixed(1)}%)</span>
                  </span>
                {/each}
              </div>
            {/if}
          </div>
        {/if}

        <!-- Sub-tabs for Tahfiz -->
        <div class="card-tabs">
          <button
            type="button"
            class="card-tab-btn"
            class:active={tahfizActiveTab === 'kelulusan'}
            onclick={() => (tahfizActiveTab = 'kelulusan')}
          >
            Target Ujian Lulus Sekolah
          </button>
          <button
            type="button"
            class="card-tab-btn"
            class:active={tahfizActiveTab === 'kriteria'}
            onclick={() => (tahfizActiveTab = 'kriteria')}
          >
            Predikat Nilai Rapor
          </button>
          <button
            type="button"
            class="card-tab-btn"
            class:active={tahfizActiveTab === 'materi'}
            onclick={() => (tahfizActiveTab = 'materi')}
          >
            Daftar Surah (30 Juz)
          </button>
        </div>

        {#if tahfizActiveTab === 'kelulusan'}
          <section class="kelulusan-settings">
            <!-- Header -->
            <div class="settings-header">
              <div>
                <h2 class="settings-title">Target Ujian Lulus Sekolah</h2>
                <p class="settings-subtitle">
                  Khusus Ujian Lulus Sekolah jenjang {selectedSekolah?.nama_sekolah || selectedSekolah?.nama || ''}. Pilih Juz dan tingkat kelas peserta; Ujian Tahfiz &amp; Tasmi' semester tetap dipilih per santri saat input nilai.
                </p>
              </div>
            </div>

            {#if konfigurasiError}
              <div class="alert-error">{konfigurasiError}</div>
            {/if}
            {#if konfigurasiSuccess}
              <div class="alert-success">{konfigurasiSuccess}</div>
            {/if}

            <!-- 30 Juz Grid -->
            <div class="juz-selector-block">
              <div class="juz-selector-header">
                <div>
                  <h3 class="juz-selector-title">Pilih Juz Ujian Lulus Sekolah (Juz 1 s.d 30)</h3>
                  <p class="juz-selector-subtitle">Klik kotak Juz untuk memilih atau membatalkan pilihan</p>
                </div>
                <div class="juz-selector-count">
                  <span>Terpilih: <strong>{selectedJuzKelulusan.length} / 30 Juz</strong> ({computedPembagi} Surah)</span>
                  {#if totalSiswaKelulusan > 0}
                    <span class="status-badge badge-warning" title="Sudah ada data nilai ujian lulus sekolah santri">
                      <Icon name="alertTriangle" size={13} />
                      {totalSiswaKelulusan} Santri Terdata
                    </span>
                  {/if}
                </div>
              </div>

              <div class="juz-grid">
                {#each Array.from({ length: 30 }, (_, i) => i + 1) as juzNum (juzNum)}
                  {@const isSelected = selectedJuzKelulusan.includes(juzNum)}
                  {@const surahCount = materiList.filter(m => m.juz === juzNum && m.aktif).length}
                  <button
                    type="button"
                    class="juz-card"
                    class:juz-card-selected={isSelected}
                    onclick={() => toggleJuzKelulusan(juzNum)}
                    aria-pressed={isSelected}
                  >
                    <div class="juz-card-top">
                      <span class="juz-num">Juz {juzNum}</span>
                      <div class="juz-check" class:juz-check-active={isSelected}>
                        {#if isSelected}
                          <Icon name="check" size={13} />
                        {/if}
                      </div>
                    </div>
                    <div class="juz-card-surah">
                      {surahCount > 0 ? `${surahCount} Surah` : '0 Surah'}
                    </div>
                  </button>
                {/each}
              </div>
            </div>

            <!-- Tingkat Kelas Kelulusan -->
            <div class="settings-class-block">
              <div class="settings-class-header">
                <div class="settings-class-label">Tingkat kelas yang mengikuti ujian kelulusan</div>
              </div>
              {#if kelasKelulusanOptions.length === 0}
                <div class="settings-note">
                  Belum ada kelas yang bisa dipilih untuk sekolah ini.
                </div>
              {:else}
                <div class="level-options">
                  {#each kelasKelulusanOptions as option (option.level)}
                    <label class="level-option">
                      <input
                        type="checkbox"
                        checked={selectedTingkatKelulusan.includes(option.level)}
                        onchange={() => toggleTingkatKelulusan(option.level)}
                        disabled={loadingKonfigurasi || konfigurasiSaving}
                      />
                      <span>{option.label}</span>
                    </label>
                  {/each}
                </div>
              {/if}
            </div>

            <div class="settings-save-footer">
              <p class="settings-note">
                Perubahan target kelulusan mengunci standar ujian bagi seluruh guru penguji.
              </p>
              <button
                type="button"
                class="btn-primary"
                onclick={() => simpanKonfigurasiNilaiTahfiz(false)}
                disabled={loadingKonfigurasi || konfigurasiSaving}
              >
                <Icon name="save" size={16} />
                <span>{konfigurasiSaving ? 'Menyimpan...' : 'Simpan Konfigurasi'}</span>
              </button>
            </div>
          </section>
        {/if}

        {#if tahfizActiveTab === 'materi'}
          <p class="settings-subtitle" style="margin-bottom: 0.75rem;">
            Status Aktif/Nonaktif menentukan surah yang diikutsertakan dalam perhitungan Ujian Tahfiz, Ujian Tasmi', maupun Ujian Lulus Sekolah.
          </p>
          <!-- Toolbar -->
          <div class="toolbar" style="flex-wrap: wrap; gap: 10px;">
            <div style="display: flex; gap: 8px; flex: 1; min-width: 280px; align-items: center;">
              <input
                type="text"
                placeholder="Cari nama surah..."
                bind:value={surahSearch}
                class="input"
                style="max-width: 250px;"
              />
              <select bind:value={surahJuzFilter} class="input" style="max-width: 160px;">
                <option value={0}>Semua Juz (1-30)</option>
                {#each Array.from({ length: 30 }, (_, i) => i + 1) as j (j)}
                  <option value={j}>Juz {j}</option>
                {/each}
              </select>
            </div>
            <span class="materi-count">
              {filteredMateriList.length} surah ditampilkan ({materiList.length} total, {materiList.filter((m) => m.aktif).length} aktif)
            </span>
          </div>

          <!-- Tabel materi -->
          {#if errorMateri}
            <div class="alert-error">{errorMateri}</div>
          {/if}
          {#if loadingMateri}
            <div class="card-loading">Memuat daftar surah...</div>
          {:else if filteredMateriList.length === 0}
            <div class="empty-state">
              <Icon name="list" size={48} />
              <h3>Tidak ada surah ditemukan</h3>
              <p>Coba ubah kata kunci pencarian atau filter juz.</p>
            </div>
          {:else}
            <div class="table-wrapper">
              <table class="materi-table">
                <thead>
                  <tr>
                    <th class="col-urutan">Urutan</th>
                    <th class="col-nama">Nama Surah</th>
                    <th class="col-juz">Juz</th>
                    <th class="col-status">Status Target</th>
                    <th class="col-status">Status Aktif</th>
                  </tr>
                </thead>
                <tbody>
                  {#each filteredMateriList as materi (materi.id)}
                    {@const isTargetKelulusan = savedJuzKelulusanList.includes(materi.juz)}
                    <tr class:row-nonaktif={!materi.aktif}>
                      <td class="text-center text-muted">{materi.urutan || '—'}</td>
                      <td class="nama-cell">
                        <span class:text-muted={!materi.aktif} class="font-medium">{materi.nama_materi}</span>
                      </td>
                      <td class="text-center">
                        <span class="badge-juz">{materi.juz > 0 ? `Juz ${materi.juz}` : '—'}</span>
                      </td>
                      <td class="text-center">
                        {#if isTargetKelulusan}
                          <span class="status-badge badge-success">Target Lulus Sekolah</span>
                        {:else}
                          <span class="status-badge badge-neutral">Ujian Semester</span>
                        {/if}
                      </td>
                      <td class="text-center">
                        <button
                          type="button"
                          class="toggle-btn"
                          class:aktif={materi.aktif}
                          class:nonaktif={!materi.aktif}
                          onclick={() => toggleAktif(materi)}
                          title={materi.aktif ? 'Klik untuk nonaktifkan' : 'Klik untuk aktifkan'}
                        >
                          {materi.aktif ? 'Aktif' : 'Nonaktif'}
                        </button>
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        {/if}

        {#if showConfirmChangeModal}
          <div
            class="modal-backdrop"
            role="presentation"
            onclick={(e) => {
              if (e.target === e.currentTarget) showConfirmChangeModal = false;
            }}
          ></div>
          <div class="modal" role="dialog" aria-modal="true" tabindex="-1">
            <div class="modal-header">
              <div style="display: flex; align-items: center; gap: 8px;">
                <span style="color: #f59e0b;"><Icon name="alertTriangle" size={20} /></span>
                <h3>Peringatan Perubahan Target</h3>
              </div>
              <button
                type="button"
                class="btn-close"
                aria-label="Tutup modal"
                onclick={() => (showConfirmChangeModal = false)}
              >
                ×
              </button>
            </div>
            <div class="modal-body">
              <p style="margin: 0 0 10px; font-size: 0.95rem; color: #1e293b;">
                Terdapat <strong>{totalSiswaKelulusan} santri</strong> yang sudah memiliki data nilai ujian kelulusan dengan konfigurasi sebelumnya (<strong>Juz {originalJuzKelulusan}</strong>).
              </p>
              <p style="margin: 0 0 10px; font-size: 0.9rem; color: #475569;">
                Anda akan mengubah target kelulusan menjadi: <strong>Juz {selectedJuzKelulusan.join(', ')}</strong> (Total <strong>{computedPembagi} surah</strong>).
              </p>
              <div style="background: #fffbeb; border: 1px solid #fef3c7; border-radius: 8px; padding: 10px; color: #b45309; font-size: 0.85rem; line-height: 1.4;">
                ⚠️ Mengubah konfigurasi ini akan mengubah pembagi rata-rata nilai santri tersebut saat rapor digenerate.
              </div>
            </div>
            <div class="modal-footer">
              <button type="button" class="btn-secondary" onclick={() => (showConfirmChangeModal = false)}>
                Batal
              </button>
              <button
                type="button"
                class="btn-primary"
                style="background: #e11d48; border-color: #e11d48;"
                onclick={() => simpanKonfigurasiNilaiTahfiz(true)}
                disabled={konfigurasiSaving}
              >
                {konfigurasiSaving ? 'Menyimpan...' : 'Tetap Simpan Perubahan'}
              </button>
            </div>
          </div>
        {/if}

        {#if tahfizActiveTab === 'kriteria'}
          <section class="kelulusan-settings">
            <div class="settings-header">
              <div>
                <h2 class="settings-title">Predikat Nilai Rapor</h2>
                <p class="settings-subtitle">Berlaku untuk Rapor Ujian Tahfiz, Ujian Tasmi', dan Ujian Lulus Sekolah (Rapor Tahsin tidak memakai tabel predikat ini).</p>
              </div>
            </div>

            {#if konfigurasiError}
              <div class="alert-error">{konfigurasiError}</div>
            {/if}
            {#if konfigurasiSuccess}
              <div class="alert-success">{konfigurasiSuccess}</div>
            {/if}

            <div class="settings-kriteria-block" style="margin-top: 1rem;">
              <div class="settings-kriteria-header">
                <div class="settings-class-label">Kriteria Penilaian (Skala 100)</div>
                <button
                  type="button"
                  class="btn-secondary btn-sm"
                  onclick={tambahKriteria}
                  disabled={loadingKonfigurasi || konfigurasiSaving}
                >
                  <Icon name="plus" size={14} /> Tambah
                </button>
              </div>

              <div class="kriteria-list">
                {#each kriteriaPenilaian as kriteria, index (index)}
                  <div class="kriteria-row">
                    <div class="form-group">
                      <label for="tahfiz-min-{index}">Batas Bawah</label>
                      <input
                        id="tahfiz-min-{index}"
                        type="number"
                        class="input"
                        bind:value={kriteria.min}
                        min="0"
                        max="100"
                      />
                    </div>
                    <div class="form-group">
                      <label for="tahfiz-max-{index}">Batas Atas</label>
                      <input
                        id="tahfiz-max-{index}"
                        type="number"
                        class="input"
                        bind:value={kriteria.max}
                        min="0"
                        max="100"
                      />
                    </div>
                    <div class="form-group kriteria-arab">
                      <label for="tahfiz-arab-{index}">Predikat Arab</label>
                      <input
                        id="tahfiz-arab-{index}"
                        type="text"
                        class="input"
                        bind:value={kriteria.arab}
                        placeholder="مُمْتَاز"
                        dir="rtl"
                      />
                    </div>
                    <div class="form-group kriteria-indo">
                      <label for="tahfiz-indo-{index}">Predikat Indonesia</label>
                      <input
                        id="tahfiz-indo-{index}"
                        type="text"
                        class="input"
                        bind:value={kriteria.indo}
                        placeholder="Istimewa"
                      />
                    </div>
                    <button
                      type="button"
                      class="btn-icon btn-icon-danger kriteria-hapus"
                      onclick={() => hapusKriteria(index)}
                      title="Hapus Kriteria"
                    >
                      <Icon name="trash" size={16} />
                    </button>
                  </div>
                {/each}
                {#if kriteriaPenilaian.length === 0}
                  <div class="settings-note">
                    Belum ada kriteria penilaian. Klik Tambah untuk membuat.
                  </div>
                {/if}
              </div>
            </div>

            <div style="margin-top: 1.5rem; display: flex; justify-content: flex-end;">
              <button
                type="button"
                class="btn-primary"
                onclick={simpanKriteriaTahfiz}
                disabled={loadingKonfigurasi || konfigurasiSaving}
              >
                <Icon name="save" size={16} />
                <span>{konfigurasiSaving ? 'Menyimpan...' : 'Simpan Kriteria'}</span>
              </button>
            </div>
          </section>
        {/if}
        <!-- ======= END TAB TAHFIZ ======= -->
      {:else if activeTab === 'tahsin' && hasTahsin}
        <TahsinTab sekolahId={selectedSekolah.id} tahunAjaranId={activeKonfigTaId} semesterId={activeKonfigSemId} {tahsinSkorMin} {tahsinSkorMaks} isAdmin={auth.role === 'admin'} />
      {:else if activeTab === 'diniyah' && hasDiniyah}
        <!-- ======= TAB DINIYAH ======= -->
        <div class="card-tabs">
          <button
            type="button"
            class="card-tab-btn"
            class:active={diniyahActiveTab === 'mapel'}
            onclick={() => (diniyahActiveTab = 'mapel')}
          >
            Daftar Mapel
          </button>
          <button
            type="button"
            class="card-tab-btn"
            class:active={diniyahActiveTab === 'kriteria'}
            onclick={() => (diniyahActiveTab = 'kriteria')}
          >
            Kriteria Penilaian
          </button>
        </div>

        {#if diniyahActiveTab === 'mapel'}
          <div class="toolbar">
            <span class="materi-count">
              {diniyahList.length} mapel terdaftar ({diniyahList.filter((m) => m.aktif).length} aktif)
            </span>
            <button type="button" class="btn-primary" onclick={() => (showDiniyahForm = !showDiniyahForm)}>
              <Icon name="plus" size={16} />
              Tambah Mapel
            </button>
          </div>

          {#if showDiniyahForm}
            <div class="form-card">
              <h3 class="form-title">Tambah Mapel Diniyah Baru</h3>
              {#if diniyahFormError}
                <div class="alert-error">{diniyahFormError}</div>
              {/if}
              <div class="form-row">
                <div class="form-group form-group-wide">
                  <label for="diniyah-nama"
                    >Nama Mapel (Latin) <span class="required">*</span></label
                  >
                  <input
                    id="diniyah-nama"
                    type="text"
                    placeholder="contoh: KHUDZ AQIDATAKA"
                    bind:value={diniyahFormNama}
                    class="input"
                  />
                </div>
                <div class="form-group form-group-wide">
                  <div
                    style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.4rem;"
                  >
                    <label for="diniyah-arab" style="margin-bottom: 0;">Nama Mapel (Arab)</label>
                    <button
                      type="button"
                      class="btn-secondary btn-sm"
                      style="padding: 0.2rem 0.5rem; font-size: 0.75rem;"
                      onclick={translateDiniyahForm}
                      disabled={isTranslatingDiniyahForm || !diniyahFormNama.trim()}
                      title="Terjemahkan otomatis dari Latin"
                    >
                      <Icon name="refreshCw" size={12} />
                      {isTranslatingDiniyahForm ? 'Menerjemahkan...' : 'Translate'}
                    </button>
                  </div>
                  <input
                    id="diniyah-arab"
                    type="text"
                    placeholder="contoh: خذ عقيدتك"
                    bind:value={diniyahFormNamaArab}
                    class="input input-arab"
                    dir="rtl"
                  />
                </div>
              </div>
              <div class="form-row">
                <div class="form-group">
                  <label for="diniyah-kategori">Kategori</label>
                  <select id="diniyah-kategori" bind:value={diniyahFormKategori} class="input">
                    <option value="tes_tulis">Tes Tulis</option>
                    <option value="tes_lisan">Tes Lisan</option>
                  </select>
                </div>
                <div class="form-group">
                  <label for="diniyah-urutan">Urutan</label>
                  <input
                    id="diniyah-urutan"
                    type="number"
                    min="1"
                    placeholder="Otomatis"
                    bind:value={diniyahFormUrutan}
                    class="input"
                  />
                </div>
              </div>
              <div class="form-actions">
                <button
                  class="btn-secondary"
                  onclick={batalDiniyahForm}
                  disabled={diniyahFormLoading}>Batal</button
                >
                <button class="btn-primary" onclick={tambahDiniyah} disabled={diniyahFormLoading}>
                  {diniyahFormLoading ? 'Menyimpan...' : 'Simpan Mapel'}
                </button>
              </div>
            </div>
          {/if}

          {#if errorDiniyah}
            <div class="alert-error">{errorDiniyah}</div>
          {/if}

          {#if loadingDiniyah}
            <div class="card-loading">Memuat daftar mapel diniyah...</div>
          {:else if diniyahList.length === 0}
            <div class="empty-state">
              <Icon name="book" size={48} />
              <h3>Belum ada mapel diniyah</h3>
              <p>Tambahkan mapel diniyah agar guru dapat mulai menginput nilai.</p>
              <button class="btn-primary" onclick={() => (showDiniyahForm = true)}>
                <Icon name="plus" size={16} /> Tambah Mapel Pertama
              </button>
            </div>
          {:else}
            <div class="table-wrapper">
              <table class="materi-table">
                <thead>
                  <tr>
                    <th class="col-urutan">Urutan</th>
                    <th class="col-nama">Nama Mapel</th>
                    <th class="col-nama">Nama Arab</th>
                    <th class="col-juz">Kategori</th>
                    <th class="col-status">Status</th>
                    <th class="col-aksi">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {#each diniyahList as mapel (mapel.id)}
                    <tr class:row-nonaktif={!mapel.aktif}>
                      {#if diniyahEditingId === mapel.id}
                        <td
                          ><input
                            type="number"
                            min="1"
                            bind:value={diniyahEditUrutan}
                            class="input-inline"
                            placeholder="—"
                          /></td
                        >
                        <td
                          ><input
                            type="text"
                            bind:value={diniyahEditNama}
                            class="input-inline input-wide"
                            placeholder="Nama mapel"
                          /></td
                        >
                        <td
                          ><input
                            type="text"
                            bind:value={diniyahEditNamaArab}
                            class="input-inline input-wide input-arab"
                            dir="rtl"
                            placeholder="Nama arab"
                          /></td
                        >
                        <td>
                          <select bind:value={diniyahEditKategori} class="input-inline">
                            <option value="tes_tulis">Tes Tulis</option>
                            <option value="tes_lisan">Tes Lisan</option>
                          </select>
                        </td>
                        <td>—</td>
                        <td class="aksi-cell">
                          <button
                            class="btn-save"
                            onclick={() => simpanDiniyahEdit(mapel)}
                            disabled={diniyahEditLoading}
                            >{diniyahEditLoading ? '...' : 'Simpan'}</button
                          >
                          <button class="btn-cancel" onclick={cancelDiniyahEdit}>Batal</button>
                        </td>
                      {:else}
                        <td class="text-center text-muted">{mapel.urutan || '—'}</td>
                        <td class="nama-cell"
                          ><span class:text-muted={!mapel.aktif}>{mapel.nama_mapel}</span></td
                        >
                        <td class="nama-cell arab-cell" dir="rtl"
                          ><span class:text-muted={!mapel.aktif}
                            >{mapel.nama_mapel_arab || '—'}</span
                          ></td
                        >
                        <td class="text-center"
                          >{mapel.kategori === 'tes_lisan' ? 'Tes Lisan' : 'Tes Tulis'}</td
                        >
                        <td class="text-center">
                          <button
                            class="toggle-btn"
                            class:aktif={mapel.aktif}
                            class:nonaktif={!mapel.aktif}
                            onclick={() => toggleDiniyahAktif(mapel)}
                            title={mapel.aktif ? 'Klik untuk nonaktifkan' : 'Klik untuk aktifkan'}
                          >
                            {mapel.aktif ? 'Aktif' : 'Nonaktif'}
                          </button>
                        </td>
                        <td class="aksi-cell">
                          <button
                            class="btn-icon"
                            title="Edit"
                            onclick={() => startDiniyahEdit(mapel)}
                            ><Icon name="edit2" size={15} /></button
                          >
                          <button
                            class="btn-icon btn-icon-danger"
                            title="Hapus"
                            onclick={() => hapusDiniyah(mapel.id)}
                            disabled={diniyahDeletingId === mapel.id}
                            ><Icon name="trash" size={15} /></button
                          >
                        </td>
                      {/if}
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        {/if}

        {#if diniyahActiveTab === 'kriteria'}
          <section class="kelulusan-settings">
            <div class="settings-header">
              <div>
                <h2 class="settings-title">Kriteria Penilaian Diniyah</h2>
                <p class="settings-subtitle">Atur batas predikat (Misal: 90 - 100 = Mumtaz)</p>
              </div>
            </div>

            {#if diniyahKonfigurasiError}
              <div class="alert-error">{diniyahKonfigurasiError}</div>
            {/if}
            {#if diniyahKonfigurasiSuccess}
              <div class="alert-success">{diniyahKonfigurasiSuccess}</div>
            {/if}

            <div class="settings-kriteria-block" style="margin-top: 1rem;">
              <div class="settings-kriteria-header">
                <div class="settings-class-label">Kriteria Penilaian (Skala 100)</div>
                <button
                  type="button"
                  class="btn-secondary btn-sm"
                  onclick={tambahKriteriaDiniyah}
                  disabled={diniyahKonfigurasiLoading || diniyahKonfigurasiSaving}
                >
                  <Icon name="plus" size={14} /> Tambah Kriteria
                </button>
              </div>

              {#if diniyahKriteriaPenilaian.length === 0}
                <div class="settings-note">Belum ada kriteria penilaian yang dikonfigurasi.</div>
              {:else}
                <div class="kriteria-list">
                  <div class="kriteria-header-row">
                    <div>Batas Minimal</div>
                    <div>Batas Maksimal</div>
                    <div>Predikat (Arab)</div>
                    <div>Predikat (Indonesia)</div>
                    <div>Aksi</div>
                  </div>
                  {#each diniyahKriteriaPenilaian as k, i (i)}
                    <div class="kriteria-row kriteria-grid-row">
                      <div class="form-group">
                        <label for="diniyah-min-{i}" class="mobile-kriteria-label">Batas Minimal</label>
                        <input
                          id="diniyah-min-{i}"
                          type="number"
                          min="0"
                          max="100"
                          class="form-input"
                          bind:value={k.min}
                          disabled={diniyahKonfigurasiLoading || diniyahKonfigurasiSaving}
                        />
                      </div>
                      <div class="form-group">
                        <label for="diniyah-max-{i}" class="mobile-kriteria-label">Batas Maksimal</label>
                        <input
                          id="diniyah-max-{i}"
                          type="number"
                          min="0"
                          max="100"
                          class="form-input"
                          bind:value={k.max}
                          disabled={diniyahKonfigurasiLoading || diniyahKonfigurasiSaving}
                        />
                      </div>
                      <div class="form-group">
                        <label for="diniyah-arab-{i}" class="mobile-kriteria-label">Predikat (Arab)</label>
                        <input
                          id="diniyah-arab-{i}"
                          type="text"
                          class="form-input arabic-text"
                          dir="rtl"
                          placeholder="مُمْتَاز"
                          bind:value={k.arab}
                          disabled={diniyahKonfigurasiLoading || diniyahKonfigurasiSaving}
                        />
                      </div>
                      <div class="form-group">
                        <label for="diniyah-indo-{i}" class="mobile-kriteria-label">Predikat (Indonesia)</label>
                        <input
                          id="diniyah-indo-{i}"
                          type="text"
                          class="form-input"
                          placeholder="Istimewa"
                          bind:value={k.indo}
                          disabled={diniyahKonfigurasiLoading || diniyahKonfigurasiSaving}
                        />
                      </div>
                      <button
                        type="button"
                        class="btn-icon btn-icon-danger kriteria-hapus"
                        onclick={() => hapusKriteriaDiniyah(i)}
                        title="Hapus kriteria ini"
                        disabled={diniyahKonfigurasiLoading || diniyahKonfigurasiSaving}
                      >
                        <Icon name="trash" size={15} />
                      </button>
                    </div>
                  {/each}
                </div>
              {/if}

              <div style="margin-top: 1.5rem; display: flex; justify-content: flex-end;">
                <button
                  type="button"
                  class="btn-primary"
                  onclick={simpanKonfigurasiNilaiDiniyah}
                  disabled={diniyahKonfigurasiLoading || diniyahKonfigurasiSaving}
                >
                  <Icon name="save" size={16} />
                  {diniyahKonfigurasiSaving ? 'Menyimpan...' : 'Simpan Kriteria'}
                </button>
              </div>
            </div>
          </section>
        {/if}
        <!-- ======= END TAB DINIYAH ======= -->
      {:else if activeTab === 'keseharian' && hasKeseharian}
        <div class="card-tabs">
          <button
            type="button"
            class="card-tab-btn"
            class:active={activeSubTab === 'keseharian'}
            onclick={() => (activeSubTab = 'keseharian')}
          >
            Indikator Keseharian
          </button>
          <button
            type="button"
            class="card-tab-btn"
            class:active={activeSubTab === 'pelanggaran'}
            onclick={() => (activeSubTab = 'pelanggaran')}
          >
            Pelanggaran
          </button>
          <button
            type="button"
            class="card-tab-btn"
            class:active={activeSubTab === 'iqob'}
            onclick={() => (activeSubTab = 'iqob')}
          >
            Iqob
          </button>
          <button
            type="button"
            class="card-tab-btn"
            class:active={activeSubTab === 'kriteria'}
            onclick={() => (activeSubTab = 'kriteria')}
          >
            Kriteria Penilaian
          </button>
        </div>

        {#if activeSubTab === 'keseharian'}
          <!-- ======= TAB KESEHARIAN ======= -->
          <div class="toolbar">
            <span class="materi-count">
              {indikators.length} indikator ({indikators.filter((m) => m.aktif).length} aktif)
            </span>
            <div class="toolbar-actions" style="display: flex; gap: 8px;">
              <button type="button" class="btn-secondary" onclick={handleDownloadTemplateKeseharian}>
                <Icon name="download" size={16} />
                Template
              </button>
              <button
                type="button"
                class="btn-secondary"
                onclick={() => fileInputKeseharian.click()}
                disabled={loadingImportKeseharian}
              >
                <Icon name="import" size={16} />
                {loadingImportKeseharian ? 'Mengimport...' : 'Import'}
              </button>
              <input
                type="file"
                accept=".xlsx"
                bind:this={fileInputKeseharian}
                onchange={handleImportKeseharian}
                style="display: none;"
              />
              <button
                type="button"
                class="btn-primary"
                onclick={() => (showKeseharianForm = !showKeseharianForm)}
              >
                <Icon name="plus" size={16} /> Tambah Indikator
              </button>
            </div>
          </div>

          {#if showKeseharianForm}
            <div class="materi-form">
              <div class="form-grid" style="grid-template-columns: 2fr 1fr;">
                <div class="form-group">
                  <label for="kes-nama">Nama Indikator Keseharian</label>
                  <input
                    id="kes-nama"
                    type="text"
                    placeholder="Contoh: Shalat Dhuha, Piket Asrama, dsb"
                    bind:value={keseharianFormNama}
                    class="input"
                  />
                </div>
                <div class="form-group">
                  <label for="kes-poin">Poin Pengurang</label>
                  <input
                    id="kes-poin"
                    type="number"
                    min="0.5"
                    step="0.5"
                    bind:value={keseharianFormNilaiPengurang}
                    class="input"
                  />
                </div>
              </div>
              <div class="form-actions">
                <button
                  type="button"
                  class="btn-secondary"
                  onclick={batalKeseharianForm}
                  disabled={keseharianFormLoading}>Batal</button
                >
                <button
                  type="button"
                  class="btn-primary"
                  onclick={tambahKeseharian}
                  disabled={keseharianFormLoading || !keseharianFormNama.trim()}
                >
                  {keseharianFormLoading ? 'Menyimpan...' : 'Simpan Indikator'}
                </button>
              </div>
            </div>
          {/if}

          {#if keseharianFormError}
            <div class="alert-error">{keseharianFormError}</div>
          {/if}

          {#if errorKeseharian}
            <div class="alert-error">{errorKeseharian}</div>
          {/if}

          {#if loadingKeseharian}
            <div class="card-loading">Memuat daftar indikator keseharian...</div>
          {:else if indikators.length === 0}
            <div class="empty-state">
              <Icon name="checkCircle" size={48} />
              <h3>Belum ada indikator keseharian</h3>
              <p>
                Tambahkan indikator (misal: Shalat Dhuha, Izin) agar musyrif dapat mengisi rapor
                keseharian siswa.
              </p>
              <button type="button" class="btn-primary" onclick={() => (showKeseharianForm = true)}>
                <Icon name="plus" size={16} /> Tambah Indikator Pertama
              </button>
            </div>
          {:else}
            <div class="table-wrapper">
              <table class="materi-table">
                <thead>
                  <tr>
                    <th style="width: 50px;">No</th>
                    <th class="col-nama">Nama Indikator</th>
                    <th class="col-poin text-center">Poin Pengurang</th>
                    <th class="col-status">Status</th>
                    <th class="col-aksi">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {#each indikators as ind, i (ind.id)}
                    <tr class:row-nonaktif={!ind.aktif}>
                      {#if keseharianEditingId === ind.id}
                        <td class="text-center">{i + 1}</td>
                        <td>
                          <input
                            type="text"
                            bind:value={keseharianEditNama}
                            class="input-inline input-wide"
                            placeholder="Nama indikator"
                          />
                        </td>
                        <td class="text-center">
                          <input
                            type="number"
                            min="0.5"
                            step="0.5"
                            bind:value={keseharianEditNilaiPengurang}
                            class="input-inline"
                          />
                        </td>
                        <td>—</td>
                        <td class="aksi-cell">
                          <button
                            type="button"
                            class="btn-save"
                            onclick={() => simpanKeseharianEdit(ind)}
                            disabled={keseharianEditLoading}
                          >
                            {keseharianEditLoading ? '...' : 'Simpan'}
                          </button>
                          <button type="button" class="btn-cancel" onclick={cancelKeseharianEdit}>Batal</button>
                        </td>
                      {:else}
                        <td class="text-center text-muted">{i + 1}</td>
                        <td class="nama-cell">
                          <span class:text-muted={!ind.aktif}>{ind.nama}</span>
                        </td>
                        <td class="text-center">
                          <span class="badge badge-neutral">-{ind.nilai_pengurang || 1}</span>
                        </td>
                        <td class="text-center">
                          <button
                            type="button"
                            class="toggle-btn"
                            class:aktif={ind.aktif}
                            class:nonaktif={!ind.aktif}
                            onclick={() => toggleKeseharianAktif(ind)}
                            title={ind.aktif ? 'Klik untuk nonaktifkan' : 'Klik untuk aktifkan'}
                          >
                            {ind.aktif ? 'Aktif' : 'Nonaktif'}
                          </button>
                        </td>
                        <td class="aksi-cell">
                          <button
                            type="button"
                            class="btn-icon"
                            title="Edit"
                            onclick={() => startKeseharianEdit(ind)}
                          >
                            <Icon name="edit2" size={15} />
                          </button>
                          <button
                            type="button"
                            class="btn-icon btn-icon-danger"
                            title="Hapus"
                            onclick={() => hapusKeseharian(ind.id)}
                            disabled={keseharianDeletingId === ind.id}
                          >
                            <Icon name="trash" size={15} />
                          </button>
                        </td>
                      {/if}
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
          <!-- ======= END TAB KESEHARIAN ======= -->
        {:else if activeSubTab === 'pelanggaran'}
          <!-- ======= TAB PELANGGARAN ======= -->
          <div class="toolbar">
            <span class="materi-count">
              {pelanggaranList.length} jenis pelanggaran ({pelanggaranList.filter((p) => p.aktif)
                .length} aktif)
            </span>
            <div class="toolbar-actions" style="display: flex; gap: 8px;">
              <button class="btn-secondary" onclick={handleDownloadTemplatePelanggaran}>
                <Icon name="download" size={16} />
                Template
              </button>
              <button
                class="btn-secondary"
                onclick={() => fileInputPelanggaran.click()}
                disabled={loadingImportPelanggaran}
              >
                <Icon name="import" size={16} />
                {loadingImportPelanggaran ? 'Mengimport...' : 'Import'}
              </button>
              <input
                type="file"
                accept=".xlsx"
                bind:this={fileInputPelanggaran}
                onchange={handleImportPelanggaran}
                style="display: none;"
              />
              <button
                class="btn-primary"
                onclick={() => (showPelanggaranForm = !showPelanggaranForm)}
              >
                <Icon name="plus" size={16} /> Tambah Pelanggaran
              </button>
            </div>
          </div>

          {#if showPelanggaranForm}
            <div class="materi-form">
              <div class="form-grid" style="grid-template-columns: 2fr 1fr;">
                <div class="form-group">
                  <label for="plg-nama">Nama Pelanggaran</label>
                  <input
                    id="plg-nama"
                    type="text"
                    placeholder="Contoh: Telat disiplin subuh"
                    bind:value={pelanggaranFormNama}
                    class="input"
                  />
                </div>
                <div class="form-group">
                  <label for="plg-poin">Poin Pelanggaran</label>
                  <input
                    id="plg-poin"
                    type="number"
                    min="0"
                    step="1"
                    bind:value={pelanggaranFormPoin}
                    class="input"
                  />
                </div>
              </div>
              <div class="form-actions">
                <button
                  class="btn-secondary"
                  onclick={() => {
                    showPelanggaranForm = false;
                    pelanggaranFormNama = '';
                    pelanggaranFormPoin = 0;
                    pelanggaranFormError = '';
                  }}
                  disabled={pelanggaranFormLoading}>Batal</button
                >
                <button
                  class="btn-primary"
                  onclick={tambahPelanggaran}
                  disabled={pelanggaranFormLoading || !pelanggaranFormNama.trim()}
                >
                  {pelanggaranFormLoading ? 'Menyimpan...' : 'Simpan'}
                </button>
              </div>
            </div>
          {/if}

          {#if pelanggaranFormError}
            <div class="alert-error">{pelanggaranFormError}</div>
          {/if}
          {#if errorPelanggaran}
            <div class="alert-error">{errorPelanggaran}</div>
          {/if}

          {#if loadingPelanggaran}
            <div class="card-loading">Memuat daftar pelanggaran...</div>
          {:else if pelanggaranList.length === 0}
            <div class="empty-state">
              <Icon name="alertCircle" size={48} />
              <h3>Belum ada jenis pelanggaran</h3>
              <p>Tambahkan jenis pelanggaran dan poinnya untuk bisa digunakan dalam pencatatan.</p>
              <button class="btn-primary" onclick={() => (showPelanggaranForm = true)}>
                <Icon name="plus" size={16} /> Tambah Pelanggaran Pertama
              </button>
            </div>
          {:else}
            <div class="table-wrapper">
              <table class="materi-table">
                <thead>
                  <tr>
                    <th style="width: 50px;">No</th>
                    <th class="col-nama">Nama Pelanggaran</th>
                    <th>Poin</th>
                    <th class="col-status">Status</th>
                    <th class="col-aksi">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {#each pelanggaranList as plg, i (plg.id)}
                    <tr class:row-nonaktif={!plg.aktif}>
                      {#if pelanggaranEditingId === plg.id}
                        <td class="text-center">{i + 1}</td>
                        <td>
                          <input
                            type="text"
                            bind:value={pelanggaranEditNama}
                            class="input-inline input-wide"
                            placeholder="Nama pelanggaran"
                          />
                        </td>
                        <td>
                          <input
                            type="number"
                            bind:value={pelanggaranEditPoin}
                            class="input-inline"
                            style="width: 70px"
                          />
                        </td>
                        <td>—</td>
                        <td class="aksi-cell">
                          <button
                            class="btn-save"
                            onclick={() => simpanPelanggaranEdit(plg)}
                            disabled={pelanggaranEditLoading}
                          >
                            {pelanggaranEditLoading ? '...' : 'Simpan'}
                          </button>
                          <button class="btn-cancel" onclick={cancelPelanggaranEdit}>Batal</button>
                        </td>
                      {:else}
                        <td class="text-center text-muted">{i + 1}</td>
                        <td class="nama-cell">
                          <span class:text-muted={!plg.aktif}>{plg.nama}</span>
                        </td>
                        <td class="text-center">
                          <span class:text-muted={!plg.aktif}>{plg.poin}</span>
                        </td>
                        <td class="text-center">
                          <button
                            class="toggle-btn"
                            class:aktif={plg.aktif}
                            class:nonaktif={!plg.aktif}
                            onclick={() => togglePelanggaranAktif(plg)}
                            title={plg.aktif ? 'Klik untuk nonaktifkan' : 'Klik untuk aktifkan'}
                          >
                            {plg.aktif ? 'Aktif' : 'Nonaktif'}
                          </button>
                        </td>
                        <td class="aksi-cell">
                          <button
                            class="btn-icon"
                            title="Edit"
                            onclick={() => startPelanggaranEdit(plg)}
                          >
                            <Icon name="edit2" size={15} />
                          </button>
                          <button
                            class="btn-icon btn-icon-danger"
                            title="Hapus"
                            onclick={() => hapusPelanggaran(plg.id)}
                            disabled={pelanggaranDeletingId === plg.id}
                          >
                            <Icon name="trash" size={15} />
                          </button>
                        </td>
                      {/if}
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
          <!-- ======= END TAB PELANGGARAN ======= -->
        {:else if activeSubTab === 'iqob'}
          <!-- ======= TAB IQOB ======= -->
          <div class="toolbar">
            <span class="materi-count">
              {iqobList.length} jenis iqob ({iqobList.filter((p) => p.aktif).length} aktif)
            </span>
            <div class="toolbar-actions" style="display: flex; gap: 8px;">
              <button type="button" class="btn-secondary" onclick={handleDownloadTemplateIqob}>
                <Icon name="download" size={16} />
                Template
              </button>
              <button
                type="button"
                class="btn-secondary"
                onclick={() => fileInputIqob.click()}
                disabled={loadingImportIqob}
              >
                <Icon name="import" size={16} />
                {loadingImportIqob ? 'Mengimport...' : 'Import'}
              </button>
              <input
                type="file"
                accept=".xlsx"
                bind:this={fileInputIqob}
                onchange={handleImportIqob}
                style="display: none;"
              />
              <button type="button" class="btn-primary" onclick={() => (showIqobForm = !showIqobForm)}>
                <Icon name="plus" size={16} /> Tambah Iqob
              </button>
            </div>
          </div>

          {#if showIqobForm}
            <div class="materi-form">
              <div class="form-grid" style="grid-template-columns: 2fr 1fr;">
                <div class="form-group">
                  <label for="iqob-nama">Nama Iqob</label>
                  <input
                    id="iqob-nama"
                    type="text"
                    placeholder="Contoh: Membersihkan Masjid"
                    bind:value={iqobFormNama}
                    class="input"
                  />
                </div>
                <div class="form-group">
                  <label for="iqob-poin">Poin (Pengurangan)</label>
                  <input
                    id="iqob-poin"
                    type="number"
                    min="0"
                    step="0.1"
                    bind:value={iqobFormPoin}
                    class="input"
                  />
                </div>
              </div>
              <div class="form-group" style="margin-top: 12px;">
                <label for="iqob-ket">Keterangan (Opsional)</label>
                <input
                  id="iqob-ket"
                  type="text"
                  placeholder="Penjelasan..."
                  bind:value={iqobFormKeterangan}
                  class="input"
                />
              </div>
              <div class="form-actions" style="margin-top: 16px;">
                <button
                  type="button"
                  class="btn-secondary"
                  onclick={() => {
                    showIqobForm = false;
                    iqobFormError = '';
                  }}>Batal</button
                >
                <button type="button" class="btn-primary" onclick={tambahIqob} disabled={iqobFormLoading || !iqobFormNama.trim()}>
                  {iqobFormLoading ? 'Menyimpan...' : 'Simpan Iqob'}
                </button>
              </div>
              {#if iqobFormError}
                <div class="alert-error mt-2">{iqobFormError}</div>
              {/if}
            </div>
          {/if}

          {#if errorIqob}
            <div class="alert-error">{errorIqob}</div>
          {/if}
          {#if loadingIqob}
            <div class="card-loading">Memuat data iqob...</div>
          {:else if iqobList.length === 0 && !errorIqob}
            <div class="empty-state">
              <Icon name="folderOpen" size={48} color="#cbd5e1" />
              <h3>Belum ada jenis iqob</h3>
              <p>Tambahkan jenis iqob untuk mengurangi poin pelanggaran santri.</p>
              <button type="button" class="btn-primary" onclick={() => (showIqobForm = true)}>
                <Icon name="plus" size={16} /> Tambah Jenis Iqob
              </button>
            </div>
          {:else if iqobList.length > 0}
            <div class="table-wrapper">
              <table class="materi-table">
                <thead>
                  <tr>
                    <th style="width: 50px;">No</th>
                    <th class="col-nama">Nama Iqob</th>
                    <th class="col-poin text-center">Poin Pengurang</th>
                    <th>Keterangan</th>
                    <th class="col-status">Status</th>
                    <th class="col-aksi">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {#each iqobList as p, i (p.id)}
                    <tr class:row-nonaktif={!p.aktif}>
                      {#if iqobEditingId === p.id}
                        <td class="text-center">{i + 1}</td>
                        <td><input type="text" class="input-inline input-wide" bind:value={iqobEditNama} /></td>
                        <td class="text-center">
                          <input
                            type="number"
                            min="0"
                            step="0.1"
                            class="input-inline"
                            bind:value={iqobEditPoin}
                          />
                        </td>
                        <td><input type="text" class="input-inline input-wide" bind:value={iqobEditKeterangan} /></td>
                        <td>—</td>
                        <td class="aksi-cell">
                          <button
                            type="button"
                            class="btn-save"
                            onclick={() => simpanIqobEdit(p)}
                            disabled={iqobEditLoading}
                          >
                            {iqobEditLoading ? '...' : 'Simpan'}
                          </button>
                          <button type="button" class="btn-cancel" onclick={cancelIqobEdit}>Batal</button>
                        </td>
                      {:else}
                        <td class="text-center text-muted">{i + 1}</td>
                        <td class="nama-cell"><span class:text-muted={!p.aktif}>{p.nama}</span></td>
                        <td class="text-center"><span class="badge badge-success">-{p.poin}</span></td>
                        <td><span class:text-muted={!p.aktif}>{p.keterangan || '—'}</span></td>
                        <td class="text-center">
                          <button
                            type="button"
                            class="toggle-btn"
                            class:aktif={p.aktif}
                            class:nonaktif={!p.aktif}
                            onclick={() => toggleIqobAktif(p)}
                            title={p.aktif ? 'Klik untuk nonaktifkan' : 'Klik untuk aktifkan'}
                          >
                            {p.aktif ? 'Aktif' : 'Nonaktif'}
                          </button>
                        </td>
                        <td class="aksi-cell">
                          <button
                            type="button"
                            class="btn-icon"
                            onclick={() => startIqobEdit(p)}
                            title="Edit Iqob"
                          >
                            <Icon name="edit2" size={15} />
                          </button>
                          <button
                            type="button"
                            class="btn-icon btn-icon-danger"
                            onclick={() => hapusIqob(p.id)}
                            disabled={iqobDeletingId === p.id}
                            title="Hapus Iqob"
                          >
                            <Icon name="trash" size={15} />
                          </button>
                        </td>
                      {/if}
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        {:else if activeSubTab === 'kriteria'}
          <section class="kelulusan-settings">
            <div class="settings-header">
              <div>
                <h2 class="settings-title">Kriteria Penilaian Keseharian</h2>
                <p class="settings-subtitle">Atur batas predikat (Misal: 90 - 100 = Sangat Baik)</p>
              </div>
            </div>

            {#if keseharianKonfigurasiError}
              <div class="alert-error" style="margin-bottom: 1rem;">
                {keseharianKonfigurasiError}
              </div>
            {/if}
            {#if keseharianKonfigurasiSuccess}
              <div class="alert-success" style="margin-bottom: 1rem;">
                {keseharianKonfigurasiSuccess}
              </div>
            {/if}

            <div class="settings-kriteria-block" style="margin-top: 1rem;">
              <div class="settings-kriteria-header">
                <div class="settings-class-label">Kriteria Penilaian (Skala 100)</div>
                <button
                  type="button"
                  class="btn-secondary btn-sm"
                  onclick={tambahKeseharianKriteria}
                  disabled={keseharianKonfigurasiLoading || keseharianKonfigurasiSaving}
                >
                  <Icon name="plus" size={14} /> Tambah Kriteria
                </button>
              </div>

              {#if keseharianKriteriaPenilaian.length === 0}
                <div class="settings-note">Belum ada kriteria penilaian yang dikonfigurasi.</div>
              {:else}
                <div class="kriteria-list">
                  <div class="kriteria-header-row">
                    <div>Batas Minimal</div>
                    <div>Batas Maksimal</div>
                    <div>Predikat Arab</div>
                    <div>Predikat Indonesia</div>
                    <div>Aksi</div>
                  </div>
                  {#each keseharianKriteriaPenilaian as k, i (i)}
                    <div class="kriteria-row kriteria-grid-row">
                      <div class="form-group">
                        <label for="kes-min-{i}" class="mobile-kriteria-label">Batas Minimal</label>
                        <input
                          id="kes-min-{i}"
                          type="number"
                          min="0"
                          max="100"
                          class="form-input"
                          bind:value={k.min}
                          disabled={keseharianKonfigurasiLoading || keseharianKonfigurasiSaving}
                        />
                      </div>
                      <div class="form-group">
                        <label for="kes-max-{i}" class="mobile-kriteria-label">Batas Maksimal</label>
                        <input
                          id="kes-max-{i}"
                          type="number"
                          min="0"
                          max="100"
                          class="form-input"
                          bind:value={k.max}
                          disabled={keseharianKonfigurasiLoading || keseharianKonfigurasiSaving}
                        />
                      </div>
                      <div class="form-group">
                        <label for="kes-arab-{i}" class="mobile-kriteria-label">Predikat Arab</label>
                        <input
                          id="kes-arab-{i}"
                          type="text"
                          class="form-input arabic-text"
                          dir="rtl"
                          placeholder="مُمْتَاز"
                          bind:value={k.arab}
                          disabled={keseharianKonfigurasiLoading || keseharianKonfigurasiSaving}
                        />
                      </div>
                      <div class="form-group">
                        <label for="kes-indo-{i}" class="mobile-kriteria-label">Predikat Indonesia</label>
                        <input
                          id="kes-indo-{i}"
                          type="text"
                          class="form-input"
                          placeholder="Sangat Baik"
                          bind:value={k.indo}
                          disabled={keseharianKonfigurasiLoading || keseharianKonfigurasiSaving}
                        />
                      </div>
                      <button
                        type="button"
                        class="btn-icon btn-icon-danger kriteria-hapus"
                        onclick={() => hapusKeseharianKriteria(i)}
                        title="Hapus kriteria ini"
                        disabled={keseharianKonfigurasiLoading || keseharianKonfigurasiSaving}
                      >
                        <Icon name="trash" size={15} />
                      </button>
                    </div>
                  {/each}
                </div>
              {/if}

              <div style="display: flex; justify-content: flex-end; margin-top: 1.5rem;">
                <button
                  type="button"
                  class="btn-primary"
                  onclick={simpanKeseharianKonfigurasi}
                  disabled={keseharianKonfigurasiLoading || keseharianKonfigurasiSaving}
                >
                  <Icon name="save" size={16} />
                  {keseharianKonfigurasiSaving ? 'Menyimpan...' : 'Simpan Kriteria'}
                </button>
              </div>
            </div>
          </section>
        {/if}
      {:else if activeTab === 'kop_logo'}
        <!-- ======= TAB KOP & LOGO ======= -->
        <div class="card kop-logo-card">
          <h2 style="margin-top: 0;">Pengaturan Kop & Logo Rapor</h2>
          <p style="color: #64748b; margin-bottom: 1.5rem;">
            Atur Kop Surat (teks baris) dan Logo Sekolah. Pengaturan ini akan diaplikasikan ke semua
            jenis rapor.
          </p>

          <div class="rapor-rombel-card">
            <div class="rapor-rombel-info">
              <div class="rapor-rombel-title-row">
                <span class="rapor-rombel-title">Tampilkan Nama Rombel di Rapor</span>
                <span class="status-badge" class:badge-success={tampilkanRombelRapor} class:badge-neutral={!tampilkanRombelRapor}>
                  {tampilkanRombelRapor ? 'Aktif' : 'Nonaktif'}
                </span>
              </div>
              <p class="rapor-rombel-desc">
                {tampilkanRombelRapor
                  ? 'Rombel ditampilkan pada biodata Kelas di semua rapor (contoh: VII A).'
                  : 'Hanya tingkat kelas yang ditampilkan di semua rapor tanpa nama rombel (contoh: VII).'}
              </p>
            </div>
            <label class="rapor-rombel-switch" for="kop-tampilkan-rombel">
              <input
                id="kop-tampilkan-rombel"
                type="checkbox"
                bind:checked={tampilkanRombelRapor}
              />
              <span>{tampilkanRombelRapor ? 'Tampilkan Rombel' : 'Sembunyikan Rombel'}</span>
            </label>
          </div>

          <div class="kop-settings-grid">
            <!-- Logo Settings -->
            <div>
              <h3
                style="border-bottom: 1px solid #e2e8f0; padding-bottom: 0.5rem; margin-bottom: 1rem;"
              >
                Logo Sekolah
              </h3>
              <div class="form-group" style="margin-bottom: 1rem;">
                <label for="kop-logo-upload">Unggah Logo</label>
                <div style="display: flex; gap: 0.5rem; align-items: center;">
                  <input
                    id="kop-logo-upload"
                    type="file"
                    accept="image/*"
                    onchange={handleLogoUpload}
                    class="form-input"
                  />
                  {#if customLogoUrl}
                    <button
                      type="button"
                      class="btn-secondary btn-sm"
                      onclick={clearLogo}
                      title="Hapus logo saat ini"
                    >
                      <Icon name="trash" size={14} /> Hapus
                    </button>
                  {/if}
                </div>
              </div>
              <div class="form-group">
                <label for="kop-logo-size">Ukuran Logo ({logoSize}px)</label>
                <input id="kop-logo-size" type="range" min="30" max="300" bind:value={logoSize} />
              </div>
              <div class="kop-xy-grid">
                <div class="form-group">
                  <label for="kop-logo-x">Posisi Horizontal X (px)</label>
                  <input id="kop-logo-x" type="number" class="form-input" bind:value={logoX} />
                </div>
                <div class="form-group">
                  <label for="kop-logo-y">Posisi Vertikal Y (px)</label>
                  <input id="kop-logo-y" type="number" class="form-input" bind:value={logoY} />
                </div>
              </div>
              <p style="font-size: 0.85rem; color: #64748b; margin-top: 0.5rem;">
                Anda dapat menggeser logo langsung pada area pratinjau atau memasukkan koordinat X/Y.
              </p>
              <div class="form-group" style="margin-top: 1rem;">
                <label for="kop-divider-thickness">Ketebalan Garis Pemisah ({dividerThickness}px)</label>
                <input id="kop-divider-thickness" type="range" min="1" max="8" bind:value={dividerThickness} />
              </div>

              <div class="kop-spacing-grid">
                <div class="form-group">
                  <label for="kop-spacing-top">Spasi Atas Kop (px)</label>
                  <input
                    id="kop-spacing-top"
                    type="number"
                    min="-100"
                    max="120"
                    class="form-input"
                    bind:value={kopSpacingTop}
                  />
                </div>
                <div class="form-group">
                  <label for="kop-spacing-bottom">Spasi Bawah Kop ke Garis (px)</label>
                  <input
                    id="kop-spacing-bottom"
                    type="number"
                    min="-100"
                    max="120"
                    class="form-input"
                    bind:value={kopSpacingBottom}
                  />
                </div>
                <div class="form-group">
                  <label for="kop-divider-spacing-bottom">Jarak Garis ke Judul (px)</label>
                  <input
                    id="kop-divider-spacing-bottom"
                    type="number"
                    min="-100"
                    max="120"
                    class="form-input"
                    bind:value={dividerSpacingBottom}
                  />
                </div>
              </div>
            </div>

            <!-- Kop Settings -->
            <div>
              <h3
                style="border-bottom: 1px solid #e2e8f0; padding-bottom: 0.5rem; margin-bottom: 1rem;"
              >
                Teks Kop Surat
              </h3>
              <div
                style="max-height: 460px; overflow-y: auto; display: flex; flex-direction: column; gap: 0.65rem; padding-right: 0.5rem;"
              >
                {#each kopLines as line, i (i)}
                  <div class="kop-line-card">
                    <div class="kop-line-row-top">
                      <input
                        type="text"
                        class="form-input"
                        bind:value={line.text}
                        style="flex: 1; min-width: 0;"
                        placeholder="Teks baris..."
                        aria-label="Teks baris kop ke-{i + 1}"
                      />
                      <input
                        type="color"
                        bind:value={line.color}
                        title="Warna Teks"
                        aria-label="Warna teks baris kop ke-{i + 1}"
                        style="width: 32px; height: 32px; padding: 0; border: none; cursor: pointer; flex-shrink: 0;"
                      />
                      <button
                        type="button"
                        class="btn-icon text-danger"
                        onclick={() => removeKopLine(i)}
                        title="Hapus"
                      >
                        <Icon name="trash" size={16} />
                      </button>
                    </div>
                    <div class="kop-line-controls">
                      <label class="kop-mini-field">
                        <span>Ukuran</span>
                        <input
                          type="number"
                          class="form-input kop-num-input"
                          bind:value={line.size}
                          min="8"
                          max="48"
                          title="Ukuran Font (px)"
                        />
                      </label>
                      <label class="kop-mini-field">
                        <span>Atas (px)</span>
                        <input
                          type="number"
                          class="form-input kop-num-input"
                          bind:value={line.margin_top}
                          min="-50"
                          max="100"
                          title="Jarak spasi atas baris (px)"
                        />
                      </label>
                      <label class="kop-mini-field">
                        <span>Bawah (px)</span>
                        <input
                          type="number"
                          class="form-input kop-num-input"
                          bind:value={line.margin_bottom}
                          min="-50"
                          max="100"
                          title="Jarak spasi bawah baris (px)"
                        />
                      </label>
                      <label class="kop-style-toggle">
                        <input type="checkbox" bind:checked={line.bold} />
                        <strong>Bold</strong>
                      </label>
                      <label class="kop-style-toggle">
                        <input type="checkbox" bind:checked={line.italic} />
                        <em>Italic</em>
                      </label>
                    </div>
                  </div>
                {/each}
              </div>
              <button
                type="button"
                class="btn-secondary"
                style="margin-top: 1rem; width: 100%; justify-content: center;"
                onclick={addKopLine}
              >
                <Icon name="plus" size={16} /> Tambah Baris Kop
              </button>
            </div>
          </div>

          <!-- Preview -->
          <h3
            style="border-bottom: 1px solid #e2e8f0; padding-bottom: 0.5rem; margin-bottom: 1rem;"
          >
            Pratinjau Kertas A4 (Area Atas)
          </h3>
          <div
            class="a4-preview-scroll"
            style="border: 1px solid #cbd5e1; border-radius: 8px; overflow-x: auto; background: #f1f5f9; padding: 1.25rem;"
          >
            <!-- Simulation of A4 Container at scaled size, matching .page in reports -->
            <div
              style="width: 210mm; min-height: 85mm; background: white; margin: 0 auto; position: relative; box-shadow: 0 4px 6px rgba(0,0,0,0.1); transform: scale(0.8); transform-origin: top center; overflow: hidden; padding: 1cm !important; box-sizing: border-box;"
            >
              <RaporKopHeader
                logoUrl={customLogoUrl}
                {logoX}
                {logoY}
                {logoSize}
                {kopLines}
                {dividerThickness}
                spacingTop={kopSpacingTop}
                spacingBottom={kopSpacingBottom}
                {dividerSpacingBottom}
                editableLogo={true}
                {isDragging}
                {onLogoPointerDown}
              />
              <div
                style="text-align: center; color: #94a3b8; font-size: 12px; font-weight: 600; border: 1px dashed #cbd5e1; padding: 6px; border-radius: 4px;"
              >
                AREA JUDUL RAPOR
              </div>
            </div>
          </div>

          <div style="display: flex; justify-content: flex-end; margin-top: 2rem;">
            <button type="button" class="btn-primary" onclick={saveLogoSettings} disabled={isSavingLogo}>
              <Icon name={isSavingLogo ? 'loader' : 'save'} size={18} />
              {isSavingLogo ? 'Menyimpan...' : 'Simpan Pengaturan'}
            </button>
          </div>
        </div>
        <!-- ======= END TAB KOP & LOGO ======= -->
      {/if}
    {/if}
    <!-- Akhir else (!hasTahfiz && !hasDiniyah) -->
  {/if}
</div>

<style>

  @import url('https://fonts.googleapis.com/css2?family=Amiri:wght@400;700&display=swap');

  /* Main Tabs */
  .tabs-header {
    display: flex;
    gap: 0.5rem;
    border-bottom: 2px solid var(--color-border, #e2e8f0);
    margin-bottom: 1.5rem;
    overflow-x: auto;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }
  .tabs-header::-webkit-scrollbar {
    display: none;
  }
  .icon-wrapper {
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .tab-link {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.75rem 1.25rem;
    color: var(--color-text-muted, #64748b);
    font-weight: 700;
    font-size: 0.95rem;
    text-decoration: none;
    border-bottom: 3px solid transparent;
    margin-bottom: -2px;
    transition: all 0.2s;
    white-space: nowrap;
    background: transparent;
    border-top: none;
    border-left: none;
    border-right: none;
    cursor: pointer;
  }
  .tab-link:hover {
    color: var(--color-primary, #4f46e5);
    background-color: var(--color-background, #f8fafc);
    border-radius: 8px 8px 0 0;
  }
  .tab-link.active {
    color: var(--color-primary, #4f46e5);
    border-bottom-color: var(--color-primary, #4f46e5);
  }

  /* Sub Tabs */
  .card-tabs {
    display: inline-flex;
    align-self: flex-start;
    background-color: #f1f5f9;
    border-radius: 999px;
    padding: 0.35rem;
    margin-bottom: 1.5rem;
    border: 1px solid #e2e8f0;
  }
  .card-tab-btn {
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
  .card-tab-btn.active {
    background-color: white;
    color: var(--color-primary, #10b981);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
  }

  /* Arabic */
  .input-arab,
  .arab-cell {
    font-family: 'Amiri', 'Traditional Arabic', serif;
    font-size: 1.2rem;
  }
  .arab-cell {
    text-align: right;
  }
  .page-container {
    display: flex;
    flex-direction: column;
    width: 100%;
    padding-bottom: 2rem;
  }

  .page-header {
    margin-bottom: 1.75rem;
  }

  .page-title {
    margin: 0;
    font-size: 1.5rem;
    font-weight: 800;
    color: #0f172a;
  }

  .page-subtitle {
    margin: 0.35rem 0 0;
    color: #64748b;
    font-size: 0.9rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-wrap: wrap;
  }

  .level-option span {
    font-size: 0.95rem;
    font-weight: 500;
  }

  /* Kriteria */
  .settings-kriteria-block {
    margin-top: 2rem;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.25rem;
  }

  .settings-kriteria-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1rem;
    border-bottom: 1px solid #cbd5e1;
    padding-bottom: 0.75rem;
  }

  .settings-kriteria-header .settings-class-label {
    margin-bottom: 0;
  }

  .kriteria-list {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .kriteria-header-row {
    display: grid;
    grid-template-columns: 110px 110px 1fr 1fr 44px;
    gap: 0.75rem;
    padding: 0 1rem;
    font-size: 0.78rem;
    font-weight: 700;
    color: #64748b;
    text-transform: uppercase;
  }

  .form-input {
    width: 100%;
    box-sizing: border-box;
    padding: 0.55rem 0.75rem;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    font-size: 0.9rem;
    font-family: inherit;
    background: #ffffff;
    color: #0f172a;
  }
  .form-input:focus {
    outline: none;
    border-color: #10b981;
    box-shadow: 0 0 0 3px rgba(16, 185, 129, 0.12);
  }

  .kop-logo-card {
    padding: 1.5rem;
  }
  .rapor-rombel-card {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 1rem;
    flex-wrap: wrap;
    padding: 0.9rem 1.1rem;
    margin-bottom: 1.5rem;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 10px;
  }
  .rapor-rombel-info {
    flex: 1;
    min-width: 240px;
  }
  .rapor-rombel-title-row {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-wrap: wrap;
  }
  .rapor-rombel-title {
    font-size: 0.92rem;
    font-weight: 700;
    color: #0f172a;
  }
  .rapor-rombel-desc {
    margin: 0.25rem 0 0;
    font-size: 0.82rem;
    color: #64748b;
  }
  .rapor-rombel-switch {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.45rem 0.85rem;
    background: #fff;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    font-size: 0.84rem;
    font-weight: 600;
    color: #1e293b;
    cursor: pointer;
  }
  .rapor-rombel-switch input {
    width: 16px;
    height: 16px;
    accent-color: #16a34a;
    cursor: pointer;
  }
  .kop-settings-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
    gap: 1.5rem;
    margin-bottom: 1.5rem;
  }
  .kop-xy-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
    margin-top: 0.75rem;
  }
  .kop-spacing-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 0.75rem;
    margin-top: 0.75rem;
    align-items: end;
  }
  .kop-spacing-grid .form-group {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    height: 100%;
    margin-bottom: 0;
  }
  .kop-line-card {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    background: #f8fafc;
    padding: 0.6rem;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
  }
  .kop-line-row-top {
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }
  .kop-line-controls {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem 0.75rem;
    align-items: center;
  }
  .kop-mini-field {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    font-size: 0.78rem;
    font-weight: 600;
    color: #475569;
  }
  .kop-num-input {
    width: 58px;
    padding: 0.25rem 0.4rem !important;
    font-size: 0.82rem;
  }
  .kop-style-toggle {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: 0.82rem;
    color: #334155;
    cursor: pointer;
    user-select: none;
  }

  .materi-form {
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.25rem 1.5rem;
    margin-bottom: 1.25rem;
  }

  .materi-form .input {
    width: 100%;
    box-sizing: border-box;
  }

  .form-grid {
    display: grid;
    gap: 0.75rem;
  }

  .btn-sm {
    padding: 0.4rem 0.75rem;
    font-size: 0.8rem;
  }

  .badge {
    display: inline-flex;
    align-items: center;
    padding: 0.2rem 0.6rem;
    border-radius: 999px;
    font-size: 0.78rem;
    font-weight: 700;
  }

  .arabic-text {
    font-family: 'Amiri', 'Traditional Arabic', serif;
    font-size: 1.1rem;
  }

  .font-medium {
    font-weight: 600;
  }

  .col-nama {
    min-width: 180px;
  }

  .col-poin {
    width: 130px;
  }

  .mt-2 {
    margin-top: 0.5rem;
  }

  .toolbar-actions {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .a4-preview-scroll {
    max-width: 100%;
  }

  .card {
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
  }

  .kriteria-row {
    display: flex;
    gap: 0.75rem;
    align-items: flex-end;
    background: #fff;
    padding: 1rem;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    flex-wrap: wrap;
  }

  .kriteria-row.kriteria-grid-row {
    display: grid;
    grid-template-columns: 110px 110px 1fr 1fr 44px;
    gap: 0.75rem;
    align-items: end;
  }

  .mobile-kriteria-label {
    display: none;
  }

  .kriteria-row .form-group {
    flex: 1 1 100px;
  }

  .kriteria-row .kriteria-arab,
  .kriteria-row .kriteria-indo {
    flex: 2 1 150px;
  }

  .kriteria-arab input {
    font-family: 'Aref Ruqaa', serif;
    font-size: 1.2rem;
  }

  .kriteria-hapus {
    height: 38px;
    width: 38px;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: 1px;
    background: #fee2e2;
    border-radius: 8px;
  }

  .kriteria-hapus:hover {
    background: #fecaca;
  }

  .badge-jenjang {
    background: #dcfce7;
    color: #166534;
    font-size: 0.75rem;
    font-weight: 700;
    padding: 0.15rem 0.5rem;
    border-radius: 999px;
  }

  /* Toolbar */
  .toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    margin-bottom: 1rem;
  }

  .materi-count {
    font-size: 0.875rem;
    color: #64748b;
    font-weight: 600;
  }

  /* Form tambah */
  .form-card {
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.25rem 1.5rem;
    margin-bottom: 1.25rem;
  }

  .form-title {
    margin: 0 0 1rem;
    font-size: 1rem;
    font-weight: 700;
    color: #0f172a;
  }

  .form-row {
    display: flex;
    gap: 0.75rem;
    align-items: flex-end;
    flex-wrap: wrap;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    flex: 0 0 110px;
  }

  .form-group-wide {
    flex: 1 1 260px;
  }

  .form-group label {
    font-size: 0.82rem;
    font-weight: 600;
    color: #475569;
  }

  .required {
    color: #ef4444;
  }

  .input {
    height: 38px;
    padding: 0 0.75rem;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    font-size: 0.9rem;
    font-family: inherit;
    color: #0f172a;
    outline: none;
    transition: border-color 0.2s;
    background: #f8fafc;
  }

  .input:focus {
    border-color: #22c55e;
    background: #fff;
  }

  .form-actions {
    display: flex;
    gap: 0.5rem;
    justify-content: flex-end;
    margin-top: 1rem;
  }

  .kelulusan-settings {
    margin-top: 1.25rem;
    padding: 1.25rem;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
  }

  .settings-header {
    display: flex;
    justify-content: space-between;
    gap: 1rem;
    margin-bottom: 1rem;
  }

  .settings-title {
    margin: 0;
    color: #0f172a;
    font-size: 1rem;
    font-weight: 800;
  }

  .settings-subtitle {
    margin: 0.25rem 0 0;
    color: #64748b;
    font-size: 0.86rem;
  }

  .settings-note {
    margin: 0.9rem 0 0;
    color: #64748b;
    font-size: 0.84rem;
  }

  .settings-class-block {
    background: #f8fafc;
    border-radius: 8px;
    padding: 1.25rem;
    border: 1px solid #e2e8f0;
    margin-top: 1rem;
  }

  .settings-class-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1rem;
  }
  .settings-class-label {
    margin-bottom: 0.5rem;
    font-size: 0.82rem;
    font-weight: 700;
    color: #475569;
  }

  .level-options {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }

  .level-option {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    min-height: 36px;
    padding: 0.45rem 0.75rem;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    background: #f8fafc;
    color: #1e293b;
    font-size: 0.86rem;
    font-weight: 700;
    cursor: pointer;
  }

  .level-option input {
    width: 15px;
    height: 15px;
    accent-color: #22c55e;
  }

  /* 30 Juz Grid */
  .juz-selector-block {
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    padding: 1.25rem;
    margin-bottom: 1rem;
  }
  .juz-selector-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1rem;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  .juz-selector-title {
    margin: 0;
    font-size: 0.95rem;
    font-weight: 700;
    color: #1e293b;
  }
  .juz-selector-subtitle {
    margin: 0.2rem 0 0;
    font-size: 0.82rem;
    color: #64748b;
  }
  .juz-selector-count {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-wrap: wrap;
    font-size: 0.86rem;
    color: #475569;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    padding: 0.35rem 0.7rem;
    border-radius: 6px;
  }
  .juz-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(105px, 1fr));
    gap: 0.6rem;
  }
  .juz-card {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    padding: 0.65rem 0.75rem;
    background: #f8fafc;
    border: 1.5px solid #e2e8f0;
    border-radius: 10px;
    cursor: pointer;
    text-align: left;
    transition: all 0.15s ease;
  }
  .juz-card:hover {
    background: #f1f5f9;
    border-color: #cbd5e1;
    transform: translateY(-1px);
  }
  .juz-card.juz-card-selected {
    background: #ecfdf5;
    border-color: #10b981;
    box-shadow: 0 2px 6px rgba(16, 185, 129, 0.15);
  }
  .juz-card-top {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.35rem;
  }
  .juz-num {
    font-size: 0.88rem;
    font-weight: 700;
    color: #0f172a;
  }
  .juz-card-selected .juz-num {
    color: #065f46;
  }
  .juz-check {
    width: 18px;
    height: 18px;
    border-radius: 5px;
    border: 1.5px solid #cbd5e1;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #fff;
    color: transparent;
  }
  .juz-check.juz-check-active {
    background: #10b981;
    border-color: #10b981;
    color: #fff;
  }
  .juz-card-surah {
    font-size: 0.75rem;
    font-weight: 500;
    color: #64748b;
  }
  .juz-card-selected .juz-card-surah {
    color: #047857;
    font-weight: 600;
  }

  /* Status Badges */
  .status-badge {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    font-size: 0.75rem;
    font-weight: 700;
    padding: 0.25rem 0.55rem;
    border-radius: 6px;
    line-height: 1;
  }
  .badge-warning {
    background: #fffbeb;
    color: #b45309;
    border: 1px solid #fde68a;
  }
  .badge-success {
    background: #ecfdf5;
    color: #047857;
    border: 1px solid #a7f3d0;
  }
  .badge-neutral {
    background: #f1f5f9;
    color: #64748b;
    border: 1px solid #e2e8f0;
  }
  .badge-juz {
    display: inline-block;
    font-size: 0.8rem;
    font-weight: 600;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    padding: 0.2rem 0.5rem;
    border-radius: 6px;
    color: #334155;
  }
  .settings-save-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 1.25rem;
    flex-wrap: wrap;
    gap: 0.75rem;
  }

  /* Buttons */
  .btn-primary {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.55rem 1.1rem;
    background: #22c55e;
    color: #fff;
    border: none;
    border-radius: 8px;
    font-size: 0.875rem;
    font-weight: 700;
    cursor: pointer;
    font-family: inherit;
    transition: background 0.2s;
  }

  .btn-primary:hover:not(:disabled) {
    background: #16a34a;
  }

  .btn-primary:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .btn-secondary {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.55rem 1.1rem;
    background: #fff;
    color: #475569;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    font-size: 0.875rem;
    font-weight: 600;
    cursor: pointer;
    font-family: inherit;
    transition: all 0.2s;
  }

  .btn-secondary:hover:not(:disabled) {
    border-color: #94a3b8;
    color: #1e293b;
  }

  /* Table */
  .table-wrapper {
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
    overflow: hidden;
  }

  .materi-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.875rem;
  }

  .materi-table th {
    background: #f8fafc;
    padding: 0.75rem 1rem;
    text-align: left;
    font-weight: 700;
    font-size: 0.8rem;
    color: #64748b;
    text-transform: uppercase;
    letter-spacing: 0.03em;
    border-bottom: 1px solid #e2e8f0;
  }

  .materi-table td {
    padding: 0.75rem 1rem;
    border-bottom: 1px solid #f1f5f9;
    vertical-align: middle;
  }

  .materi-table tbody tr:last-child td {
    border-bottom: none;
  }

  .materi-table tbody tr:hover {
    background: #f8fafc;
  }

  .row-nonaktif {
    opacity: 0.55;
  }

  .col-urutan {
    width: 80px;
  }
  .col-juz {
    width: 100px;
  }
  .col-status {
    width: 110px;
  }
  .col-aksi {
    width: 100px;
  }

  .nama-cell {
    font-weight: 600;
    color: #1e293b;
  }
  .text-center {
    text-align: center;
  }
  .text-muted {
    color: #94a3b8;
  }

  /* Toggle aktif */
  .toggle-btn {
    display: inline-block;
    padding: 0.2rem 0.65rem;
    border-radius: 999px;
    font-size: 0.78rem;
    font-weight: 700;
    cursor: pointer;
    border: none;
    font-family: inherit;
    transition: all 0.2s;
  }

  .toggle-btn.aktif {
    background: #dcfce7;
    color: #166534;
  }

  .toggle-btn.aktif:hover {
    background: #bbf7d0;
  }

  .toggle-btn.nonaktif {
    background: #f1f5f9;
    color: #64748b;
  }

  .toggle-btn.nonaktif:hover {
    background: #e2e8f0;
  }

  /* Inline edit */
  .input-inline {
    height: 32px;
    width: 70px;
    padding: 0 0.5rem;
    border: 1px solid #22c55e;
    border-radius: 6px;
    font-size: 0.875rem;
    font-family: inherit;
    outline: none;
    background: #f0fdf4;
    color: #0f172a;
  }

  .input-wide {
    width: 200px;
  }

  /* Aksi */
  .aksi-cell {
    display: flex;
    gap: 0.35rem;
    align-items: center;
  }

  .btn-icon {
    width: 30px;
    height: 30px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border: 1px solid #e2e8f0;
    border-radius: 6px;
    background: #fff;
    color: #64748b;
    cursor: pointer;
    transition: all 0.2s;
    padding: 0;
  }

  .btn-icon:hover {
    border-color: #22c55e;
    color: #16a34a;
    background: #f0fdf4;
  }

  .btn-icon-danger:hover {
    border-color: #fca5a5;
    color: #dc2626;
    background: #fef2f2;
  }

  .btn-save {
    padding: 0.3rem 0.7rem;
    background: #22c55e;
    color: #fff;
    border: none;
    border-radius: 6px;
    font-size: 0.8rem;
    font-weight: 700;
    cursor: pointer;
    font-family: inherit;
  }

  .btn-cancel {
    padding: 0.3rem 0.7rem;
    background: #fff;
    color: #64748b;
    border: 1px solid #e2e8f0;
    border-radius: 6px;
    font-size: 0.8rem;
    font-weight: 600;
    cursor: pointer;
    font-family: inherit;
  }

  /* Alert & Empty */
  .alert-error {
    padding: 0.75rem 1rem;
    background: #fef2f2;
    color: #dc2626;
    border: 1px solid #fecaca;
    border-radius: 8px;
    font-size: 0.875rem;
    font-weight: 600;
    margin-bottom: 1rem;
  }

  .alert-success {
    padding: 0.75rem 1rem;
    background: #f0fdf4;
    color: #166534;
    border: 1px solid #bbf7d0;
    border-radius: 8px;
    font-size: 0.875rem;
    font-weight: 600;
    margin-bottom: 1rem;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.75rem;
    min-height: 260px;
    background: #fff;
    border: 1px dashed #cbd5e1;
    border-radius: 12px;
    color: #64748b;
    text-align: center;
    padding: 2rem;
  }

  .empty-state h3 {
    margin: 0;
    font-size: 1rem;
    color: #1e293b;
  }

  .empty-state p {
    margin: 0;
    font-size: 0.875rem;
  }

  .card-loading {
    padding: 2rem;
    text-align: center;
    color: #64748b;
    font-size: 0.9rem;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 12px;
  }

  @media (max-width: 640px) {
    .form-row {
      flex-direction: column;
    }
    .form-group {
      flex: 1 1 auto;
    }
    .toolbar {
      flex-direction: column;
      align-items: flex-start;
    }
    .materi-table {
      font-size: 0.8rem;
    }
    .col-urutan,
    .col-juz {
      display: none;
    }
  }

  .text-danger:hover {
    color: #dc2626 !important;
    background: #fee2e2 !important;
  }

  /* Modals for Keseharian */
  .modal-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background: rgba(0, 0, 0, 0.5);
    z-index: 50;
    backdrop-filter: blur(2px);
  }
  .modal {
    position: fixed;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    background: white;
    width: 100%;
    max-width: 400px;
    border-radius: 12px;
    z-index: 51;
    box-shadow: 0 10px 25px rgba(0, 0, 0, 0.2);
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
    font-size: 1.1rem;
    color: #1e293b;
  }
  .btn-close {
    background: none;
    border: none;
    font-size: 1.2rem;
    cursor: pointer;
    color: #64748b;
  }
  .modal-body {
    padding: 1.25rem;
  }
  .modal-footer {
    padding: 1rem 1.25rem;
    border-top: 1px solid #e2e8f0;
    display: flex;
    justify-content: flex-end;
    gap: 0.75rem;
  }

  @media (max-width: 768px) {
    .tabs-header {
      border-bottom: none;
      margin-bottom: 0.5rem;
      padding-bottom: 0.5rem;
      gap: 10px;
    }

    .tab-link {
      flex: 1;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: 7px;
      padding: 12px 6px 10px;
      border-radius: 18px;
      background: var(--color-surface, #fff);
      border: 1px solid var(--color-border, #e2e8f0);
      margin-bottom: 0;
    }

    .tab-link:hover {
      background: var(--color-surface, #fff);
      border-radius: 18px;
    }

    .tab-link.active {
      background: var(--color-primary, #22c55e);
      border-color: var(--color-primary, #22c55e);
      color: #fff;
      transform: translateY(-2px);
      box-shadow: 0 10px 30px -12px rgba(34, 197, 94, 0.4);
    }

    .icon-wrapper {
      width: 34px;
      height: 34px;
      border-radius: 11px;
      background: #e6f7ec;
      color: var(--color-primary, #22c55e);
      transition: all 0.2s;
    }

    .tab-link.active .icon-wrapper {
      background: rgba(255, 255, 255, 0.25);
      color: #fff;
    }

    .tab-link span {
      font-size: 11.5px;
      font-weight: 700;
    }

    .kriteria-header-row {
      display: none;
    }

    .mobile-kriteria-label {
      display: block;
    }

    .kriteria-row.kriteria-grid-row {
      grid-template-columns: 1fr 1fr;
    }

    .form-grid {
      grid-template-columns: 1fr !important;
    }

    .tabs-header {
      overflow-x: auto;
    }

    .kop-logo-card {
      padding: 1rem;
    }

    .table-wrapper {
      overflow-x: auto;
    }

    .card-tabs {
      display: flex;
      width: 100%;
      overflow-x: auto;
      scrollbar-width: none;
      -ms-overflow-style: none;
      background: transparent;
      border: none;
      padding: 0;
      gap: 8px;
      margin-bottom: 1rem;
    }
    .card-tabs::-webkit-scrollbar {
      display: none;
    }

    .card-tab-btn {
      padding: 9px 14px;
      border-radius: 12px;
      font-size: 12.5px;
      background: var(--color-surface, #fff);
      border: 1px solid var(--color-border, #e2e8f0);
      box-shadow: none;
    }

    .card-tab-btn.active {
      background: var(--color-text-main, #1e293b);
      border-color: var(--color-text-main, #1e293b);
      color: #fff;
      box-shadow: none;
    }
  }

  .readonly-alquran-card {
    background: #f8fafc;
    border: 1px solid #cbd5e1;
    border-radius: 12px;
    padding: 0.9rem 1.1rem;
    margin-bottom: 1rem;
  }
  .readonly-alquran-head {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 0.75rem;
    flex-wrap: wrap;
  }
  .readonly-title {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    font-weight: 700;
    font-size: 0.92rem;
    color: #0f172a;
    margin-bottom: 0.2rem;
  }
  .readonly-desc {
    margin: 0;
    font-size: 0.82rem;
    color: #475569;
    line-height: 1.45;
  }
  .btn-admin-edit-link {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.38rem 0.75rem;
    border-radius: 8px;
    background: #0d9488;
    color: #fff;
    font-size: 0.8rem;
    font-weight: 600;
    text-decoration: none;
    white-space: nowrap;
  }
  .btn-admin-edit-link:hover {
    background: #0f766e;
  }
  .readonly-lock-tag {
    font-size: 0.76rem;
    font-weight: 600;
    padding: 0.25rem 0.65rem;
    border-radius: 999px;
    background: #e2e8f0;
    color: #475569;
    white-space: nowrap;
  }
  .readonly-indikator-pills {
    display: flex;
    flex-wrap: wrap;
    gap: 0.45rem;
    margin-top: 0.65rem;
  }
  .ind-pill {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.28rem 0.65rem;
    border-radius: 999px;
    background: #ffffff;
    border: 1px solid #cbd5e1;
    font-size: 0.8rem;
    color: #0f172a;
  }
  .ind-pill-meta {
    color: #0f766e;
    font-weight: 600;
  }
</style>
