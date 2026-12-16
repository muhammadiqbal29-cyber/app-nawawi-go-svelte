import { test, expect } from '@playwright/test';

const CLASSES = [
  { id: 10, tingkat: 'VII', nama_kelas: 'VII (Tujuh)', rombel: 'A', jumlah_siswa: 3 }
];

const STUDENTS = [
  { id: 33, nama_lengkap: 'Abas Akbar', nisn: '' },
  { id: 34, nama_lengkap: 'Abbas', nisn: '0134786741' },
  { id: 35, nama_lengkap: 'Abdul Jalil Al-Ghifari', nisn: '0136489019' }
];

async function setupGuruRaporMocks(page, { fitur = ['input_tahsin', 'input_diniyah', 'input_keseharian', 'input_tahfiz', 'input_tasmi', 'cetak_rapor'] } = {}) {
  await page.addInitScript(() => {
    localStorage.setItem('siakad_role', 'admin');
    localStorage.setItem('siakad_active_sekolah_id', '1');
    localStorage.setItem('siakad_active_sekolah_name', 'SMP Islam Imam Nawawi Palangkaraya');
    localStorage.setItem('siakad_active_ta_id', '2');
    localStorage.setItem('siakad_active_sem_id', '3');
    localStorage.setItem('siakad_active_ta_name', '2026/2027 - Ganjil');
  });

  await page.route('http://localhost:8080/api/**', async (route) => {
    const req = route.request();
    const url = req.url();
    const parsedUrl = new URL(url);
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) return json({ id: 1, role: 'admin', nama: 'Muhammad Iqbal', email: 'iqbal@siakad.com' });
    if (url.includes('/api/sekolah?')) {
      return json({
        data: [
          {
            id: 1,
            nama_sekolah: 'SMP Islam Imam Nawawi Palangkaraya',
            jenjang: 'SMP',
            alamat: 'Palangka Raya',
            fitur: JSON.stringify(fitur)
          }
        ]
      });
    }
    if (url.includes('/api/guru/tahun-ajaran')) {
      return json([
        {
          id: 2,
          nama_tahun: '2026/2027',
          status: 'Active',
          semesters: [{ id: 3, tipe_semester: 'Ganjil', status_aktif: true }]
        }
      ]);
    }
    if (/\/api\/guru\/sekolah\/1\/kelas(\?|$)/.test(url)) {
      return json(CLASSES);
    }
    if (/\/api\/guru\/kelas\/10\/siswa(\?|$)/.test(url)) {
      return json({ data: STUDENTS });
    }

    if (url.includes('/api/guru/kelas/10/tahsin-v2-masal') || url.includes('/api/guru/kelas/10/tahsin-masal')) {
      return json([
        {
          siswa: STUDENTS[0],
          nilai: { jilid: 6, nilai_akhir: 20 },
          details: [{ kode: 'ind1', nilai: 20 }],
          indikator_list: [{ jilid: 6, kode: 'ind1', urutan: 1 }]
        },
        { siswa: STUDENTS[1], nilai: null, details: [], indikator_list: [] },
        { siswa: STUDENTS[2], nilai: null, details: [], indikator_list: [] }
      ]);
    }

    if (url.includes('/api/guru/kelas/10/rapor-diniyah-masal')) {
      return json([
        {
          siswa: STUDENTS[0],
          mapel_nilai: [
            { mapel: { id: 1, nama: 'Fiqih' }, nilai: { nilai_rapor: 90 } },
            { mapel: { id: 2, nama: 'Aqidah' }, nilai: { nilai_rapor: 85 } }
          ]
        },
        {
          siswa: STUDENTS[1],
          mapel_nilai: [
            { mapel: { id: 1, nama: 'Fiqih' }, nilai: null },
            { mapel: { id: 2, nama: 'Aqidah' }, nilai: null }
          ]
        },
        { siswa: STUDENTS[2], mapel_nilai: [] }
      ]);
    }

    if (url.includes('/api/guru/kelas/10/keseharian-masal')) {
      return json([
        {
          siswa: STUDENTS[0],
          indikators: [
            { id: 1, nama: 'Sholat Berjamaah' },
            { id: 2, nama: 'Kebersihan' }
          ],
          rekaps: [
            { indikator_id: 1, poin_akhir: 95 },
            { indikator_id: 2, poin_akhir: 90 }
          ],
          pelanggaran: [],
          iqob: []
        },
        { siswa: STUDENTS[1], indikators: [{ id: 1, nama: 'Sholat Berjamaah' }], rekaps: [], pelanggaran: [], iqob: [] },
        { siswa: STUDENTS[2], indikators: [{ id: 1, nama: 'Sholat Berjamaah' }], rekaps: [], pelanggaran: [], iqob: [] }
      ]);
    }

    if (url.includes('/api/guru/kelas/10/tahfiz-v2-masal') || url.includes('/api/guru/kelas/10/tahfiz-masal')) {
      const jenis = parsedUrl.searchParams.get('jenis_penilaian') || 'semester';
      const score = jenis === 'kelulusan' ? 91 : 88;
      return json([
        {
          siswa: STUDENTS[0],
          nilai: { siswa_id: 33, juz_yang_diujikan: '30', nilai_akhir: score },
          details: [{ juz: 30, nama_materi: 'An-Naba', total_poin: 24 }]
        },
        { siswa: STUDENTS[1], nilai: null, details: [] },
        { siswa: STUDENTS[2], nilai: null, details: [] }
      ]);
    }

    if (url.includes('/api/guru/kelas/10/rekap-tasmi-v2') || url.includes('/api/guru/kelas/10/rekap-tasmi')) {
      return json({
        rekap: [
          { siswa_id: 33, tahun_ajaran_id: 2, semester_id: 3, tahap: 2, nilai_akhir: 94 },
          { siswa_id: 33, tahun_ajaran_id: 1, semester_id: 1, tahap: 1, nilai_akhir: 86 }
        ]
      });
    }

    return json([]);
  });
}

