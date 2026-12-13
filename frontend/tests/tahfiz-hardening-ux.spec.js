import { test, expect } from '@playwright/test';

const JUZ_30_MATERI = [
  { id: 1, nama_materi: 'An-Naba', juz: 30, urutan: 1, aktif: true },
  { id: 2, nama_materi: "An-Nazi'at", juz: 30, urutan: 2, aktif: true }
];

async function setupGuruMock(page, handlers = {}) {
  await page.addInitScript(() => {
    if (!sessionStorage.getItem('__hardening_init')) {
      localStorage.clear();
      localStorage.setItem('siakad_role', 'guru');
      localStorage.setItem('siakad_active_sekolah_id', '1');
      localStorage.setItem('siakad_active_ta_id', '2');
      localStorage.setItem('siakad_active_sem_id', '3');
      localStorage.setItem(
        'siakad_offline_sekolahList',
        JSON.stringify([{ id: 1, nama_sekolah: 'SD Nawawi', jenjang: 'SD' }])
      );
      localStorage.setItem(
        'siakad_offline_aksesMap',
        JSON.stringify({ '1': ['input_tahfiz', 'input_tahfiz_v2'] })
      );
      if (new URLSearchParams(location.search).has('__quota_test')) {
        const nativeSetItem = Storage.prototype.setItem;
        localStorage.setItem('siakad_offline_kelas_1_2_3', 'x'.repeat(4000));
        localStorage.setItem('siakad_offline_tahfiz_detail_999_semester_2_3', 'draft-lokal');
        window.__quotaErrors = 0;
        Storage.prototype.setItem = function (key, value) {
          if (
            key.startsWith('siakad_offline_materi_tahfiz_') &&
            this.getItem('siakad_offline_kelas_1_2_3')
          ) {
            window.__quotaErrors++;
            const error = new DOMException('Storage quota exceeded', 'QuotaExceededError');
            throw error;
          }
          return nativeSetItem.call(this, key, value);
        };
      }
      sessionStorage.setItem('__hardening_init', '1');
    }
  });

  await page.route('http://localhost:8080/api/**', async (route) => {
    const req = route.request();
    const url = req.url();
    const json = async (data, status = 200) => {
      await route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });
      return true;
    };

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) {
      return json({
        id: 1,
        role: 'guru',
        nama_lengkap: 'Ustadz Uji',
        sekolah_list: [{ id: 1, nama_sekolah: 'SD Nawawi', jenjang: 'SD' }],
        akses_map: { '1': ['input_tahfiz', 'input_tahfiz_v2'] },
        tahun_list: [{ id: 2, nama_tahun: '2026/2027', status: 'Active', semesters: [{ id: 3, tipe_semester: 'Ganjil', status_aktif: true }] }]
      });
    }
    if (url.includes('/materi-tahfiz')) return json(JUZ_30_MATERI);
    if (url.includes('/tahfiz/indikator')) {
      return json({
        indikator: [
          { id: 1, kode: 'hafalan', nama: 'Hafalan', skor_min: 0, skor_maks: 5, urutan: 1, aktif: true },
          { id: 2, kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 5, urutan: 2, aktif: true },
          { id: 3, kode: 'mad', nama: 'Mad', skor_min: 0, skor_maks: 5, urutan: 3, aktif: true },
          { id: 4, kode: 'tajwid', nama: 'Tajwid', skor_min: 0, skor_maks: 5, urutan: 4, aktif: true },
          { id: 5, kode: 'makharijul_huruf', nama: 'Makharijul Huruf', skor_min: 0, skor_maks: 5, urutan: 5, aktif: true }
        ]
      });
    }
    if (handlers.onRequest) {
      const handled = await handlers.onRequest(req, route, json);
      if (handled) return;
    }
    if (url.includes('/api/guru/kelas/1/tahfiz-v2-masal')) return json([]);
    if (url.includes('/api/guru/kelas/1/tahfiz-masal')) return json([]);
    if (url.includes('/nilai-tahfiz-v2/detail')) {
      return json({ nilai: { juz_yang_diujikan: '30', nilai_akhir: 85 }, detail: {} });
    }
    if (url.includes('/nilai-tahfiz/detail')) {
      return json({ nilai: { juz_yang_diujikan: '30', nilai_akhir: 100 }, detail: {} });
    }
    if (url.includes('/nilai-tahfiz/juz') || url.includes('/nilai-tahfiz-v2/juz')) {
      return json({ message: 'OK', nilai: { juz_yang_diujikan: '30' } });
    }
    if (url.includes('/nilai-tahfiz')) {
      return json({
        nilai: { juz_yang_diujikan: '30', nilai_akhir: 0 },
        details: []
      });
    }
    return json({});
  });
}

