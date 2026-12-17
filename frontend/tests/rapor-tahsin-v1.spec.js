import { test, expect } from '@playwright/test';

const CLASSES = [
  { id: 10, tingkat: 'VII', nama_kelas: 'VII (Tujuh)', rombel: 'A', jumlah_siswa: 2 }
];

const STUDENTS = [
  { id: 33, nama_lengkap: 'Abas Akbar', nis: '2026001', nisn: '0131111111' },
  { id: 34, nama_lengkap: 'Abbas', nis: '2026002', nisn: '0134786741' }
];

const INDIKATOR_LIST = [
  { id: 101, jilid: 3, kode: 'J3.1', indikator: 'Membaca huruf bersukun', bobot_persen: 50, urutan: 1 },
  { id: 102, jilid: 3, kode: 'J3.2', indikator: 'Membaca mad thabi\'i', bobot_persen: 50, urutan: 2 }
];

const KRITERIA_ALQURAN = [
  { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa' },
  { min: 80, max: 89, arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik' },
  { min: 70, max: 79, arab: 'جَيِّد', indo: 'Baik' },
  { min: 60, max: 69, arab: 'مَقْبُول', indo: 'Cukup' },
  { min: 0, max: 59, arab: 'رَاسِب', indo: 'Mengulang' }
];

const JILID_LIST = [
  { id: 3, jilid: 3, nama_jilid: 'Jilid 3', fokus: 'Mad Thabi\'i', kriteria_kelulusan: 'Lancar' }
];

function makeSekolah(fitur) {
  return {
    id: 1,
    nama_sekolah: 'SMP Islam Imam Nawawi Palangkaraya',
    jenjang: 'SMP',
    alamat: 'Jl. Tjilik Riwut KM 8',
    kepala_sekolah: 'M. HUSAINI, S.Pd.I.',
    fitur: JSON.stringify(fitur)
  };
}

async function setupTahsinMocks(
  page,
  {
    fitur = ['input_tahsin', 'paket_alquran', 'cetak_rapor'],
    withGuruStorage = true,
    v1SingleData = true,
    v1MasalData = true,
    v2MasalScore = null,
    existingCatatan = []
  } = {}
) {
  const requests = [];
  const savedPayloads = [];

  if (withGuruStorage) {
    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'admin');
      localStorage.setItem('siakad_active_sekolah_id', '1');
      localStorage.setItem('siakad_active_sekolah_name', 'SMP Islam Imam Nawawi Palangkaraya');
      localStorage.setItem('siakad_active_ta_id', '2');
      localStorage.setItem('siakad_active_sem_id', '3');
      localStorage.setItem('siakad_active_ta_name', '2026/2027 - Ganjil');
    });
  }

  await page.route('http://localhost:8080/api/**', async (route) => {
    const url = route.request().url();
    requests.push(url);
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) return json({ id: 1, role: 'admin', nama: 'Guru Tahsin', email: 'guru@siakad.com' });
    if (url.includes('/api/sekolah?')) return json({ data: [makeSekolah(fitur)] });
    if (url.includes('/api/guru/tahun-ajaran')) {
      return json([
        {
          id: 2,
          nama_tahun: '2026/2027',
          status: 'Active',
          semesters: [{ id: 3, nama_semester: 'Ganjil', tipe_semester: 'Ganjil', status_aktif: true }]
        }
      ]);
    }
    if (/\/api\/guru\/sekolah\/1\/kelas(\?|$)/.test(url)) return json(CLASSES);
    if (url.includes('/konfigurasi-nilai-tahfiz')) {
      return json({
        tahsin_skor_min: 1,
        tahsin_skor_maks: v2MasalScore !== null ? 100 : 5,
        kriteria_penilaian: KRITERIA_ALQURAN
      });
    }
    if (/\/api\/guru\/kelas\/10\/siswa(\?|$)/.test(url)) return json({ data: STUDENTS });
    if (url.includes('/api/guru/catatan-rapor') && route.request().method() === 'POST') {
      savedPayloads.push(JSON.parse(route.request().postData() || '{}'));
      return json({ status: 'success', message: 'Catatan berhasil disimpan' });
    }
    if (url.includes('/catatan-rapor')) return json({ catatan: url.includes('/kelas/') ? existingCatatan : '' });

    // Backend real behavior: V2 returns HTTP 200 OK with nilai: null when no V2 data exists
    if (url.includes('/nilai-tahsin-v2')) {
      return json({
        siswa: STUDENTS[0],
        sekolah: makeSekolah(fitur),
        kelas: CLASSES[0],
        riwayat: { rombel: 'A' },
        tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
        semester: { id: 3, tipe_semester: 'Ganjil' },
        nilai: null,
        details: [],
        indikator_list: INDIKATOR_LIST,
        jilid_list: JILID_LIST
      });
    }

    if (url.includes('/nilai-tahsin')) {
      return json({
        siswa: STUDENTS[0],
        sekolah: makeSekolah(fitur),
        kelas: CLASSES[0],
        riwayat: { rombel: 'A' },
        tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
        semester: { id: 3, tipe_semester: 'Ganjil' },
        skor_min: 1,
        skor_maks: 5,
        kriteria_penilaian: KRITERIA_ALQURAN,
        nilai: v1SingleData ? { id: 10, siswa_id: 33, jilid: 3, total_bobot: 100, nilai_akhir: 90, predikat: 'مُمْتَاز', catatan: '' } : null,
        details: v1SingleData
          ? [
              { id: 1, jilid: 3, kode: 'J3.1', indikator: 'Membaca huruf bersukun', skor_min: 1, skor_maks: 5, bobot_persen: 50, nilai: 5 },
              { id: 2, jilid: 3, kode: 'J3.2', indikator: 'Membaca mad thabi\'i', skor_min: 1, skor_maks: 5, bobot_persen: 50, nilai: 4 }
            ]
          : [],
        indikator_list: INDIKATOR_LIST,
        jilid_list: JILID_LIST
      });
    }

    if (url.includes('/tahsin-masal') || url.includes('/tahsin-v2-masal')) {
      if (v2MasalScore !== null) {
        return json([
          {
            siswa: STUDENTS[0],
            sekolah: makeSekolah(fitur),
            kelas: CLASSES[0],
            riwayat: { rombel: 'A' },
            tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
            semester: { id: 3, tipe_semester: 'Ganjil' },
            skor_min: 1,
            skor_maks: 100,
            kriteria_penilaian: KRITERIA_ALQURAN,
            nilai: { id: 20, siswa_id: 33, jilid: 3, total_bobot: 100, nilai_akhir: v2MasalScore, predikat: 'رَاسِب' },
            details: [
              { jilid: 3, kode: 'J3.1', skor_min: 1, skor_maks: 100, bobot_persen: 50, nilai: v2MasalScore },
              { jilid: 3, kode: 'J3.2', skor_min: 1, skor_maks: 100, bobot_persen: 50, nilai: v2MasalScore }
            ],
            indikator_list: INDIKATOR_LIST
          },
          {
            siswa: STUDENTS[1],
            sekolah: makeSekolah(fitur),
            kelas: CLASSES[0],
            riwayat: { rombel: 'A' },
            tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
            semester: { id: 3, tipe_semester: 'Ganjil' },
            skor_min: 1,
            skor_maks: 100,
            kriteria_penilaian: KRITERIA_ALQURAN,
            nilai: null,
            details: [],
            indikator_list: INDIKATOR_LIST
          }
        ]);
      }
      if (!v1MasalData) {
        return json(
          STUDENTS.map((s) => ({
            siswa: s,
            sekolah: makeSekolah(fitur),
            kelas: CLASSES[0],
            riwayat: { rombel: 'A' },
            tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
            semester: { id: 3, tipe_semester: 'Ganjil' },
            skor_min: 1,
            skor_maks: 5,
            kriteria_penilaian: KRITERIA_ALQURAN,
            nilai: null,
            details: [],
            indikator_list: INDIKATOR_LIST
          }))
        );
      }
    }

    if (url.includes('/tahsin-masal')) {
      return json([
        {
          siswa: STUDENTS[0],
          sekolah: makeSekolah(fitur),
          kelas: CLASSES[0],
          riwayat: { rombel: 'A' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          skor_min: 1,
          skor_maks: 5,
          kriteria_penilaian: KRITERIA_ALQURAN,
          nilai: v1MasalData ? { id: 10, siswa_id: 33, jilid: 3, total_bobot: 100, nilai_akhir: 90, predikat: 'مُمْتَاز' } : null,
          details: v1MasalData
            ? [
                { jilid: 3, kode: 'J3.1', skor_min: 1, skor_maks: 5, bobot_persen: 50, nilai: 5 },
                { jilid: 3, kode: 'J3.2', skor_min: 1, skor_maks: 5, bobot_persen: 50, nilai: 4 }
              ]
            : [],
          indikator_list: INDIKATOR_LIST
        },
        {
          siswa: STUDENTS[1],
          sekolah: makeSekolah(fitur),
          kelas: CLASSES[0],
          riwayat: { rombel: 'A' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          skor_min: 1,
          skor_maks: 5,
          kriteria_penilaian: KRITERIA_ALQURAN,
          nilai: null,
          details: [],
          indikator_list: INDIKATOR_LIST
        }
      ]);
    }

    return json([]);
  });

  requests.savedPayloads = savedPayloads;
  return requests;
}