const ROUTES_TO_VERIFY = [
  {
    path: '/guru/rapor/tahsin',
    heading: 'Rapor Ujian Tahsin',
    hasPrintMasal: true,
    primaryBadge: 'Iqro 6',
    secondaryBadge: 'Nilai: 20',
    unscoredBadge: 'Belum Ujian',
    expectedStudentHrefPart: '/guru/rapor/tahsin/33?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    expectedPrintHrefPart: '/guru/rapor/tahsin/kelas/10/masal',
    screenshotName: null
  },
  {
    path: '/guru/rapor/diniyah',
    heading: 'Rapor Diniyah',
    hasPrintMasal: true,
    primaryBadge: '2/2 Mapel',
    secondaryBadge: 'Rata-rata: 87.5',
    unscoredBadge: 'Belum Dinilai',
    expectedStudentHrefPart: '/guru/rapor/diniyah/33?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    expectedPrintHrefPart: '/guru/rapor/diniyah/kelas/10/masal',
    screenshotName: 'diniyah_browser.png'
  },
  {
    path: '/guru/rapor/keseharian',
    heading: 'Rapor Keseharian',
    hasPrintMasal: true,
    primaryBadge: '2/2 Indikator',
    secondaryBadge: 'Rata-rata: 92.5',
    unscoredBadge: 'Belum Dinilai',
    expectedStudentHrefPart: '/guru/rapor/keseharian/33?sekolah_id=1&tahun_ajaran_id=2&semester_id=3&kelas=VII%20(Tujuh)&rombel=A',
    expectedPrintHrefPart: '/guru/rapor/keseharian/kelas/10/masal',
    screenshotName: 'keseharian_browser.png'
  },
  {
    path: '/guru/rapor/ujian-tahfiz',
    heading: 'Rapor Ujian Tahfiz',
    hasPrintMasal: true,
    primaryBadge: 'Juz 30',
    secondaryBadge: 'Nilai: 88',
    unscoredBadge: 'Belum Ujian',
    expectedStudentHrefPart: '/guru/rapor/ujian-tahfiz/33?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    expectedPrintHrefPart: '/guru/rapor/ujian-tahfiz/kelas/10/masal',
    screenshotName: null
  },
  {
    path: '/guru/rapor/ujian-tahfiz-v2',
    heading: 'Rapor Ujian Tahfiz',
    hasPrintMasal: true,
    primaryBadge: 'Juz 30',
    secondaryBadge: 'Nilai: 88',
    unscoredBadge: 'Belum Ujian',
    expectedStudentHrefPart: '/guru/rapor/ujian-tahfiz/33?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    expectedPrintHrefPart: '/guru/rapor/ujian-tahfiz/kelas/10/masal',
    screenshotName: null
  },
  {
    path: '/guru/rapor/kelulusan',
    heading: 'Rapor Ujian Kelulusan',
    hasPrintMasal: true,
    primaryBadge: 'Juz 30',
    secondaryBadge: 'Nilai: 91',
    unscoredBadge: 'Belum Ujian',
    expectedStudentHrefPart: '/guru/rapor/kelulusan/33?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    expectedPrintHrefPart: '/guru/rapor/ujian-tahfiz/kelas/10/masal?jenis_penilaian=kelulusan',
    screenshotName: null
  },
  {
    path: '/guru/rapor/kelulusan-v2',
    heading: 'Rapor Ujian Kelulusan',
    hasPrintMasal: true,
    primaryBadge: 'Juz 30',
    secondaryBadge: 'Nilai: 91',
    unscoredBadge: 'Belum Ujian',
    expectedStudentHrefPart: '/guru/rapor/kelulusan/33?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    expectedPrintHrefPart: '/guru/rapor/ujian-tahfiz/kelas/10/masal?jenis_penilaian=kelulusan',
    screenshotName: null
  },
  {
    path: '/guru/rapor/tasmi',
    heading: "Rapor Ujian Tasmi'",
    hasPrintMasal: false,
    primaryBadge: 'Tahap 2 (2x)',
    secondaryBadge: 'Nilai: 94',
    unscoredBadge: 'Belum Tasmi',
    expectedStudentHrefPart: '/guru/rapor/tasmi/33?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    expectedPrintHrefPart: null,
    screenshotName: null
  },
  {
    path: '/guru/rapor/tasmi-v2',
    heading: "Rapor Ujian Tasmi'",
    hasPrintMasal: false,
    primaryBadge: 'Tahap 2 (2x)',
    secondaryBadge: 'Nilai: 94',
    unscoredBadge: 'Belum Tasmi',
    expectedStudentHrefPart: '/guru/rapor/tasmi/33?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    expectedPrintHrefPart: null,
    screenshotName: null
  }
];

