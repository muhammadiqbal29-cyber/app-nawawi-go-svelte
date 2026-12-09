<script>
  import { toastStore } from '$lib/toast.svelte.js';
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import Icon from '$lib/components/ui/Icon.svelte';
  import RaporSignatures from '$lib/components/rapor/RaporSignatures.svelte';
  import RaporKopHeader from '$lib/components/rapor/RaporKopHeader.svelte';
  import RaporStudentForm from '$lib/components/rapor/RaporStudentForm.svelte';
  import {
    extractSekolahKopConfig,
    fetchPeriodLabels,
    formatKelasLabel,
    formatNisNisn,
    formatSemesterLabel,
    formatTahunAjaranLabel
  } from '$lib/components/rapor/raporUtils.js';

  const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';

  let kelasId = $derived($page.params.kelas_id);
  let rombel = $derived($page.url.searchParams.get('rombel') || '');
  let sekolahId = $derived($page.url.searchParams.get('sekolah_id') || '');
  let paramTaId = $derived($page.url.searchParams.get('tahun_ajaran_id') || '');
  let paramSemId = $derived($page.url.searchParams.get('semester_id') || '');

  // Local Signature Settings
  let ttdKepala = $state('');
  let ttdMusyrif = $state('');
  let ttdKepalaSize = $state(100);
  let ttdMusyrifSize = $state(100);

  $effect(() => {
    if (ttdKepalaSize !== undefined) localStorage.setItem('ttdKepalaSize_global', ttdKepalaSize.toString());
    if (ttdMusyrifSize !== undefined) localStorage.setItem('ttdMusyrifSize_global', ttdMusyrifSize.toString());
  });

  function handleTtdKepala(e) {
    const file = e.target.files[0];
    if (file) {
      const reader = new FileReader();
      reader.onload = (event) => {
        ttdKepala = event.target.result;
        localStorage.setItem('ttdKepala_global', ttdKepala);
      };
      reader.readAsDataURL(file);
    }
  }

  function clearTtdKepala() {
    ttdKepala = '';
    localStorage.removeItem('ttdKepala_global');
  }

  function handleTtdMusyrif(e) {
    const file = e.target.files[0];
    if (file) {
      const reader = new FileReader();
      reader.onload = (event) => {
        ttdMusyrif = event.target.result;
        localStorage.setItem('ttdMusyrif_global', ttdMusyrif);
      };
      reader.readAsDataURL(file);
    }
  }

  function clearTtdMusyrif() {
    ttdMusyrif = '';
    localStorage.removeItem('ttdMusyrif_global');
  }

  let loading = $state(true);
  let error = $state('');
  let raporList = $state([]);
  let periodFallback = $state({ semesterLabel: '', tahunAjaranLabel: '' });

  // Dynamic Print Settings
  let customKota = $state('');
  let customTanggalRapor = $state('');
  let customKoordinator = $state('');
  let customKepalaSekolah = $state('');

  let kopConfig = $state(extractSekolahKopConfig(null));

  $effect(() => {
    if (raporList.length > 0 && raporList[0].sekolah) {
      const sekolah = raporList[0].sekolah;
      kopConfig = extractSekolahKopConfig(sekolah, [
        {
          text: sekolah.nama_sekolah || 'SMP ISLAM IMAM NAWAWI',
          color: '#000000',
          size: 18,
          bold: true
        },
        {
          text: sekolah.alamat || 'Jl. Tjilik Riwut KM 8',
          color: '#000000',
          size: 12,
          bold: false
        }
      ]);
    }
  });

  onMount(async () => {
    try {
      const params = new URLSearchParams();
      if (sekolahId) params.append('sekolah_id', sekolahId);
      if (rombel && rombel !== '__kosong__') params.append('rombel', rombel);
      if (paramTaId) params.append('tahun_ajaran_id', paramTaId);
      if (paramSemId) params.append('semester_id', paramSemId);

      const res = await fetch(
        `${apiUrl}/api/guru/kelas/${kelasId}/rapor-diniyah-masal?${params.toString()}`,
        {
          credentials: 'include'
        }
      );
      if (!res.ok) throw new Error('Gagal memuat rapor diniyah masal.');
      const data = await res.json();
      const sortedData = (data || []).sort((a, b) => {
        const nameA = a.siswa?.nama_lengkap || '';
        const nameB = b.siswa?.nama_lengkap || '';
        return nameA.localeCompare(nameB);
      });
      raporList = sortedData;
      const raporSekolahId = sekolahId || sortedData[0]?.sekolah_id || sortedData[0]?.sekolah?.id;
      if (raporSekolahId) {
        try {
          const sekolahRes = await fetch(`${apiUrl}/api/guru/sekolah/${raporSekolahId}`, { credentials: 'include' });
          if (sekolahRes.ok) {
            const sekolahDetail = await sekolahRes.json();
            raporList = raporList.map((item) => ({
              ...item,
              sekolah: { ...(item.sekolah || {}), ...sekolahDetail }
            }));
          }
        } catch (err) {
          console.error('Gagal mengambil detail sekolah untuk kop rapor', err);
        }
      }
      if (
        sortedData.some(
          (r) => !r?.tahun_ajaran?.nama_tahun || !(r?.semester?.nama_semester || r?.semester?.tipe_semester)
        )
      ) {
        periodFallback = await fetchPeriodLabels(apiUrl, paramTaId, paramSemId);
      }
      
      const paramsCatatan = new URLSearchParams();
      paramsCatatan.append('jenis_rapor', 'diniyah');
      if (sekolahId) paramsCatatan.append('sekolah_id', sekolahId);
      if (rombel && rombel !== '__kosong__') paramsCatatan.append('rombel', rombel);
      if (paramTaId) paramsCatatan.append('tahun_ajaran_id', paramTaId);
      if (paramSemId) paramsCatatan.append('semester_id', paramSemId);

      const resCatatan = await fetch(`${apiUrl}/api/guru/kelas/${kelasId}/catatan-rapor?${paramsCatatan.toString()}`, {
        credentials: 'include'
      });
      if (resCatatan.ok) {
        const catBody = await resCatatan.json();
        const catList = catBody.catatan || [];
        const catMap = {};
        catList.forEach(c => {
          catMap[c.siswa_id] = c.catatan;
        });
        raporList = raporList.map(r => ({
          ...r,
          catatan: catMap[r.siswa.id] || ''
        }));
      }

      // Load local storage ttd
      ttdKepala = localStorage.getItem('ttdKepala_global') || '';
      ttdMusyrif = localStorage.getItem('ttdMusyrif_global') || '';

      const kSize = localStorage.getItem('ttdKepalaSize_global');
      if (kSize) ttdKepalaSize = parseInt(kSize) || 100;
      
      const mSize = localStorage.getItem('ttdMusyrifSize_global');
      if (mSize) ttdMusyrifSize = parseInt(mSize) || 100;
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  });

  // Convert number to Indonesian words
  function angkaTerbilang(n) {
    if (n === 0) return 'Nol';
    const satuan = [
      '',
      'Satu',
      'Dua',
      'Tiga',
      'Empat',
      'Lima',
      'Enam',
      'Tujuh',
      'Delapan',
      'Sembilan'
    ];
    const belasan = [
      'Sepuluh',
      'Sebelas',
      'Dua Belas',
      'Tiga Belas',
      'Empat Belas',
      'Lima Belas',
      'Enam Belas',
      'Tujuh Belas',
      'Delapan Belas',
      'Sembilan Belas'
    ];
    const puluhan = [
      '',
      '',
      'Dua Puluh',
      'Tiga Puluh',
      'Empat Puluh',
      'Lima Puluh',
      'Enam Puluh',
      'Tujuh Puluh',
      'Delapan Puluh',
      'Sembilan Puluh'
    ];
    const num = Math.round(n);
    if (num < 0) return 'Nol';
    if (num < 10) return satuan[num];
    if (num < 20) return belasan[num - 10];
    if (num < 100)
      return puluhan[Math.floor(num / 10)] + (num % 10 !== 0 ? ' ' + satuan[num % 10] : '');
    return String(num);
  }

  // Convert number to Arabic words (Lafzu)
  function angkaTerbilangArab(n) {
    if (n === 0) return 'صفر';

    // Sesuai kaidah grammar untuk mu'annath (misal: darajah/nilai) atau request user
    // Satuan tanpa ta marbutoh
    const satuan = ['', 'واحد', 'اثنان', 'ثلاث', 'أربع', 'خمس', 'ست', 'سبع', 'ثمان', 'تسع'];
    const puluhan = [
      '',
      '',
      'عشرون',
      'ثلاثون',
      'أربعون',
      'خمسون',
      'ستون',
      'سبعون',
      'ثمانون',
      'تسعون'
    ];

    const num = Math.round(n);
    if (num < 0) return 'صفر';
    if (num < 10) return satuan[num];

    if (num === 10) return 'عشرة';
    if (num < 20) {
      if (num === 11) return 'إحدى عشرة';
      if (num === 12) return 'اثنتا عشرة';
      return satuan[num - 10] + ' عشرة';
    }

    if (num < 100) {
      const p = Math.floor(num / 10);
      const s = num % 10;
      if (s === 0) {
        return puluhan[p];
      } else {
        // Misal 95: خمس وتسعون (satuan di depan, tanpa ta marbutoh, wa puluhan)
        return satuan[s] + ' و' + puluhan[p];
      }
    }

    if (num === 100) return 'مائة';

    return String(num);
  }

  // Convert number to Arabic numerals
  function toArabicNumeral(n) {
    const arabicDigits = ['٠', '١', '٢', '٣', '٤', '٥', '٦', '٧', '٨', '٩'];
    return String(Math.round(n))
      .split('')
      .map((d) => arabicDigits[parseInt(d)] || d)
      .join('');
  }

  function kelasRomawi(kelas) {
    if (!kelas) return '';
    const tingkat = kelas.tingkat || '';
    const map = { '7': 'VII', '8': 'VIII', '9': 'IX', '10': 'X', '11': 'XI', '12': 'XII' };
    return map[tingkat] || tingkat;
  }

  function kelasTerbilang(kelas) {
    if (!kelas) return '';
    const tingkat = kelas.tingkat || '';
    const map = {
      '7': 'Tujuh',
      '8': 'Delapan',
      '9': 'Sembilan',
      '10': 'Sepuluh',
      '11': 'Sebelas',
      '12': 'Dua Belas'
    };
    return map[tingkat] || tingkat;
  }

  // Group mapel by kategori
  function groupedMapel(mapelNilai) {
    if (!mapelNilai) return { tes_tulis: [], tes_lisan: [] };
    const groups = { tes_tulis: [], tes_lisan: [] };
    for (const mn of mapelNilai) {
      const cat = mn.mapel?.kategori || 'tes_tulis';
      if (groups[cat]) {
        groups[cat].push(mn);
      } else {
        groups.tes_tulis.push(mn);
      }
    }
    return groups;
  }
  let isDownloading = $state(false);
  let dlProgress = $state(0);
  let dlTotal = $state(0);
  let dlCurrentName = $state('');
  let dlStage = $state('');

  async function downloadSemuaPDF() {
    isDownloading = true;
    dlProgress = 0;
    dlTotal = raporList.length;
    dlCurrentName = '';
    dlStage = 'pdf';
    try {
      let activeTaName = 'TA';
      try {
        const taRes = await fetch(`${apiUrl}/api/guru/tahun-ajaran`, {credentials: 'include'});
        if (taRes.ok) {
          const resData = await taRes.json();
          const tas = resData.data || resData;
          const ta = tas.find(t => paramTaId ? t.id == paramTaId : t.status === 'Active');
          if (ta && ta.nama_tahun) activeTaName = ta.nama_tahun.replace(/\//g, '-');
        }
      } catch(e) {}

      const html2pdf = (await import('html2pdf.js')).default;
      const JSZip = (await import('jszip')).default;
      const { saveAs } = await import('file-saver');
      
      const zip = new JSZip();
      let semCleanGlobal = 'Sem';

      const noPrintEls = document.querySelectorAll('.no-print');
      noPrintEls.forEach(el => { if (!el.classList.contains('dl-overlay')) el.style.display = 'none'; });

      for (let idx = 0; idx < raporList.length; idx++) {
        const rapor = raporList[idx];
        dlProgress = idx + 1;
        dlCurrentName = rapor.siswa.nama_lengkap;
        const elId = `rapor-container-${rapor.siswa.id}`;
        const element = document.getElementById(elId);
        if (element) {
          const taClean = rapor.tahun_ajaran ? (rapor.tahun_ajaran.nama_tahun || '').replace(/\//g, '-') : activeTaName;
          const semClean = rapor.semester ? (rapor.semester.tipe_semester || 'Sem') : 'Sem';
          semCleanGlobal = semClean;
          const namaClean = rapor.siswa.nama_lengkap.replace(/\s+/g, '_');

          const origStyles = {
            padding: element.style.padding,
            margin: element.style.margin,
            boxShadow: element.style.boxShadow,
            width: element.style.width,
            maxWidth: element.style.maxWidth,
            minHeight: element.style.minHeight,
            height: element.style.height,
          };
          element.style.padding = '0';
          element.style.margin = '0';
          element.style.boxShadow = 'none';
          element.style.width = '210mm';
          element.style.maxWidth = 'none';
          element.style.minHeight = 'auto';
          element.style.height = 'auto';

          const opt = {
            margin: 0,
            filename: `${namaClean}_${semClean}_${taClean}.pdf`,
            image: { type: 'jpeg', quality: 1 },
            html2canvas: { scale: 2, useCORS: true, width: 794, windowWidth: 794 },
            jsPDF: { unit: 'mm', format: 'a4', orientation: 'portrait' }
          };

          const pdfBlob = await html2pdf().set(opt).from(element).outputPdf('blob');
          zip.file(opt.filename, pdfBlob);

          Object.assign(element.style, origStyles);
        }
      }

      noPrintEls.forEach(el => el.style.display = '');

      dlStage = 'zip';
      dlCurrentName = 'Membuat file ZIP...';
      
      const zipBlob = await zip.generateAsync({ type: 'blob' });
      const zipFilename = `Rapor_Masal_Diniyah_Kelas_${kelasId}_${semCleanGlobal}_${activeTaName}.zip`;
      saveAs(zipBlob, zipFilename);

      dlStage = 'done';
      dlCurrentName = zipFilename;
      await new Promise(r => setTimeout(r, 2000));

      toastStore.show('Berhasil menyimpan semua file PDF dalam satu file ZIP!', 'success');
    } catch (err) {
      console.error(err);
      toastStore.show('Terjadi kesalahan saat membuat ZIP PDF: ' + err.message, 'error');
    } finally {
      isDownloading = false;
      dlStage = '';
      document.querySelectorAll('.no-print').forEach(el => el.style.display = '');
    }
  }
</script>

<svelte:head>
  <title>Cetak Rapor Diniyah Masal - SIAKAD</title>
</svelte:head>

<div class="page-wrapper">
  <div class="print-actions no-print">
    <button type="button" class="btn-back" onclick={() => goto('/guru/rapor/diniyah')}>
      <Icon name="chevronLeft" size={16} /> Kembali
    </button>
    <button type="button" class="btn-print" onclick={() => window.print()} disabled={loading || !!error || raporList.length === 0}>
      🖨️ Cetak Rapor (Print)
    </button>
    <button type="button" class="btn-download" onclick={downloadSemuaPDF} disabled={loading || !!error || raporList.length === 0 || isDownloading}>
      {isDownloading ? '⏳ Memproses PDF...' : '📦 Download Semua PDF (.zip)'}
    </button>
  </div>

  {#if loading}
    <div class="loading-box">Memuat rapor diniyah...</div>
  {:else if error}
    <div class="error-box">{error}</div>
  {:else if raporList.length > 0}
    <!-- Edit Settings -->
    <div class="settings-box no-print">
      <h4 style="margin-top: 0;">Pengaturan Cetak (Tidak ikut terprint)</h4>
      <div class="settings-grid">
        <label>
          Kota:
          <input type="text" class="form-input" bind:value={customKota} placeholder="Contoh: Palangka Raya" />
        </label>
        <label>
          Tanggal Rapor:
          <input type="text" class="form-input" bind:value={customTanggalRapor} placeholder="Contoh: 21 Juni 2026" />
        </label>
        <label>
          Koordinator Diniyah:
          <input type="text" class="form-input" bind:value={customKoordinator} placeholder="Nama Koordinator Diniyah" />
        </label>
        <label>
          Kepala Sekolah:
          <input type="text" class="form-input" bind:value={customKepalaSekolah} placeholder="Nama Kepala Sekolah" />
        </label>
        <label>
          Ttd Kepala (Kanan):
          <div style="display: flex; gap: 0.4rem; align-items: center;">
            <input type="file" class="form-input" style="flex: 1; min-width: 0;" accept="image/*" onchange={handleTtdKepala} />
            {#if ttdKepala}
              <button type="button" class="btn-clear-ttd" onclick={clearTtdKepala}>Hapus</button>
            {/if}
          </div>
        </label>
        <label>
          Ukuran Ttd Kepala ({ttdKepalaSize}%):
          <input type="range" min="10" max="300" class="form-input" bind:value={ttdKepalaSize} />
        </label>
        <label>
          Ttd Koordinator (Kiri):
          <div style="display: flex; gap: 0.4rem; align-items: center;">
            <input type="file" class="form-input" style="flex: 1; min-width: 0;" accept="image/*" onchange={handleTtdMusyrif} />
            {#if ttdMusyrif}
              <button type="button" class="btn-clear-ttd" onclick={clearTtdMusyrif}>Hapus</button>
            {/if}
          </div>
        </label>
        <label>
          Ukuran Ttd Koordinator ({ttdMusyrifSize}%):
          <input type="range" min="10" max="300" class="form-input" bind:value={ttdMusyrifSize} />
        </label>
      </div>
    </div>

    <!-- Render all students -->
    {#each raporList as rapor}
      {@const groups = groupedMapel(rapor.mapel_nilai)}
      <!-- A4 Paper Container -->
      <div class="a4-container" id="rapor-container-{rapor.siswa.id}">
        <!-- Header -->
        <RaporKopHeader {...kopConfig} />

        <!-- Title -->
        <div class="title-section">
          <h3 class="title-main">LAPORAN HASIL PEMBELAJARAN</h3>
          <h4 class="title-sub">MATA PELAJARAN DINIYYAH</h4>
        </div>

        <!-- Student Info -->
        <RaporStudentForm
          nama={rapor.siswa?.nama_lengkap || '-'}
          nisNisn={formatNisNisn(rapor.siswa)}
          kelas={formatKelasLabel(rapor)}
          semester={formatSemesterLabel(rapor.semester, periodFallback.semesterLabel || '-')}
          tahunAjaran={formatTahunAjaranLabel(rapor.tahun_ajaran, periodFallback.tahunAjaranLabel || '-')}
        />

        <!-- Main Table -->
        <div class="table-container">
          <table class="rapor-table">
            <thead>
              <tr>
                <th rowspan="2" class="col-no-r">NO</th>
                <th rowspan="2" class="col-mapel">MATA PELAJARAN</th>
                <th colspan="2">HASIL UJIAN</th>
                <th colspan="2" class="arabic">نتائج التمرينات</th>
                <th rowspan="2" class="arabic col-mapel-arab">فنون</th>
                <th rowspan="2" class="arabic col-no-arab">رقم</th>
              </tr>
              <tr>
                <th class="col-angka">ANGKA</th>
                <th class="col-tulisan">TULISAN</th>
                <th class="arabic col-tulisan-arab">اللفظ</th>
                <th class="arabic col-angka-arab">الرقم</th>
              </tr>
            </thead>
            <tbody>
              <!-- Group A: TES TULIS -->
              {#if groups.tes_tulis.length > 0}
                <tr class="group-header">
                  <td class="text-center">A</td>
                  <td>TES TULIS</td>
                  <td></td><td></td><td></td><td></td>
                  <td class="arabic text-right" dir="rtl">الكتابة</td>
                  <td class="arabic text-center">أ</td>
                </tr>
                {#each groups.tes_tulis as mn, i (i)}
                  {@const nilai = mn.nilai ? Math.round(mn.nilai.nilai_rapor) : 0}
                  <tr>
                    <td class="text-center">{i + 1}</td>
                    <td>{mn.mapel?.nama_mapel || '-'}</td>
                    <td class="text-center">{nilai || '-'}</td>
                    <td>{nilai > 0 ? angkaTerbilang(nilai) : '-'}</td>
                    <td class="arabic text-right" dir="rtl"
                      >{nilai > 0 ? angkaTerbilangArab(nilai) : '-'}</td
                    >
                    <td class="arabic text-center">{nilai > 0 ? toArabicNumeral(nilai) : '-'}</td>
                    <td class="arabic text-right" dir="rtl">{mn.mapel?.nama_mapel_arab || '-'}</td>
                    <td class="arabic text-center">{toArabicNumeral(i + 1)}</td>
                  </tr>
                {/each}
              {/if}

              <!-- Group B: TES LISAN -->
              {#if groups.tes_lisan.length > 0}
                <tr class="group-header">
                  <td class="text-center">B</td>
                  <td>TES LISAN</td>
                  <td></td><td></td><td></td><td></td>
                  <td class="arabic text-right" dir="rtl">الشفوية</td>
                  <td class="arabic text-center">ب</td>
                </tr>
                {#each groups.tes_lisan as mn, i (i)}
                  {@const nilai = mn.nilai ? Math.round(mn.nilai.nilai_rapor) : 0}
                  <tr>
                    <td class="text-center">{i + 1}</td>
                    <td>{mn.mapel?.nama_mapel || '-'}</td>
                    <td class="text-center">{nilai || '-'}</td>
                    <td>{nilai > 0 ? angkaTerbilang(nilai) : '-'}</td>
                    <td class="arabic text-right" dir="rtl"
                      >{nilai > 0 ? angkaTerbilangArab(nilai) : '-'}</td
                    >
                    <td class="arabic text-center">{nilai > 0 ? toArabicNumeral(nilai) : '-'}</td>
                    <td class="arabic text-right" dir="rtl">{mn.mapel?.nama_mapel_arab || '-'}</td>
                    <td class="arabic text-center">{toArabicNumeral(i + 1)}</td>
                  </tr>
                {/each}
              {/if}

              <!-- Fill remaining empty rows up to 8 -->
              {#each Array(Math.max(0, 8 - (groups.tes_tulis.length + groups.tes_lisan.length + (groups.tes_tulis.length > 0 ? 1 : 0) + (groups.tes_lisan.length > 0 ? 1 : 0)))) as _, i (i)}
                <tr>
                  <td class="text-center"
                    >{groups.tes_tulis.length + groups.tes_lisan.length + i + 1}</td
                  >
                  <td></td><td></td><td></td><td></td><td></td><td></td>
                  <td class="arabic text-center"
                    >{toArabicNumeral(
                      groups.tes_tulis.length + groups.tes_lisan.length + i + 1
                    )}</td
                  >
                </tr>
              {/each}
            </tbody>
          </table>
        </div>

        <!-- Catatan -->
        <div class="catatan-box">
          <p class="catatan-label">CATATAN:</p>
          <p class="catatan-content">{rapor.catatan || '-'}</p>
        </div>

        <!-- Signatures -->
        <RaporSignatures
          variant="full"
          fontSize="14px"
          paddingX="12px"
          cellPaddingX="10px"
          marginTop="32px"
          sigSpaceHeight="80px"
          leftTitle="Koordinator Diniyah"
          leftName={customKoordinator || '____________________'}
          leftTtd={ttdMusyrif}
          leftTtdAlt="Ttd Musyrif"
          leftTtdSize={ttdMusyrifSize}
          rightKota={customKota}
          rightTanggal={customTanggalRapor}
          rightTitle="Kepala Sekolah"
          rightName={customKepalaSekolah || '____________________'}
          rightTtd={ttdKepala}
          rightTtdAlt="Ttd Kepala"
          rightTtdSize={ttdKepalaSize}
        />
      </div>
      <div class="page-break" style="page-break-after: always;"></div>
    {/each}
  {:else}
    <div class="error-box">Data rapor masal kosong.</div>
  {/if}
</div>

<!-- Download Progress Overlay -->
{#if isDownloading}
  <div class="dl-overlay no-print">
    <div class="dl-modal">
      <div class="dl-icon">
        {#if dlStage === 'done'}
          <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="#10b981" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/></svg>
        {:else}
          <div class="dl-spinner"></div>
        {/if}
      </div>
      <h3 class="dl-title">
        {#if dlStage === 'done'}
          Download Selesai! ✅
        {:else if dlStage === 'zip'}
          Membuat file ZIP...
        {:else}
          Menyiapkan PDF...
        {/if}
      </h3>
      <p class="dl-subtitle">
        {#if dlStage === 'pdf'}
          Memproses rapor <strong>{dlCurrentName}</strong>
        {:else if dlStage === 'zip'}
          Menggabungkan {dlTotal} file PDF menjadi satu file ZIP
        {:else if dlStage === 'done'}
          File <strong>{dlCurrentName}</strong> berhasil diunduh
        {/if}
      </p>
      {#if dlStage === 'pdf'}
        <div class="dl-progress-wrap">
          <div class="dl-progress-bar" style="width: {(dlProgress / dlTotal) * 100}%"></div>
        </div>
        <p class="dl-progress-text">{dlProgress} / {dlTotal} siswa ({Math.round((dlProgress / dlTotal) * 100)}%)</p>
      {:else if dlStage === 'zip'}
        <div class="dl-progress-wrap">
          <div class="dl-progress-bar dl-progress-indeterminate"></div>
        </div>
      {/if}
    </div>
  </div>
{/if}

<style>
  @import url('https://fonts.googleapis.com/css2?family=Amiri:wght@400;700&display=swap');

  :global(html),
    :global(body) {
    background-color: #f3f4f6;
  }

  .arabic {
    font-family: 'Amiri', 'Traditional Arabic', serif;
    font-size: 16px !important;
    line-height: 1.2 !important;
  }

  :root {
    --print-width: 210mm;
    --print-height: 297mm;
  }

  @media print {
    :global(html),
    :global(body) {
      background-color: white !important;
      margin: 0;
      padding: 0;
      -webkit-print-color-adjust: exact;
      print-color-adjust: exact;
    }
    .no-print {
      display: none !important;
    }
    .page-wrapper {
      padding: 0 !important;
      margin: 0 !important;
    }
    .table-container {
      overflow: visible !important;
      overflow-x: visible !important;
    }
    .a4-container {
      box-shadow: none !important;
      margin: 0 !important;
      padding: 0 !important;
      width: 100% !important;
      max-width: none !important;
    }
  }

  @page {
    size: A4;
    margin: 1cm;
  }

  .page-wrapper {
    padding: 2rem 0;
  }

  .print-actions {
    display: flex;
    justify-content: center;
    flex-wrap: wrap;
    gap: 1rem;
    align-items: center;
    max-width: 210mm;
    margin: 0 auto 1.5rem;
    padding: 0 0.75rem;
  }

  .btn-clear-ttd {
    background: #fee2e2;
    color: #b91c1c;
    border: 1px solid #fecaca;
    border-radius: 6px;
    padding: 0.45rem 0.65rem;
    font-size: 0.78rem;
    font-weight: 700;
    cursor: pointer;
    white-space: nowrap;
  }
  .btn-clear-ttd:hover {
    background: #fecaca;
  }

  .settings-box {
    max-width: 210mm;
    margin: 0 auto 1.5rem;
    background: white;
    padding: 1rem;
    border-radius: 8px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);
    border: 1px solid #e2e8f0;
  }
  .settings-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 1rem;
  }
  .settings-grid label {
    display: flex;
    flex-direction: column;
    font-size: 0.85rem;
    font-weight: 600;
    color: #475569;
    gap: 0.25rem;
  }
  .form-input {
    padding: 0.5rem;
    border: 1px solid #cbd5e1;
    border-radius: 6px;
    font-family: inherit;
  }

  .btn-back {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    background: #4b5563;
    color: white;
    border: none;
    border-radius: 8px;
    padding: 0.6rem 1.5rem;
    font-weight: 700;
    font-size: 0.95rem;
    cursor: pointer;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    transition: all 0.2s;
  }
  .btn-back:hover {
    background: #374151;
  }

  .btn-print {
    background: #2563eb;
    color: white;
    border: none;
    border-radius: 8px;
    padding: 0.6rem 1.5rem;
    font-weight: 700;
    font-size: 0.95rem;
    cursor: pointer;
    box-shadow: 0 4px 12px rgba(37, 99, 235, 0.3);
    transition: all 0.2s;
  }
  .btn-print:hover {
    background: #1d4ed8;
  }

  .btn-download {
    background: #10b981;
    color: white;
    border: none;
    border-radius: 8px;
    padding: 0.6rem 1.5rem;
    font-weight: 700;
    font-size: 0.95rem;
    cursor: pointer;
    box-shadow: 0 4px 12px rgba(16, 185, 129, 0.3);
    transition: all 0.2s;
  }
  .btn-download:hover:not(:disabled) {
    background: #059669;
  }
  .btn-download:disabled {
    background: #94a3b8;
    cursor: not-allowed;
    box-shadow: none;
  }

  .a4-container {
    background: white;
    position: relative;
    width: 100%;
    max-width: 210mm;
    min-height: auto !important;
    height: auto !important;
    margin: 0 auto;
    padding: 1cm !important;
    box-sizing: border-box;
    box-shadow: 0 8px 30px rgba(0, 0, 0, 0.12);
    font-family: Arial, Helvetica, sans-serif;
    font-size: 14px;
    color: black;
  }

  .report-header {
    text-align: center;
    margin-bottom: 1.5rem;
  }

  .report-title {
    margin-bottom: 0.25rem;
  }

  .title-section {
    text-align: center;
    margin-bottom: 24px;
  }
  .title-main {
    font-weight: 700;
    font-size: 16px;
    text-decoration: underline;
    text-underline-offset: 4px;
    margin: 0;
  }
  .title-sub {
    font-weight: 700;
    font-size: 16px;
    margin-top: 4px;
    margin-bottom: 0;
  }

  .table-container {
  }

  .rapor-table {
    width: 99.8%;
    border-collapse: collapse;
    font-size: 12px;
  }

  .rapor-table th,
  .rapor-table td {
    border: 1px solid black;
    padding: 2px 4px;
    vertical-align: middle;
  }

  .rapor-table th {
    font-weight: 700;
    text-align: center;
  }

  .col-no-r {
    width: 32px;
  }
  .col-mapel {
    width: 200px;
  }
  .col-angka {
    width: 60px;
  }
  .col-tulisan {
    width: 185px;
  }
  .col-tulisan-arab {
    width: 110px;
  }
  .col-angka-arab {
    width: 50px;
  }
  .col-mapel-arab {
    width: 135px;
  }
  .col-no-arab {
    width: 32px;
  }

  .text-center {
    text-align: center;
  }
  .text-right {
    text-align: right;
  }

  .group-header {
    font-weight: 700;
    background: #f9fafb;
  }
  @media print {
    .group-header {
      background: transparent;
    }
  }

  .catatan-box {
    margin-top: 16px;
    border: 1px solid black;
    padding: 8px;
    min-height: 64px;
  }
  .catatan-label {
    font-weight: 700;
    font-size: 14px;
    margin: 0 0 4px 0;
  }
  .catatan-content {
    margin: 0;
    font-size: 13px;
    white-space: pre-wrap;
    line-height: 1.4;
  }

  .loading-box {
    padding: 3rem;
    text-align: center;
    color: #64748b;
    border: 1px dashed #cbd5e1;
    border-radius: 8px;
    background: #f8fafc;
    max-width: 400px;
    margin: 100px auto;
  }
  .error-box {
    padding: 1.5rem;
    text-align: center;
    color: #dc2626;
    background: #fef2f2;
    border: 1px solid #fecaca;
    border-radius: 8px;
    max-width: 400px;
    margin: 100px auto;
  }
  /* Download Progress Overlay */
  .dl-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.6);
    backdrop-filter: blur(6px);
    z-index: 99999;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .dl-modal {
    background: white;
    border-radius: 20px;
    padding: 2.5rem 3rem;
    max-width: 420px;
    width: 90%;
    text-align: center;
    box-shadow: 0 25px 60px rgba(0, 0, 0, 0.3);
    animation: dlSlideUp 0.3s ease-out;
  }
  @keyframes dlSlideUp {
    from { opacity: 0; transform: translateY(30px) scale(0.95); }
    to { opacity: 1; transform: translateY(0) scale(1); }
  }
  .dl-icon {
    margin-bottom: 1.25rem;
    display: flex;
    justify-content: center;
  }
  .dl-spinner {
    width: 48px;
    height: 48px;
    border: 4px solid #e2e8f0;
    border-top-color: #6366f1;
    border-radius: 50%;
    animation: dlSpin 0.8s linear infinite;
  }
  @keyframes dlSpin {
    to { transform: rotate(360deg); }
  }
  .dl-title {
    font-size: 1.25rem;
    font-weight: 700;
    color: #1e293b;
    margin: 0 0 0.5rem;
  }
  .dl-subtitle {
    font-size: 0.9rem;
    color: #64748b;
    margin: 0 0 1.25rem;
    line-height: 1.5;
  }
  .dl-subtitle strong {
    color: #334155;
  }
  .dl-progress-wrap {
    width: 100%;
    height: 10px;
    background: #e2e8f0;
    border-radius: 999px;
    overflow: hidden;
  }
  .dl-progress-bar {
    height: 100%;
    background: linear-gradient(90deg, #6366f1, #8b5cf6);
    border-radius: 999px;
    transition: width 0.4s ease;
  }
  .dl-progress-indeterminate {
    width: 40% !important;
    animation: dlIndeterminate 1.5s ease-in-out infinite;
  }
  @keyframes dlIndeterminate {
    0% { transform: translateX(-100%); }
    100% { transform: translateX(350%); }
  }
  .dl-progress-text {
    font-size: 0.8rem;
    color: #94a3b8;
    margin: 0.75rem 0 0;
    font-weight: 600;
  }

</style>
