import { test, expect } from '@playwright/test';

const SAMPLE_SEKOLAH = {
  id: 1,
  nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
  jenjang: 'SMP',
  alamat: 'Jl. Tjilik Riwut KM 8',
  kepala_sekolah: 'M. HUSAINI, S.Pd.I.'
};

test.describe('Uji Sambung Ayat V2 skala angka 1-100', () => {
  test('input nilai V2 memakai input angka 1-100 tanpa tombol predikat A/B/C/D dan menyimpan via syncManager', async ({
    page
  }) => {
    let savedSambungPayloads = [];
    let initialSambung = [{ juz: 28, nilai: null, predikat: 'A', keterangan: '' }];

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
      if (url.includes('/materi-tahfiz')) {
        return json([
          { id: 1, nama_materi: 'Al-Mulk', juz: 29, urutan: 1, aktif: true },
          { id: 2, nama_materi: 'An-Naba', juz: 30, urutan: 2, aktif: true }
        ]);
      }
      if (url.includes('/tahfiz/indikator')) {
        return json({
          aktif_sambung_ayat: true,
          indikator: [
            { id: 1, kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 100, urutan: 1, aktif: true },
            { id: 2, kode: 'tajwid', nama: 'Tajwid', skor_min: 0, skor_maks: 100, urutan: 2, aktif: true },
            { id: 3, kode: 'makharijul_huruf', nama: 'Makharijul Huruf', skor_min: 0, skor_maks: 100, urutan: 3, aktif: true }
          ]
        });
      }
      if (url.includes('/sambung-ayat') && req.method() === 'POST') {
        const body = JSON.parse(req.postData() || '{}');
        savedSambungPayloads.push(body);
        initialSambung = body.items || [];
        return json({ message: 'OK', sambung_ayat: initialSambung });
      }
      if (url.includes('/nilai-tahfiz')) {
        return json({
          nilai: { juz_yang_diujikan: '30', nilai_akhir: 85 },
          details: [],
          sambung_ayat: initialSambung
        });
      }
      return json([]);
    });

    // 1. Mode semester -> kartu Sambung Ayat tampil tanpa tombol A/B/C/D
    await page.goto('/guru/input-nilai-v2/1?sekolah_id=1&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3', {
      waitUntil: 'networkidle'
    });

    await expect(page.locator('.sambung-ayat-card')).toBeVisible();
    await expect(page.locator('.btn-predikat')).toHaveCount(0);
    await expect(page.locator('.sambung-legacy-badge')).toContainText('Data lama: A');

    // Pilih Juz 29 dari dropdown -> belum langsung kirim POST karena nilai masih kosong
    await page.locator('.sambung-select-juz').selectOption('29');
    const inputJuz29 = page.locator('#sambung-nilai-29');
    await expect(inputJuz29).toBeVisible();
    await expect(inputJuz29).toHaveValue('');
    expect(savedSambungPayloads).toHaveLength(0);

    // Input > 100 diklamp ke 100, lalu isi 92 dan blur -> tersimpan sebagai angka 92 tanpa predikat
    await inputJuz29.fill('105');
    await expect(inputJuz29).toHaveValue('100');
    await inputJuz29.fill('92');
    await inputJuz29.blur();

    await expect.poll(() => savedSambungPayloads.length).toBeGreaterThan(0);
    const lastPayload = savedSambungPayloads[savedSambungPayloads.length - 1];
    const juz29 = lastPayload.items.find((i) => i.juz === 29);
    const juz28 = lastPayload.items.find((i) => i.juz === 28);
    expect(juz29).toMatchObject({ juz: 29, nilai: 92, predikat: '' });
    expect(juz28).toMatchObject({ juz: 28, nilai: null, predikat: 'A' });

    // 2. Mode kelulusan -> kartu Sambung Ayat tetap tersembunyi
    await page.goto('/guru/input-nilai-v2/1?sekolah_id=1&jenis_penilaian=kelulusan&tahun_ajaran_id=2&semester_id=3', {
      waitUntil: 'networkidle'
    });
    await expect(page.locator('.sambung-ayat-card')).toHaveCount(0);
  });

  test('Rapor Tahfiz V2 (satuan & masal) menampilkan nilai angka saja tanpa predikat dan terpisah dari nilai akhir', async ({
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
      if (url.includes('/materi-tahfiz')) {
        return json([{ id: 1, nama_materi: 'An-Naba', juz: 30, urutan: 1, aktif: true }]);
      }
      if (url.includes('/catatan-rapor')) {
        return json(url.includes('/kelas/') ? { catatan: [] } : { catatan: '' });
      }
      if (url.includes('/api/guru/sekolah/1')) return json(SAMPLE_SEKOLAH);
      if (url.includes('/tahfiz/indikator')) {
        return json({
          aktif_sambung_ayat: true,
          indikator: [
            { id: 1, kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 100, urutan: 1, aktif: true },
            { id: 2, kode: 'tajwid', nama: 'Tajwid', skor_min: 0, skor_maks: 100, urutan: 2, aktif: true },
            { id: 3, kode: 'makharijul_huruf', nama: 'Makharijul Huruf', skor_min: 0, skor_maks: 100, urutan: 3, aktif: true }
          ]
        });
      }
      if (url.includes('/tahfiz-masal') || url.includes('/tahfiz-v2-masal')) {
        return json([
          {
            siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
            sekolah: SAMPLE_SEKOLAH,
            kelas: { id: 10, nama_kelas: 'VII' },
            riwayat: { id: 1, kelas_id: 10, rombel: 'A' },
            semester: { id: 3, tipe_semester: 'Ganjil' },
            tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
            nilai: { juz_yang_diujikan: '30', nilai_akhir: 80 },
            details: [
              {
                nama_materi: 'An-Naba',
                juz: 30,
                urutan: 1,
                skor_kelancaran: 80,
                skor_tajwid: 80,
                skor_makharijul_huruf: 80,
                total_poin: 240
              }
            ],
            sambung_ayat: [
              { juz: 29, nilai: 92, predikat: '' },
              { juz: 28, nilai: null, predikat: '' } // kosong tidak ikut tampil
            ]
          }
        ]);
      }
      if (url.includes('/nilai-tahfiz')) {
        return json({
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
          kelas: { id: 10, nama_kelas: 'VII' },
          riwayat: { id: 1, kelas_id: 10, rombel: 'A' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          nilai: { juz_yang_diujikan: '30', nilai_akhir: 80 },
          details: [
            {
              nama_materi: 'An-Naba',
              juz: 30,
              urutan: 1,
              skor_kelancaran: 80,
              skor_tajwid: 80,
              skor_makharijul_huruf: 80,
              total_poin: 240
            }
          ],
          sambung_ayat: [
            { juz: 29, nilai: 92, predikat: '' },
            { juz: 28, nilai: null, predikat: '' }
          ]
        });
      }
      return json([]);
    });

    // Rapor satuan
    await page.goto('/guru/rapor/ujian-tahfiz-v2/1?sekolah_id=1', { waitUntil: 'networkidle' });
    const saTableSingle = page.locator('.sambung-ayat-table');
    await expect(saTableSingle).toContainText('Nilai');
    await expect(saTableSingle.locator('tbody tr')).toHaveCount(1);
    await expect(saTableSingle.locator('tbody tr').first()).toContainText('Juz 29');
    await expect(saTableSingle.locator('tbody tr').first().locator('strong')).toHaveText('92');
    await expect(saTableSingle).not.toContainText('Mumtaz');
    await expect(
      page.locator('tr.tfoot-row', { hasText: 'Rata-rata Nilai (Skala 100)' }).locator('.tfoot-value')
    ).toHaveText('80');

    // Rapor masal
    await page.goto('/guru/rapor/ujian-tahfiz-v2/kelas/10/masal?sekolah_id=1', {
      waitUntil: 'networkidle'
    });
    const saTableMasal = page.locator('.sambung-ayat-table').first();
    await expect(saTableMasal).toContainText('Nilai');
    await expect(saTableMasal.locator('tbody tr')).toHaveCount(1);
    await expect(saTableMasal.locator('tbody tr').first().locator('strong')).toHaveText('92');
    await expect(saTableMasal).not.toContainText('Mumtaz');
  });
});