test.describe('Hardening Hari-H: Draft Status, Flush Kembali, dan Badge Kelas', () => {
  test('kuota localStorage penuh tidak menghalangi input dan tidak menghapus draft offline', async ({ page }) => {
    await setupGuruMock(page);
    await page.goto(
      '/guru/input-nilai/10?__quota_test=1&nama=Mahya&kelas=1%20-%20A&sekolah_id=1&kelas_id=1&rombel=A&kelas_label=Kelas%201&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3'
    );

    await expect(page.locator('[data-cell="0-0"]')).toBeVisible();
    const storageState = await page.evaluate(() => ({
      quotaErrors: window.__quotaErrors,
      savedDraft: localStorage.getItem('siakad_offline_tahfiz_detail_999_semester_2_3')
    }));
    expect(storageState.quotaErrors).toBeGreaterThan(0);
    expect(storageState.savedDraft).toBe('draft-lokal');
  });

  test('input sebagian tampil Draft, input penuh tampil Tersimpan, dan Kembali flush debounce', async ({
    page
  }) => {
    const detailPosts = [];
    const juzPosts = [];

    await setupGuruMock(page, {
      onRequest: async (req, _route, json) => {
        const url = req.url();
        if (url.includes('/nilai-tahfiz/detail') && req.method() === 'POST') {
          detailPosts.push(req.postDataJSON());
          return json({ nilai: { juz_yang_diujikan: '30', nilai_akhir: 100 }, detail: {} });
        }
        if (url.includes('/nilai-tahfiz/juz') && req.method() === 'POST') {
          juzPosts.push(req.postDataJSON());
          return json({ message: 'OK', nilai: { juz_yang_diujikan: '30' } });
        }
        return false;
      }
    });

    await page.goto(
      '/guru/input-nilai/10?nama=Mahya&kelas=1%20-%20A&sekolah_id=1&kelas_id=1&rombel=A&kelas_label=Kelas%201&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3'
    );

    await expect(page.locator('[data-cell="0-0"]')).toBeVisible();

    // 1. Isi sebagian komponen An-Naba (2 dari 5) -> harus berstatus Draft (belum lengkap)
    await page.locator('[data-cell="0-0"]').fill('5');
    await page.locator('[data-cell="0-1"]').fill('4');
    await expect(page.locator('.draft-alert')).toContainText('1 surah');
    await expect(page.locator('tbody tr').nth(0).locator('.save-state')).toHaveText('Draft (belum lengkap)', {
      timeout: 5000
    });

    // 2. Lengkapi sisa 3 komponen -> harus terkonfirmasi ✓ Tersimpan
    await page.locator('[data-cell="0-2"]').fill('5');
    await page.locator('[data-cell="0-3"]').fill('4');
    await page.locator('[data-cell="0-4"]').fill('5');
    await expect(page.locator('tbody tr').nth(0).locator('.save-state')).toHaveText('✓ Tersimpan', {
      timeout: 5000
    });
    await expect(page.locator('.draft-alert')).toHaveCount(0);

    // 3. Ketik baris ke-2 lalu LANGSUNG klik Kembali dalam <650ms debounce window
    await page.locator('[data-cell="1-0"]').fill('4');
    await page.locator('.desktop-only .back-button').click();

    await expect(page).toHaveURL(/\/guru\/input-nilai\/tahfiz\/kelas\/1/, { timeout: 5000 });
    expect(
      detailPosts.some(
        (p) =>
          p.nama_materi === "An-Nazi'at" &&
          (p.skor_hafalan === 4 || (Array.isArray(p.skors) && p.skors.some((s) => s.kode_indikator === 'hafalan' && s.skor === 4)))
      )
    ).toBe(true);
    expect(juzPosts.every((p) => (p.juz_yang_diujikan || '').trim() !== '')).toBe(true);
  });

  test('daftar siswa kelas Tahfiz terpadu membedakan Sudah Dinilai, Draft, dan Belum Dinilai', async ({
    page
  }) => {
    await setupGuruMock(page, {
      onRequest: async (req, _route, json) => {
        const url = req.url();
        if (url.includes('/api/guru/kelas/1/tahfiz-masal')) {
          return json([
            {
              siswa: { id: 101, nama_lengkap: 'Siswa Lengkap V1', nisn: '101' },
              nilai: { jumlah_materi: 1 },
              details: [
                {
                  nama_materi: 'An-Naba',
                  skor_hafalan: 5,
                  skor_kelancaran: 5,
                  skor_mad: 5,
                  skor_tajwid: 5,
                  skor_makharijul_huruf: 5
                }
              ]
            },
            {
              siswa: { id: 102, nama_lengkap: 'Siswa Draft V1', nisn: '102' },
              nilai: { jumlah_materi: 0 },
              details: [
                {
                  nama_materi: 'An-Naba',
                  skor_hafalan: 4,
                  skor_kelancaran: null,
                  skor_mad: null,
                  skor_tajwid: null,
                  skor_makharijul_huruf: null
                }
              ]
            },
            {
              siswa: { id: 103, nama_lengkap: 'Siswa Kosong V1', nisn: '103' },
              nilai: null,
              details: []
            },
            {
              siswa: { id: 201, nama_lengkap: 'Siswa Sambung', nisn: '201' },
              nilai: { jumlah_materi: 0 },
              details: [],
              sambung_ayat: [{ juz: 30, nilai: 88 }]
            },
            {
              siswa: { id: 202, nama_lengkap: 'Siswa Draft Dinamis', nisn: '202' },
              nilai: { jumlah_materi: 0 },
              details: [{ nama_materi: 'An-Naba', skor_kelancaran: 80, skor_tajwid: null, skor_makharijul_huruf: null }],
              sambung_ayat: []
            },
            {
              siswa: { id: 203, nama_lengkap: 'Siswa Kosong Dinamis', nisn: '203' },
              nilai: null,
              details: [],
              sambung_ayat: []
            }
          ]);
        }
        return false;
      }
    });

    await page.goto(
      '/guru/input-nilai/tahfiz/kelas/1?kelas=Kelas%201&rombel=A&sekolah_id=1&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3'
    );
    await expect(page.locator('.student-row', { hasText: 'Siswa Lengkap V1' })).toContainText('Sudah Dinilai');
    await expect(page.locator('.student-row', { hasText: 'Siswa Lengkap V1' })).toContainText('Edit Nilai');
    await expect(page.locator('.student-row', { hasText: 'Siswa Draft V1' })).toContainText('Draft (Belum Lengkap)');
    await expect(page.locator('.student-row', { hasText: 'Siswa Draft V1' })).toContainText('Lanjutkan Nilai');
    await expect(page.locator('.student-row', { hasText: 'Siswa Kosong V1' })).toContainText('Belum Dinilai');
    await expect(page.locator('.student-row', { hasText: 'Siswa Kosong V1' })).toContainText('Input Nilai');
    await expect(page.locator('.student-row', { hasText: 'Siswa Sambung' })).toContainText('Sudah Dinilai');
    await expect(page.locator('.student-row', { hasText: 'Siswa Draft Dinamis' })).toContainText('Draft (Belum Lengkap)');
    await expect(page.locator('.student-row', { hasText: 'Siswa Kosong Dinamis' })).toContainText('Belum Dinilai');
  });

  test('pindah antar siswa berturut-turut tidak refetch materi dan indikator berulang kali', async ({ page }) => {
    const counts = { materi: 0, indikator: 0 };

    await page.addInitScript(() => {
      if (!sessionStorage.getItem('__seq_init')) {
        localStorage.clear();
        localStorage.setItem('siakad_role', 'guru');
        localStorage.setItem('siakad_active_sekolah_id', '1');
        localStorage.setItem('siakad_active_ta_id', '2');
        localStorage.setItem('siakad_active_sem_id', '3');
        sessionStorage.setItem('__seq_init', '1');
      }
    });

    await page.route('http://localhost:8080/api/**', async (route) => {
      const url = route.request().url();
      const json = (data, status = 200) =>
        route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) {
        return json({ id: 1, role: 'guru', nama_lengkap: 'Ustadz Uji' });
      }
      if (url.includes('/api/guru/me/profil')) {
        return json({ nama_lengkap: 'Ustadz Uji', akses_sekolah: '{"1":["input_tahfiz"]}' });
      }
      if (url.split('?')[0].endsWith('/api/guru/sekolah')) {
        return json({ data: [{ id: 1, nama_sekolah: 'SD Nawawi', fitur: '["input_tahfiz"]' }] });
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
      if (url.includes('/api/guru/me/presensi/')) return json({});
      if (url.includes('/tahfiz-masal')) {
        return json([
          { siswa: { id: 11, nama_lengkap: 'Siswa Pertama', nisn: '1011' }, nilai: null, details: [] },
          { siswa: { id: 12, nama_lengkap: 'Siswa Kedua', nisn: '1012' }, nilai: null, details: [] }
        ]);
      }
      if (url.includes('/materi-tahfiz')) {
        counts.materi += 1;
        return json(JUZ_30_MATERI);
      }
      if (url.includes('/tahfiz/indikator')) {
        counts.indikator += 1;
        return json({
          indikator: [
            { id: 1, kode: 'hafalan', nama: 'Hafalan', skor_min: 0, skor_maks: 5, urutan: 1, aktif: true },
            { id: 2, kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 5, urutan: 2, aktif: true }
          ]
        });
      }
      if (url.includes('/nilai-tahfiz')) {
        return json({ nilai: { juz_yang_diujikan: '30', nilai_akhir: 0 }, details: [] });
      }
      return json({});
    });

    await page.goto(
      '/guru/input-nilai/tahfiz/kelas/1?kelas=Kelas%201&rombel=A&sekolah_id=1&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3'
    );
    await page.locator('.student-row', { hasText: 'Siswa Pertama' }).locator('a.btn-action').click();
    await expect(page.locator('[data-cell="0-0"]')).toBeVisible();
    expect(counts).toEqual({ materi: 1, indikator: 1 });

    await page.locator('.desktop-only .back-button').click();
    await expect(page).toHaveURL(/\/guru\/input-nilai\/tahfiz\/kelas\/1/);

    await page.locator('.student-row', { hasText: 'Siswa Kedua' }).locator('a.btn-action').click();
    await expect(page.locator('[data-cell="0-0"]')).toBeVisible();
    expect(counts).toEqual({ materi: 1, indikator: 1 });
  });

  test('antrean sync tetap tersimpan saat kuota penuh dan snapshot siswa tersinkron dibersihkan', async ({ page }) => {
    await setupGuruMock(page, {
      onRequest: async (req, _route, json) => {
        if (req.url().includes('/nilai-tahfiz/detail')) {
          return json({ message: 'Server busy' }, 500);
        }
        return false;
      }
    });
    await page.addInitScript(() => {
      if (!sessionStorage.getItem('__queue_quota_init')) {
        localStorage.setItem(
          'siakad_sync_queue',
          JSON.stringify([{ id: 'q1', url: 'http://localhost:8080/api/guru/siswa/777/nilai-tahfiz/detail', payload: { siswa_id: 777 } }])
        );
        localStorage.setItem('siakad_offline_tahfiz_detail_555_semester_2_3', 'old-synced-snapshot');
        localStorage.setItem('siakad_offline_tahfiz_detail_777_semester_2_3', 'pending-student-snapshot');
        sessionStorage.setItem('__queue_quota_init', '1');
      }

      const nativeSetItem = Storage.prototype.setItem;
      Storage.prototype.setItem = function (key, value) {
        if (key === 'siakad_sync_queue' && this.getItem('siakad_offline_tahfiz_detail_555_semester_2_3')) {
          throw new DOMException('Storage quota exceeded', 'QuotaExceededError');
        }
        return nativeSetItem.call(this, key, value);
      };
    });

    await page.goto(
      '/guru/input-nilai/10?nama=Mahya&kelas=1%20-%20A&sekolah_id=1&kelas_id=1&rombel=A&kelas_label=Kelas%201&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3'
    );
    await expect(page.locator('[data-cell="0-0"]')).toBeVisible();

    await page.locator('[data-cell="0-0"]').fill('5');

    await expect
      .poll(async () =>
        page.evaluate(() => ({
          syncedSnapshot: localStorage.getItem('siakad_offline_tahfiz_detail_555_semester_2_3'),
          pendingSnapshot: localStorage.getItem('siakad_offline_tahfiz_detail_777_semester_2_3'),
          hasQ1: (localStorage.getItem('siakad_sync_queue') || '').includes('"q1"'),
          hasNewSiswa10: (localStorage.getItem('siakad_sync_queue') || '').includes('An-Naba')
        }))
      )
      .toEqual({
        syncedSnapshot: null,
        pendingSnapshot: 'pending-student-snapshot',
        hasQ1: true,
        hasNewSiswa10: true
      });
  });

  test('antrean sync siswa yang error 500 tidak memblokir simpan siswa berikutnya', async ({ page }) => {
    const savedSiswa10 = [];
    await setupGuruMock(page, {
      onRequest: async (req, _route, json) => {
        const url = req.url();
        if (url.includes('/siswa/777/')) {
          return json({ message: 'Simulasi server 500 pada siswa 777' }, 500);
        }
        if (url.includes('/siswa/10/nilai-tahfiz/detail') && req.method() === 'POST') {
          savedSiswa10.push(req.postDataJSON());
          return json({ nilai: { juz_yang_diujikan: '30', nilai_akhir: 100 }, detail: {} });
        }
        return false;
      }
    });

    await page.addInitScript(() => {
      if (!sessionStorage.getItem('__lane_isolation_init')) {
        localStorage.setItem(
          'siakad_sync_queue',
          JSON.stringify([
            {
              id: 'err-777',
              url: 'http://localhost:8080/api/guru/siswa/777/nilai-tahfiz/detail',
              payload: { siswa_id: 777, nama_materi: 'An-Naba' }
            }
          ])
        );
        sessionStorage.setItem('__lane_isolation_init', '1');
      }
    });

    await page.goto(
      '/guru/input-nilai/10?nama=Mahya&kelas=1%20-%20A&sekolah_id=1&kelas_id=1&rombel=A&kelas_label=Kelas%201&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3'
    );
    await expect(page.locator('[data-cell="0-0"]')).toBeVisible();

    await page.locator('[data-cell="0-0"]').fill('5');

    await expect.poll(() => savedSiswa10.length, { timeout: 5000 }).toBeGreaterThan(0);
    const remainingQueue = await page.evaluate(() =>
      JSON.parse(localStorage.getItem('siakad_sync_queue') || '[]')
    );
    expect(remainingQueue.some((q) => q.id === 'err-777')).toBe(true);
    expect(remainingQueue.some((q) => Number(q?.payload?.siswa_id) === 10)).toBe(false);
  });

  test('precache di rute Paket Al-Quran tidak mengunduh Diniyah atau Keseharian', async ({ page }) => {
    const calledUrls = [];

    await page.addInitScript(() => {
      if (!sessionStorage.getItem('__precache_scope_init')) {
        localStorage.clear();
        localStorage.setItem('siakad_role', 'guru');
        localStorage.setItem('siakad_active_sekolah_id', '1');
        localStorage.setItem('siakad_active_ta_id', '2');
        localStorage.setItem('siakad_active_sem_id', '3');
        sessionStorage.setItem('__precache_scope_init', '1');
      }
    });

    await page.route('http://localhost:8080/api/**', async (route) => {
      const url = route.request().url();
      calledUrls.push(url);
      const json = (data) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama_lengkap: 'Ustadz Uji' });
      if (url.includes('/api/guru/me/profil')) {
        return json({
          nama_lengkap: 'Ustadz Uji',
          akses_sekolah: '{"1":["input_diniyah","rapor_keseharian","input_tahfiz","input_tahsin"]}'
        });
      }
      if (url.split('?')[0].endsWith('/api/guru/sekolah')) {
        return json({
          data: [
            {
              id: 1,
              nama_sekolah: 'SD Nawawi',
              fitur: '["input_diniyah","rapor_keseharian","input_tahfiz","input_tahsin"]'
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
      if (url.includes('/api/guru/me/presensi/')) return json({});
      if (url.includes('/api/guru/sekolah/1/kelas')) {
        return json([{ id: 1, nama_kelas: '1', rombel: 'A', jumlah_siswa: 1 }]);
      }
      if (url.includes('/materi-tahfiz')) return json(JUZ_30_MATERI);
      if (url.includes('/tahfiz/indikator')) return json({ indikator: [] });
      if (url.includes('/tahfiz-masal')) return json([]);
      return json([]);
    });

    await page.goto('/guru/input-nilai/tahfiz', { waitUntil: 'networkidle' });
    await expect
      .poll(() => calledUrls.some((u) => u.includes('/tahfiz-masal')), { timeout: 6000 })
      .toBe(true);

    expect(calledUrls.some((u) => u.includes('/mapel-diniyah') || u.includes('/nilai-diniyah'))).toBe(false);
    expect(calledUrls.some((u) => u.includes('/keseharian/'))).toBe(false);
  });
});