test.describe('Rapor Ujian Tahsin ternormalisasi 0-100 & predikat Arab (skala input 1-5 maupun 1-100)', () => {
  test('Browser /guru/rapor/tahsin memuat status V1 walaupun V2 mengembalikan 200 nilai null', async ({ page }) => {
    const requests = await setupTahsinMocks(page);

    await page.goto('/guru/rapor/tahsin');
    await page.locator('.kelas-card').first().click();

    await expect(page.locator('.siswa-card', { hasText: 'Abas Akbar' })).toContainText('Iqro 3');
    await expect(page.locator('.siswa-card', { hasText: 'Abas Akbar' })).toContainText('Nilai: 90');
    await expect(page.locator('.siswa-card', { hasText: 'Abbas' })).toContainText('Belum Ujian');

    await page.getByLabel('Hanya tampilkan siswa yang telah dinilai').check();
    await expect(page.locator('.siswa-card')).toHaveCount(1);
    expect(requests.some((u) => u.includes('/tahsin-masal'))).toBe(true);
  });

  test('Cetak satuan /guru/rapor/tahsin/33 menampilkan nilai 0-100, predikat Arab & kriteria Al-Quran', async ({ page }) => {
    const requests = await setupTahsinMocks(page, { withGuruStorage: false });

    await page.goto('/guru/rapor/tahsin/33?sekolah_id=1');

    await expect(page.locator('.a4-container')).toBeVisible();
    await expect(page.locator('.a4-container')).toContainText('Abas Akbar');
    await expect(page.locator('.a4-container')).toContainText('IQRO DIUJIKAN');
    await expect(page.locator('.a4-container')).toContainText('Jilid 3');
    await expect(page.locator('.rapor-table')).toContainText('TOTAL POIN');
    await expect(page.locator('.rapor-table')).toContainText('9');
    await expect(page.locator('.rapor-table')).toContainText('90');
    await expect(page.locator('.rapor-table')).toContainText('مُمْتَاز');
    await expect(page.locator('.rapor-table')).not.toContainText(/bobot|%/i);
    await expect(page.locator('.a4-container')).toContainText('Kriteria Penilaian Rapor');
    expect(requests.some((u) => u.includes('/nilai-tahsin?'))).toBe(true);

    // Print safety check: container keeps internal safe padding even when Chrome Margins=None overrides @page
    await page.setViewportSize({ width: 794, height: 1123 });
    await page.emulateMedia({ media: 'print' });
    const printLayout = await page.evaluate(() => {
      const a4 = document.querySelector('.a4-container');
      const style = a4 ? getComputedStyle(a4) : null;
      return {
        docScrollW: document.documentElement.scrollWidth,
        innerW: window.innerWidth,
        padLeft: style ? parseFloat(style.paddingLeft) : 0,
        padRight: style ? parseFloat(style.paddingRight) : 0,
        padTop: style ? parseFloat(style.paddingTop) : 0
      };
    });
    expect(printLayout.padLeft).toBeGreaterThanOrEqual(24);
    expect(printLayout.padRight).toBeGreaterThanOrEqual(24);
    expect(printLayout.padTop).toBeGreaterThanOrEqual(24);
    expect(printLayout.docScrollW).toBeLessThanOrEqual(printLayout.innerW);
  });

  test('Cetak masal /guru/rapor/tahsin/kelas/10/masal menampilkan nilai 0-100 & predikat Arab', async ({ page }) => {
    const requests = await setupTahsinMocks(page, { withGuruStorage: false });

    await page.goto('/guru/rapor/tahsin/kelas/10/masal?sekolah_id=1&rombel=A');

    await expect(page.locator('.filter-toggle')).toContainText('Hanya cetak siswa yang telah dinilai (1 dari 2 siswa)');
    await expect(page.locator('.a4-container')).toHaveCount(1);
    await expect(page.locator('.a4-container').first()).toContainText('Abas Akbar');
    await expect(page.locator('.rapor-table').first()).toContainText('9');
    await expect(page.locator('.rapor-table').first()).toContainText('90');
    await expect(page.locator('.rapor-table').first()).toContainText('مُمْتَاز');
    await expect(page.locator('.rapor-table').first()).not.toContainText(/bobot|%/i);
    expect(requests.some((u) => u.includes('/tahsin-masal?'))).toBe(true);

    await page.setViewportSize({ width: 794, height: 1123 });
    await page.emulateMedia({ media: 'print' });
    const printLayout = await page.evaluate(() => {
      const a4 = document.querySelector('.a4-container');
      const style = a4 ? getComputedStyle(a4) : null;
      return {
        docScrollW: document.documentElement.scrollWidth,
        innerW: window.innerWidth,
        padLeft: style ? parseFloat(style.paddingLeft) : 0,
        padRight: style ? parseFloat(style.paddingRight) : 0
      };
    });
    expect(printLayout.padLeft).toBeGreaterThanOrEqual(24);
    expect(printLayout.padRight).toBeGreaterThanOrEqual(24);
    expect(printLayout.docScrollW).toBeLessThanOrEqual(printLayout.innerW);
  });

  test('Catatan masal Tahsin skala 1-5 menghitung nilai 0-100 dan predikat Arab, tanpa auto-generate', async ({ page }) => {
    await setupTahsinMocks(page);

    await page.goto('/guru/rapor/tahsin/kelas/10/catatan-masal?sekolah_id=1&rombel=A');

    await expect(page.getByRole('button', { name: /Generate Catatan Otomatis/i })).toHaveCount(0);
    await expect(page.locator('.info-banner')).toContainText('sementara dinonaktifkan');

    const row = page.locator('tbody tr', { hasText: 'Abas Akbar' });
    await expect(row).toContainText('Jilid 3');
    await expect(row).toContainText('90');
    await expect(row).toContainText('مُمْتَاز');
    await expect(row.locator('textarea')).toHaveValue('');

    await row.locator('textarea').fill('Catatan manual sementara');
    await page.getByRole('button', { name: /Kosongkan Catatan/i }).click();
    await page.getByRole('button', { name: 'Ya, Kosongkan' }).click();
    await expect(row.locator('textarea')).toHaveValue('');
  });

  test('Catatan masal Tahsin skala 1-100 nilai 4 mendapat predikat Arab رَاسِب & tetap kosong default', async ({ page }) => {
    await setupTahsinMocks(page, {
      fitur: ['input_tahsin_v2', 'paket_alquran', 'cetak_rapor'],
      v2MasalScore: 4
    });

    await page.goto('/guru/rapor/tahsin/kelas/10/catatan-masal?sekolah_id=1&rombel=A');

    await expect(page.getByRole('button', { name: /Generate Catatan Otomatis/i })).toHaveCount(0);

    const row = page.locator('tbody tr', { hasText: 'Abas Akbar' });
    await expect(row).toContainText('4');
    await expect(row).toContainText('رَاسِب');
    await expect(row.locator('textarea')).toHaveValue('');
  });

  test('Catatan masal Tahsin mendukung simpan per siswa dan Simpan Perubahan hanya mengirim baris yang diubah tanpa redirect', async ({
    page
  }) => {
    const requests = await setupTahsinMocks(page, {
      existingCatatan: [{ siswa_id: 34, catatan: 'Catatan guru partner tidak boleh tertimpa' }]
    });

    await page.goto('/guru/rapor/tahsin/kelas/10/catatan-masal?sekolah_id=1&rombel=A&tahun_ajaran_id=2&semester_id=3');

    const rowAbas = page.locator('tbody tr', { hasText: 'Abas Akbar' });
    const rowAbbas = page.locator('tbody tr', { hasText: 'Abbas' });

    await expect(rowAbbas.locator('textarea')).toHaveValue('Catatan guru partner tidak boleh tertimpa');
    await expect(rowAbas.getByRole('button', { name: /^Simpan$/i })).toBeDisabled();
    await expect(page.getByRole('button', { name: /^Simpan Perubahan$/i })).toBeDisabled();

    // Simpan per siswa untuk Abas Akbar saja
    await rowAbas.locator('textarea').fill('Bacaan Jilid 3 sangat lancar');
    await expect(rowAbas.getByRole('button', { name: /^Simpan$/i })).toBeEnabled();
    await rowAbas.getByRole('button', { name: /^Simpan$/i }).click();

    await expect.poll(() => requests.savedPayloads.length).toBe(1);
    expect(requests.savedPayloads[0]).toMatchObject({
      sekolah_id: 1,
      tahun_ajaran_id: 2,
      semester_id: 3,
      jenis_rapor: 'tahsin',
      data: [{ siswa_id: 33, catatan: 'Bacaan Jilid 3 sangat lancar' }]
    });

    // Tetap di halaman (tidak redirect) setelah menunggu >1 detik & status row kembali Tersimpan
    await page.waitForTimeout(1000);
    await expect(page).toHaveURL(/\/guru\/rapor\/tahsin\/kelas\/10\/catatan-masal/);
    await expect(rowAbas).toContainText('Tersimpan');
    await expect(rowAbas.getByRole('button', { name: /^Simpan$/i })).toBeDisabled();

    // Edit ulang Abas saja -> tombol header mengirim hanya baris dirty (bukan Abbas)
    await rowAbas.locator('textarea').fill('Bacaan Jilid 3 mutqin');
    const saveAllBtn = page.getByRole('button', { name: /Simpan Perubahan \(1\)/i });
    await expect(saveAllBtn).toBeEnabled();
    await saveAllBtn.click();

    await expect.poll(() => requests.savedPayloads.length).toBe(2);
    expect(requests.savedPayloads[1].data).toEqual([
      { siswa_id: 33, catatan: 'Bacaan Jilid 3 mutqin' }
    ]);
    await expect(rowAbbas.locator('textarea')).toHaveValue('Catatan guru partner tidak boleh tertimpa');
  });
});
