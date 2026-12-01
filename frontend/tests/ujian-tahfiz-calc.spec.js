import { test, expect } from '@playwright/test';

const SAMPLE_SEKOLAH = {
  id: 1,
  nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
  jenjang: 'SMP',
  alamat: 'Jl. Tjilik Riwut KM 8',
  kepala_sekolah: 'M. HUSAINI, S.Pd.I.'
};

const JUZ_30_MATERI = [
  { id: 1, nama_materi: 'An-Naba', juz: 30, urutan: 1, aktif: true },
  { id: 2, nama_materi: "An-Nazi'at", juz: 30, urutan: 2, aktif: true },
  { id: 3, nama_materi: 'Abasa', juz: 30, urutan: 3, aktif: true }
];

test.describe('Ujian Tahfiz Semester: pembagi & tampilan mengikuti surah disetor', () => {
  test('input nilai V1 & V2 preview rata-rata dibagi jumlah surah disetor, bukan seluruh surah juz', async ({
    page
  }) => {
    await page.addInitScript(() => {
      localStorage.clear();
      localStorage.setItem('siakad_role', 'guru');
      localStorage.setItem('siakad_active_sekolah_id', '1');
      localStorage.setItem('siakad_active_ta_id', '2');
      localStorage.setItem('siakad_active_sem_id', '3');
    });

    await page.route('http://localhost:8080/api/**', async (route) => {
      const req = route.request();
      const url = req.url();
      const json = (data) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad' });
      if (url.includes('/materi-tahfiz')) return json(JUZ_30_MATERI);
      if (url.includes('/nilai-tahfiz-v2/juz') || url.includes('/nilai-tahfiz/juz')) {
        return json({ message: 'OK', nilai: { juz_yang_diujikan: '30' } });
      }
      if (url.includes('/nilai-tahfiz-v2/detail')) {
        return json({ nilai: { juz_yang_diujikan: '30', nilai_akhir: 90 }, detail: {} });
      }
      if (url.includes('/nilai-tahfiz/detail')) {
        return json({ nilai: { juz_yang_diujikan: '30', nilai_akhir: 100 }, detail: {} });
      }
      if (url.includes('/nilai-tahfiz-v2')) {
        return json({
          nilai: { juz_yang_diujikan: '30', nilai_akhir: 90 },
          details: [
            {
              nama_materi: 'An-Naba',
              juz: 30,
              urutan: 1,
              skor_kelancaran: 90,
              skor_tajwid: 90,
              skor_makharijul_huruf: 90,
              total_poin: 270
            }
          ],
          sambung_ayat: []
        });
      }
      if (url.includes('/nilai-tahfiz')) {
        return json({
          nilai: { juz_yang_diujikan: '30', nilai_akhir: 100 },
          details: [
            {
              nama_materi: 'An-Naba',
              juz: 30,
              urutan: 1,
              skor_hafalan: 5,
              skor_kelancaran: 5,
              skor_mad: 5,
              skor_tajwid: 5,
              skor_makharijul_huruf: 5,
              total_poin: 25
            }
          ]
        });
      }
      return json([]);
    });

    await page.goto('/guru/input-nilai/1?sekolah_id=1&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3', {
      waitUntil: 'networkidle'
    });
    await expect(page.locator('.juz-badge-pill')).toContainText('1 Juz (3 Surah)');
    await expect(page.locator('tfoot tr', { hasText: 'Jumlah Materi Disetor' }).locator('.summary-value')).toHaveText('1');
    await expect(page.locator('tfoot tr', { hasText: 'Preview Rata-rata Poin' }).locator('.final-score')).toHaveText('100');

    await page.goto('/guru/input-nilai-v2/1?sekolah_id=1&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3', {
      waitUntil: 'networkidle'
    });
    await expect(page.locator('.juz-badge-pill')).toContainText('1 Juz (3 Surah)');
    await expect(page.locator('tfoot tr', { hasText: 'Jumlah Materi Disetor' }).locator('.summary-value')).toHaveText('1');
    await expect(page.locator('tfoot tr', { hasText: 'Preview Rata-rata Poin' }).locator('.final-score')).toHaveText('90');
  });

  test('rapor ujian tahfiz V1 & V2 (satuan & masal) hanya tampilkan surah yang disetor tanpa padding 0 se-Juz', async ({
    page
  }) => {
    await page.addInitScript(() => localStorage.setItem('siakad_role', 'guru'));

    await page.route('http://localhost:8080/api/**', async (route) => {
      const url = route.request().url();
      const json = (data) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad' });
      if (url.includes('/konfigurasi-nilai')) return json({ kriteria_penilaian: [], pembagi: 1 });
      if (url.includes('/materi-tahfiz')) return json(JUZ_30_MATERI);
      if (url.includes('/catatan-rapor')) {
        return json(url.includes('/kelas/') ? { catatan: [] } : { catatan: '' });
      }
      if (url.includes('/api/guru/sekolah/1')) return json(SAMPLE_SEKOLAH);

      if (url.includes('/tahfiz-masal')) {
        return json([
          {
            siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
            sekolah: SAMPLE_SEKOLAH,
            kelas: { id: 10, nama_kelas: 'VII' },
            riwayat: { id: 1, kelas_id: 10, rombel: 'A' },
            semester: { id: 3, tipe_semester: 'Ganjil' },
            tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
            nilai: { juz_yang_diujikan: '30', nilai_akhir: null },
            details: [
              {
                nama_materi: 'An-Naba',
                juz: 30,
                urutan: 1,
                skor_hafalan: 5,
                skor_kelancaran: 5,
                skor_mad: 5,
                skor_tajwid: 5,
                skor_makharijul_huruf: 5,
                total_poin: 25
              }
            ]
          }
        ]);
      }

      if (url.includes('/tahfiz-v2-masal')) {
        return json([
          {
            siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
            sekolah: SAMPLE_SEKOLAH,
            kelas: { id: 10, nama_kelas: 'VII' },
            riwayat: { id: 1, kelas_id: 10, rombel: 'A' },
            semester: { id: 3, tipe_semester: 'Ganjil' },
            tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
            nilai: { juz_yang_diujikan: '30', nilai_akhir: null },
            details: [
              {
                nama_materi: 'An-Naba',
                juz: 30,
                urutan: 1,
                skor_kelancaran: 90,
                skor_tajwid: 90,
                skor_makharijul_huruf: 90,
                total_poin: 270
              }
            ],
            sambung_ayat: []
          }
        ]);
      }

      if (url.includes('/nilai-tahfiz-v2')) {
        return json({
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
          kelas: { id: 10, nama_kelas: 'VII' },
          riwayat: { id: 1, kelas_id: 10, rombel: 'A' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          nilai: { juz_yang_diujikan: '30', nilai_akhir: null },
          details: [
            {
              nama_materi: 'An-Naba',
              juz: 30,
              urutan: 1,
              skor_kelancaran: 90,
              skor_tajwid: 90,
              skor_makharijul_huruf: 90,
              total_poin: 270
            }
          ],
          sambung_ayat: []
        });
      }

      if (url.includes('/nilai-tahfiz')) {
        return json({
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
          kelas: { id: 10, nama_kelas: 'VII' },
          riwayat: { id: 1, kelas_id: 10, rombel: 'A' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          nilai: { juz_yang_diujikan: '30', nilai_akhir: null },
          details: [
            {
              nama_materi: 'An-Naba',
              juz: 30,
              urutan: 1,
              skor_hafalan: 5,
              skor_kelancaran: 5,
              skor_mad: 5,
              skor_tajwid: 5,
              skor_makharijul_huruf: 5,
              total_poin: 25
            }
          ]
        });
      }

      return json([]);
    });

    for (const check of [
      { url: '/guru/rapor/ujian-tahfiz/1?sekolah_id=1', expectedAvg: '100', expectedMax: '25 / 25' },
      { url: '/guru/rapor/ujian-tahfiz/kelas/10/masal?sekolah_id=1', expectedAvg: '100', expectedMax: '25 / 25' },
      { url: '/guru/rapor/ujian-tahfiz-v2/1?sekolah_id=1', expectedAvg: '90', expectedMax: '270 / 300' },
      { url: '/guru/rapor/ujian-tahfiz-v2/kelas/10/masal?sekolah_id=1', expectedAvg: '90', expectedMax: '270 / 300' }
    ]) {
      await page.goto(check.url, { waitUntil: 'networkidle' });
      const rows = page.locator('#tahfiz-table tbody').first().locator('tr');
      await expect(rows).toHaveCount(1);
      await expect(rows.first()).toContainText('An-Naba');
      await expect(page.locator('#tahfiz-table')).not.toContainText("An-Nazi'at");
      await expect(page.locator('#tahfiz-table')).not.toContainText('Abasa');
      await expect(page.locator('tr.tfoot-row', { hasText: 'Total Poin Diperoleh' }).locator('.tfoot-value').first()).toHaveText(check.expectedMax);
      await expect(page.locator('tr.tfoot-row', { hasText: 'Rata-rata Nilai (Skala 100)' }).locator('.tfoot-value').first()).toHaveText(check.expectedAvg);
    }
  });

  test('pengisian nilai 0 secara sengaja tetap tersimpan, ikut pembagi, dan tampil di rapor (termasuk nilai 0 murni)', async ({
    page
  }) => {
    const autosavePayloads = [];

    await page.addInitScript(() => {
      localStorage.clear();
      localStorage.setItem('siakad_role', 'guru');
      localStorage.setItem('siakad_active_sekolah_id', '1');
      localStorage.setItem('siakad_active_ta_id', '2');
      localStorage.setItem('siakad_active_sem_id', '3');
    });

    await page.route('http://localhost:8080/api/**', async (route) => {
      const req = route.request();
      const url = req.url();
      const json = (data) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad' });
      if (url.includes('/konfigurasi-nilai')) return json({ kriteria_penilaian: [], pembagi: 1 });
      if (url.includes('/materi-tahfiz')) return json(JUZ_30_MATERI);
      if (url.includes('/catatan-rapor')) {
        return json(url.includes('/kelas/') ? { catatan: [] } : { catatan: '' });
      }
      if (url.includes('/api/guru/sekolah/1')) return json(SAMPLE_SEKOLAH);

      if (url.includes('/nilai-tahfiz-v2/detail') && req.method() === 'POST') {
        const body = JSON.parse(req.postData() || '{}');
        autosavePayloads.push(body);
        return json({ nilai: { juz_yang_diujikan: '30', nilai_akhir: 45 }, detail: body });
      }
      if (url.includes('/nilai-tahfiz-v2/juz')) {
        return json({ message: 'OK', nilai: { juz_yang_diujikan: '30' } });
      }

      if (url.includes('/tahfiz-v2-masal')) {
        return json([
          {
            siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
            sekolah: SAMPLE_SEKOLAH,
            kelas: { id: 10, nama_kelas: 'VII' },
            riwayat: { id: 1, kelas_id: 10, rombel: 'A' },
            semester: { id: 3, tipe_semester: 'Ganjil' },
            tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
            nilai: { juz_yang_diujikan: '30', nilai_akhir: 0 },
            details: [
              {
                nama_materi: 'An-Naba',
                juz: 30,
                urutan: 1,
                skor_kelancaran: 0,
                skor_tajwid: 0,
                skor_makharijul_huruf: 0,
                total_poin: 0
              }
            ],
            sambung_ayat: []
          }
        ]);
      }

      if (url.includes('/nilai-tahfiz-v2')) {
        return json({
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
          kelas: { id: 10, nama_kelas: 'VII' },
          riwayat: { id: 1, kelas_id: 10, rombel: 'A' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          nilai: { juz_yang_diujikan: '30', nilai_akhir: 45 },
          details: [
            {
              nama_materi: 'An-Naba',
              juz: 30,
              urutan: 1,
              skor_kelancaran: 90,
              skor_tajwid: 90,
              skor_makharijul_huruf: 90,
              total_poin: 270
            },
            {
              nama_materi: "An-Nazi'at",
              juz: 30,
              urutan: 2,
              skor_kelancaran: 0,
              skor_tajwid: 0,
              skor_makharijul_huruf: 0,
              total_poin: 0
            }
          ],
          sambung_ayat: []
        });
      }

      if (url.includes('/nilai-tahfiz')) {
        return json({
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
          kelas: { id: 10, nama_kelas: 'VII' },
          riwayat: { id: 1, kelas_id: 10, rombel: 'A' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          nilai: { juz_yang_diujikan: '30', nilai_akhir: 0 },
          details: [
            {
              nama_materi: 'An-Naba',
              juz: 30,
              urutan: 1,
              skor_hafalan: 0,
              skor_kelancaran: 0,
              skor_mad: 0,
              skor_tajwid: 0,
              skor_makharijul_huruf: 0,
              total_poin: 0
            }
          ]
        });
      }

      return json([]);
    });

    // 1. Pada Input Nilai V2, isi nilai 0 secara sengaja ke An-Nazi'at (index 1), sementara Abasa kosong
    await page.goto('/guru/input-nilai-v2/1?sekolah_id=1&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3', {
      waitUntil: 'networkidle'
    });
    await page.locator('[data-cell="1-0"]').fill('0');
    await page.locator('[data-cell="1-1"]').fill('0');
    await page.locator('[data-cell="1-2"]').fill('0');

    await expect(page.locator('tfoot tr', { hasText: 'Jumlah Materi Disetor' }).locator('.summary-value')).toHaveText('2');
    await expect(page.locator('tfoot tr', { hasText: 'Preview Rata-rata Poin' }).locator('.final-score')).toHaveText('45');
    await expect.poll(() =>
      autosavePayloads.some(
        (p) =>
          p.nama_materi === "An-Nazi'at" &&
          p.skor_kelancaran === 0 &&
          p.skor_tajwid === 0 &&
          p.skor_makharijul_huruf === 0
      )
    ).toBe(true);

    // 2. Di Rapor V2 satuan, An-Naba (90) dan An-Nazi'at (0) tampil, sedangkan Abasa (kosong) tidak tampil
    await page.goto('/guru/rapor/ujian-tahfiz-v2/1?sekolah_id=1', { waitUntil: 'networkidle' });
    const v2Rows = page.locator('#tahfiz-table tbody').first().locator('tr');
    await expect(v2Rows).toHaveCount(2);
    await expect(v2Rows.nth(0)).toContainText('An-Naba');
    await expect(v2Rows.nth(1)).toContainText("An-Nazi'at");
    await expect(v2Rows.nth(1).locator('td').last()).toHaveText('0');
    await expect(page.locator('#tahfiz-table')).not.toContainText('Abasa');
    await expect(page.locator('tr.tfoot-row', { hasText: 'Rata-rata Nilai (Skala 100)' }).locator('.tfoot-value').first()).toHaveText('45');

    // 3. Jika hanya ada 1 surah dengan nilai sengaja diisi 0 (V1 & V2 Masal), tabel tetap tampil dengan nilai 0 & predikat Rasib
    await page.goto('/guru/rapor/ujian-tahfiz/1?sekolah_id=1', { waitUntil: 'networkidle' });
    const v1Rows = page.locator('#tahfiz-table tbody').first().locator('tr');
    await expect(v1Rows).toHaveCount(1);
    await expect(v1Rows.first()).toContainText('An-Naba');
    await expect(v1Rows.first().locator('td').last()).toHaveText('0');
    await expect(page.locator('tr.tfoot-row', { hasText: 'Rata-rata Nilai (Skala 100)' }).locator('.tfoot-value').first()).toHaveText('0');

    await page.goto('/guru/rapor/ujian-tahfiz-v2/kelas/10/masal?sekolah_id=1', { waitUntil: 'networkidle' });
    const masalRows = page.locator('#tahfiz-table tbody').first().locator('tr');
    await expect(masalRows).toHaveCount(1);
    await expect(masalRows.first()).toContainText('An-Naba');
    await expect(page.locator('tr.tfoot-row', { hasText: 'Rata-rata Nilai (Skala 100)' }).locator('.tfoot-value').first()).toHaveText('0');
  });
});