test.describe('Standardisasi tampilan daftar siswa /guru/rapor/*', () => {
  for (const cfg of ROUTES_TO_VERIFY) {
    test(`${cfg.path} menggunakan layout grid seragam, badge status, dan filter dinilai`, async ({ page }) => {
      await setupGuruRaporMocks(page);
      await page.setViewportSize({ width: 1280, height: 900 });
      await page.goto(cfg.path, { waitUntil: 'networkidle' });

      await expect(page.getByRole('heading', { name: cfg.heading })).toBeVisible();
      await page.getByRole('button', { name: /VII - VII \(Tujuh\)/i }).click();

      // Selected header parity
      const selectedHeader = page.locator('.selected-header');
      await expect(selectedHeader).toBeVisible();
      await expect(selectedHeader.getByRole('button', { name: /Ganti Kelas/i })).toBeVisible();
      await expect(selectedHeader.locator('.badge')).toHaveText('Rombel A');
      await expect(selectedHeader.locator('.btn-catatan-masal')).toContainText('Isi Catatan Masal');

      if (cfg.hasPrintMasal) {
        const printBtn = selectedHeader.locator('.btn-print-masal');
        await expect(printBtn).toBeVisible();
        await expect(printBtn).toContainText('Cetak Rapor Masal');
        await expect(printBtn).toHaveAttribute('href', new RegExp(cfg.expectedPrintHrefPart.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')));

        const printScoredBtn = selectedHeader.locator('.btn-print-masal-scored');
        await expect(printScoredBtn).toBeVisible();
        await expect(printScoredBtn).toContainText('Cetak Masal (Sudah Dinilai · 1)');
        await expect(printScoredBtn).toHaveAttribute('href', /only_scored=1/);
      } else {
        await expect(selectedHeader.locator('.btn-print-masal')).toHaveCount(0);
        await expect(selectedHeader.locator('.btn-print-masal-scored')).toHaveCount(0);
      }

      // 3-column grid layout on desktop (same as /guru/rapor/tahsin)
      const siswaCards = page.locator('.siswa-grid .siswa-card');
      await expect(siswaCards).toHaveCount(3);
      const gridTemplateColumns = await page
        .locator('.siswa-grid')
        .evaluate((el) => getComputedStyle(el).gridTemplateColumns.trim().split(/\s+/).length);
      expect(gridTemplateColumns).toBeGreaterThanOrEqual(3);

      // First student scored badge + preserved href
      const firstCard = siswaCards.nth(0);
      await expect(firstCard.locator('.siswa-nama')).toHaveText('Abas Akbar');
      await expect(firstCard.locator('.siswa-nisn')).toHaveText('NISN: -');
      await expect(firstCard.locator('.badge-primary')).toHaveText(cfg.primaryBadge);
      await expect(firstCard.locator('.badge-score')).toHaveText(cfg.secondaryBadge);
      await expect(firstCard).toHaveAttribute('href', new RegExp(cfg.expectedStudentHrefPart.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')));

      // Second student unscored badge
      const secondCard = siswaCards.nth(1);
      await expect(secondCard.locator('.siswa-nama')).toHaveText('Abbas');
      await expect(secondCard.locator('.siswa-nisn')).toHaveText('NISN: 0134786741');
      await expect(secondCard.locator('.badge-unscored')).toHaveText(cfg.unscoredBadge);

      if (cfg.screenshotName) {
        await page.screenshot({
          path: `/home/muhammad-iqbal/.gemini/antigravity/brain/f1de3f3f-08fb-4c34-80c9-6135ae34d804/scratch/${cfg.screenshotName}`,
          fullPage: false
        });
      }

      // Filter checkbox hides unscored students
      const checkbox = page.getByLabel('Hanya tampilkan siswa yang telah dinilai');
      await checkbox.check();
      await expect(siswaCards).toHaveCount(1);
      await expect(siswaCards.first().locator('.siswa-nama')).toHaveText('Abas Akbar');

      // Search inside scored filter + clear button
      const searchInput = page.getByPlaceholder('Cari nama siswa...');
      await searchInput.fill('Abbas');
      await expect(siswaCards).toHaveCount(0);
      await page.getByRole('button', { name: /Reset Filter/i }).click();
      await expect(siswaCards).toHaveCount(3);
    });
  }

  test('/guru/rapor/kelulusan-v2 redirect ke /guru/rapor/kelulusan terpadu meskipun flag lama masih ada', async ({ page }) => {
    await setupGuruRaporMocks(page, { fitur: ['input_tahfiz_v2', 'cetak_rapor'] });
    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto('/guru/rapor/kelulusan-v2', { waitUntil: 'networkidle' });
    await expect(page).toHaveURL(/\/guru\/rapor\/kelulusan$/);
  });

  for (const mod of [
    { name: 'Diniyah', url: '/guru/rapor/diniyah/kelas/10/masal?rombel=A&sekolah_id=1&tahun_ajaran_id=2&semester_id=3', itemSel: '.a4-container' },
    { name: 'Keseharian', url: '/guru/rapor/keseharian/kelas/10/masal?rombel=A&sekolah_id=1&tahun_ajaran_id=2&semester_id=3', itemSel: '.a4-container' },
    { name: 'Ujian Tahfiz', url: '/guru/rapor/ujian-tahfiz/kelas/10/masal?rombel=A&sekolah_id=1&tahun_ajaran_id=2&semester_id=3', itemSel: '.page' },
    { name: 'Tahsin', url: '/guru/rapor/tahsin/kelas/10/masal?rombel=A&sekolah_id=1&tahun_ajaran_id=2&semester_id=3', itemSel: '.a4-container' }
  ]) {
    test(`Cetak masal ${mod.name} mendukung pilihan only_scored=1 (1 siswa) dan only_scored=0 (3 siswa)`, async ({ page }) => {
      await setupGuruRaporMocks(page);

      await page.goto(`${mod.url}&only_scored=1`, { waitUntil: 'networkidle' });
      await expect(page.locator('.filter-toggle')).toContainText('Hanya cetak siswa yang telah dinilai (1 dari 3 siswa)');
      await expect(page.locator(mod.itemSel)).toHaveCount(1);

      await page.goto(`${mod.url}&only_scored=0`, { waitUntil: 'networkidle' });
      await expect(page.locator(mod.itemSel)).toHaveCount(3);
    });
  }
});
