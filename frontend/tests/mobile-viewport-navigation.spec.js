import { test, expect } from '@playwright/test';

const ALL_FITUR = [
  'input_tahfiz',
  'input_tahfiz_v2',
  'input_tasmi',
  'input_tasmi_v2',
  'input_tahsin',
  'input_diniyah',
  'rapor_keseharian',
  'cetak_rapor'
];

const CRITERIA = [
  { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa' },
  { min: 80, max: 89, arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik' },
  { min: 70, max: 79, arab: 'جَيِّد', indo: 'Baik' },
  { min: 60, max: 69, arab: 'مَقْبُول', indo: 'Cukup' },
  { min: 0, max: 59, arab: 'رَاسِب', indo: 'Mengulang' }
];

async function setupMobileGuruMocks(page) {
  await page.setViewportSize({ width: 390, height: 844 });

  await page.addInitScript((fitur) => {
    localStorage.setItem('siakad_role', 'guru');
    localStorage.setItem('siakad_active_sekolah_id', '1');
    localStorage.setItem('siakad_active_sekolah_name', 'SMP Islam Imam Nawawi');
    localStorage.setItem('siakad_active_ta_id', '2');
    localStorage.setItem('siakad_active_sem_id', '3');
    localStorage.setItem('siakad_active_ta_name', '2026/2027 - Ganjil');
    localStorage.setItem('guru_sidebar_open', 'true');
    localStorage.setItem(
      'siakad_offline_sekolahList',
      JSON.stringify([
        { id: 1, nama_sekolah: 'SMP Islam Imam Nawawi', jenjang: 'SMP', fitur: JSON.stringify(fitur) }
      ])
    );
    localStorage.setItem('siakad_offline_aksesMap', JSON.stringify({ '1': fitur }));
  }, ALL_FITUR);

  await page.route('http://localhost:8080/api/**', async (route) => {
    const url = route.request().url();
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) {
      return json({
        id: 7,
        role: 'guru',
        nama_lengkap: 'Ustadz Mobile',
        sekolah_list: [
          {
            id: 1,
            nama_sekolah: 'SMP Islam Imam Nawawi',
            jenjang: 'SMP',
            fitur: JSON.stringify(ALL_FITUR)
          }
        ],
        akses_map: { '1': ALL_FITUR }
      });
    }
    if (url.includes('/api/guru/me/profil')) {
      return json({
        id: 7,
        nama_lengkap: 'Ustadz Mobile',
        akses_sekolah: JSON.stringify({ '1': ALL_FITUR })
      });
    }
    if (/\/api\/guru\/sekolah(\?|$)/.test(url) || url.includes('/api/sekolah')) {
      return json({
        data: [
          {
            id: 1,
            nama_sekolah: 'SMP Islam Imam Nawawi',
            jenjang: 'SMP',
            alamat: 'Palangka Raya',
            fitur: JSON.stringify(ALL_FITUR)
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
    if (url.includes('/api/guru/semester')) {
      return json([{ id: 3, tipe_semester: 'Ganjil', status_aktif: true }]);
    }
    if (url.includes('/api/guru/presensi/hari-ini')) {
      return json({ presensi: null, schedule: { jam_masuk: '07:00', jam_pulang: '15:00' } });
    }
    if (url.includes('/api/guru/sekolah/1/kelas')) {
      return json([{ id: 10, tingkat: 'VII', nama_kelas: 'VII A', rombel: 'A', jumlah_siswa: 1 }]);
    }
    if (url.includes('/api/guru/kelas/10/siswa')) {
      return json({ data: [{ id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '0123456789' }] });
    }
    if (url.includes('/api/guru/kelas/10/tahfiz')) {
      return json([]);
    }
    if (url.includes('/api/guru/kelas/10/rekap-tasmi')) {
      return json([]);
    }
    if (url.includes('/konfigurasi-nilai-tahfiz') || url.includes('/konfigurasi-nilai-tasmi')) {
      return json({ kriteria_penilaian: CRITERIA, pembagi: 1 });
    }
    if (url.includes('/materi-tahfiz')) {
      return json([{ id: 1, nama_materi: 'An-Naba', juz: 30, jilid: '30', urutan: 1, aktif: true }]);
    }
    if (url.includes('/riwayat-tasmi')) {
      return json([
        { tahap: 1, juz_yang_diujikan: '30', nilai_akhir: 95, catatan: 'Mumtaz', tahun_ajaran_id: 2, semester_id: 3 }
      ]);
    }
    if (url.includes('/nilai-tahfiz') || url.includes('/nilai-tasmi')) {
      return json({
        siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '0123456789' },
        kelas: { id: 10, nama_kelas: 'VII A' },
        nilai: { id: 1, juz_yang_diujikan: '30', nilai_akhir: 92, catatan: 'Mumtaz' },
        details: [
          {
            id: 1,
            materi_id: 1,
            nama_materi: 'An-Naba',
            juz: 30,
            skor_hafalan: 5,
            skor_kelancaran: 23,
            skor_mad: 5,
            skor_tajwid: 23,
            skor_makharijul_huruf: 23,
            total_poin: 92
          }
        ]
      });
    }
    if (url.includes('/api/guru/sekolah/1')) {
      return json({ id: 1, nama_sekolah: 'SMP Islam Imam Nawawi', kepala_sekolah: 'M. HUSAINI' });
    }
    return json({});
  });
}

async function assertMobileViewportClean(page) {
  const metrics = await page.evaluate(() => {
    const viewports = Array.from(document.querySelectorAll('meta[name="viewport"]')).map((m) =>
      m.getAttribute('content')
    );
    return {
      innerWidth: window.innerWidth,
      scrollWidth: document.documentElement.scrollWidth,
      viewports
    };
  });
  expect(metrics.innerWidth).toBe(390);
  expect(metrics.scrollWidth).toBeLessThanOrEqual(390);
  expect(metrics.viewports).toHaveLength(1);
  expect(metrics.viewports[0]).toContain('width=device-width');
}

test.describe('Mobile Viewport Isolation pada 6 Halaman Cetak Rapor & Navigasi Balik ke Input', () => {
  const raporRoutes = [
    '/guru/rapor/ujian-tahfiz/1?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    '/guru/rapor/ujian-tahfiz-v2/1?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    '/guru/rapor/tasmi/1?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    '/guru/rapor/tasmi-v2/1?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    '/guru/rapor/kelulusan/1?sekolah_id=1&tahun_ajaran_id=2&semester_id=3',
    '/guru/rapor/kelulusan-v2/1?sekolah_id=1&tahun_ajaran_id=2&semester_id=3'
  ];

  for (const url of raporRoutes) {
    test(`Rapor ${url.split('?')[0]} tetap memakai device-width & balik ke daftar tetap mode mobile`, async ({
      page
    }) => {
      await setupMobileGuruMocks(page);
      await page.goto(url, { waitUntil: 'networkidle' });

      await expect(page.locator('.rapor-paper-scroll .page')).toBeVisible();
      await assertMobileViewportClean(page);

      await page.getByRole('button', { name: /Kembali ke Daftar Siswa/i }).click();
      await expect(page).toHaveURL(/\/guru\/rapor\//);
      await expect(page.locator('.bottom-nav')).toBeVisible();
      await assertMobileViewportClean(page);
    });
  }

  test('Bolak-balik dari cetak rapor ke halaman input tetap menampilkan UI mobile (bukan tabel/sidebar PC)', async ({
    page
  }) => {
    await setupMobileGuruMocks(page);

    await page.goto('/guru/rapor/ujian-tahfiz-v2/1?sekolah_id=1&tahun_ajaran_id=2&semester_id=3', {
      waitUntil: 'networkidle'
    });
    await assertMobileViewportClean(page);

    await page.getByRole('button', { name: /Kembali ke Daftar Siswa/i }).click();
    await expect(page.locator('.bottom-nav')).toBeVisible();

    // Pindah lewat SPA navigation ke halaman input via BottomNav
    await page.locator('.bottom-nav button.nav-item').filter({ hasText: 'Input' }).click();
    await expect(page).toHaveURL(/\/guru\/input-nilai/);
    await assertMobileViewportClean(page);

    const sidebar = page.locator('aside.sidebar');
    await expect(sidebar).toHaveClass(/closed/);

    // Masuk ke lembar input siswa V2 lalu tekan Kembali ke daftar siswa
    await page.goto(
      '/guru/input-nilai-v2/1?nama=Ahmad%20Fauzan&kelas=VII%20A&sekolah_id=1&kelas_id=10&rombel=A&kelas_label=VII%20A&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3',
      { waitUntil: 'networkidle' }
    );
    await assertMobileViewportClean(page);
    await expect(page.locator('.mobile-cards-view')).toBeVisible();
    await expect(page.locator('.sheet-wrap.desktop-only')).toBeHidden();

    await page.locator('.mobile-app-header .back-btn').click();
    // The Tahfiz V2 route redirects to the unified V1 class list.
    await expect(page).toHaveURL(/\/guru\/input-nilai\/tahfiz\/kelas\/10/);
    await assertMobileViewportClean(page);
    await expect(page.locator('.bottom-nav')).toBeVisible();
    await expect(page.locator('aside.sidebar')).toHaveClass(/closed/);

    // Pastikan jika viewport sempat melebar >768 lalu kembali ke HP, sidebar otomatis menutup
    await page.setViewportSize({ width: 900, height: 844 });
    await expect(page.locator('aside.sidebar')).not.toHaveClass(/closed/);
    await page.setViewportSize({ width: 390, height: 844 });
    await expect(page.locator('aside.sidebar')).toHaveClass(/closed/);
  });
});
