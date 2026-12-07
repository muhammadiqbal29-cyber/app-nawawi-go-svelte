import { test, expect } from '@playwright/test';

const KRITERIA_V2 = [
  { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa' },
  { min: 80, max: 89, arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik' },
  { min: 70, max: 79, arab: 'جَيِّد', indo: 'Baik' },
  { min: 60, max: 69, arab: 'مَقْبُول', indo: 'Cukup' },
  { min: 0, max: 59, arab: 'رَاسِب', indo: 'Mengulang' }
];

const BANK_RULES = [
  {
    id: 1,
    kelancaran: 'Mumtaz',
    tajwid: 'Mumtaz',
    makharij: 'Mumtaz',
    teks_catatan: 'Catatan khusus Mumtaz.'
  },
  {
    id: 2,
    kelancaran: 'Jayyid',
    tajwid: 'Jayyid',
    makharij: 'Jayyid',
    teks_catatan: 'Catatan khusus Jayyid untuk nilai 70-79.'
  },
  {
    id: 3,
    kelancaran: "Dha'if",
    tajwid: 'Semua Kriteria',
    makharij: 'Semua Kriteria',
    teks_catatan: 'Catatan bimbingan khusus Dhaif.'
  }
];

async function installAlquranCatatanMocks(page) {
  const savedPayloads = [];

  await page.route('http://localhost:8080/api/**', async (route) => {
    const req = route.request();
    const url = req.url();
    const json = (data, status = 200) =>
      route.fulfill({
        status,
        contentType: 'application/json',
        body: JSON.stringify(data)
      });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) {
      return json({
        id: 15,
        role: 'guru',
        nama_lengkap: 'Ustadz Rizal',
        fitur_akses: ['paket_alquran', 'input_tahfiz_v2', 'input_tasmi_v2']
      });
    }
    if (url.includes('/api/guru/tahun-ajaran')) {
      return json([{ id: 2, nama_tahun: '2026/2027', status: 'Active', semesters: [{ id: 3, nama_semester: 'Ganjil', status_aktif: true }] }]);
    }
    if (url.includes('/api/guru/sekolah/1/konfigurasi-nilai-tahfiz')) {
      return json({ kriteria_penilaian: KRITERIA_V2, pembagi: 1 });
    }
    if (url.includes('/api/guru/sekolah/1/materi-tahfiz')) {
      return json([{ id: 1, nama_materi: 'An-Naba', juz: 30, urutan: 1 }]);
    }
    if (url.includes('/api/guru/sekolah/1')) {
      return json({ id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', fitur: '["paket_alquran","input_tahfiz_v2","input_tasmi_v2"]' });
    }
    if (url.includes('/api/guru/sekolah')) {
      return json([{ id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', jenjang: 'SMP', fitur: '["paket_alquran","input_tahfiz_v2","input_tasmi_v2"]' }]);
    }
    if (url.includes('/api/guru/bank-catatan-tahfiz-v2')) {
      return json(BANK_RULES);
    }

    if (url.includes('/api/guru/catatan-rapor') && req.method() === 'POST') {
      const payload = JSON.parse(req.postData() || '{}');
      savedPayloads.push(payload);
      return json({ status: 'success', message: 'Catatan berhasil disimpan' });
    }

    if (url.includes('/api/guru/kelas/10/catatan-rapor')) {
      return json({
        catatan: [{ siswa_id: 2, catatan: 'Catatan existing guru lain' }]
      });
    }

    if (url.includes('/api/guru/kelas/10/tahfiz-v2-masal') || url.includes('/api/guru/kelas/10/tasmi-v2-masal') || url.includes('/api/guru/kelas/10/tahfiz-masal') || url.includes('/api/guru/kelas/10/tasmi-masal')) {
      return json([
        {
          siswa: { id: 1, nama_lengkap: 'Ahmad Jayyid', nisn: '1001' },
          nilai: { id: 11, nilai_akhir: 73, jumlah_materi: 1 },
          details: [{ id: 1, nama_materi: 'An-Naba', skor_kelancaran: 72, skor_tajwid: 74, skor_makharijul_huruf: 73, total_poin: 219 }]
        },
        {
          siswa: { id: 2, nama_lengkap: 'Budi Mumtaz', nisn: '1002' },
          nilai: { id: 12, nilai_akhir: 96, jumlah_materi: 1 },
          details: [{ id: 2, nama_materi: 'An-Naba', skor_kelancaran: 96, skor_tajwid: 96, skor_makharijul_huruf: 96, total_poin: 288 }]
        },
        {
          siswa: { id: 3, nama_lengkap: 'Candra Kosong', nisn: '1003' },
          nilai: null,
          details: []
        }
      ]);
    }

    if (url.includes('/api/guru/kelas/10/siswa')) {
      return json({
        data: [
          { id: 1, nama_lengkap: 'Ahmad Jayyid', nisn: '1001' },
          { id: 2, nama_lengkap: 'Budi Mumtaz', nisn: '1002' }
        ]
      });
    }

    if (url.includes('/api/guru/siswa/1/catatan-rapor')) {
      return json({ catatan: '' });
    }
    if (url.includes('/api/guru/siswa/1/riwayat-tasmi')) {
      return json({
        riwayat: [{ tahap: 1, juz_yang_diujikan: '30', nilai_akhir: 73, jumlah_materi: 1, catatan: '' }]
      });
    }
    if (url.includes('/api/guru/siswa/1/nilai-tahfiz') || url.includes('/api/guru/siswa/1/nilai-tasmi')) {
      return json({
        siswa: { id: 1, nama_lengkap: 'Ahmad Jayyid', nisn: '1001' },
        kelas: { id: 10, nama_kelas: 'VII A' },
        semester: { id: 3, nama_semester: 'Ganjil' },
        tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
        nilai: { id: 11, juz_yang_diujikan: '30', nilai_akhir: 73, jumlah_materi: 1, catatan: '' },
        details: [{ id: 1, nama_materi: 'An-Naba', juz: 30, skor_kelancaran: 72, skor_tajwid: 74, skor_makharijul_huruf: 73, total_poin: 219 }],
        sambung_ayat: []
      });
    }

    return json({});
  });

  return savedPayloads;
}

test.describe('Generate catatan per anak Paket Al-Quran', () => {
  test('catatan-masal menghapus Generate Otomatis massal dan menyediakan Generate + Simpan per anak tanpa menimpa siswa lain', async ({
    page
  }) => {
    const savedPayloads = await installAlquranCatatanMocks(page);

    await page.goto(
      '/guru/rapor/ujian-tahfiz-v2/kelas/10/catatan-masal?kelas=VII%20A&rombel=A&sekolah_id=1&tahun_ajaran_id=2&semester_id=3'
    );

    // Tidak boleh ada tombol Generate Otomatis massal di header
    await expect(page.getByRole('button', { name: /Generate Otomatis/i })).toHaveCount(0);

    const rowAhmad = page.locator('tbody tr').filter({ hasText: 'Ahmad Jayyid' });
    const rowBudi = page.locator('tbody tr').filter({ hasText: 'Budi Mumtaz' });
    const rowCandra = page.locator('tbody tr').filter({ hasText: 'Candra Kosong' });

    await expect(rowCandra.getByRole('button', { name: /Generate/i })).toBeDisabled();
    await expect(rowBudi.locator('textarea')).toHaveValue('Catatan existing guru lain');

    // Klik Generate khusus baris Ahmad (nilai 73 = Jayyid, BUKAN Mumtaz!)
    await rowAhmad.getByRole('button', { name: /Generate/i }).click();
    await expect(rowAhmad.locator('textarea')).toHaveValue(
      'Catatan khusus Jayyid untuk nilai 70-79.'
    );
    await expect(rowBudi.locator('textarea')).toHaveValue('Catatan existing guru lain');

    // Klik Simpan khusus baris Ahmad -> POST hanya mengirim 1 siswa (id 1)
    await rowAhmad.getByRole('button', { name: /^Simpan$/i }).click();
    await expect.poll(() => savedPayloads.length).toBe(1);
    expect(savedPayloads[0].jenis_rapor).toBe('tahfiz');
    expect(savedPayloads[0].data).toEqual([
      { siswa_id: 1, catatan: 'Catatan khusus Jayyid untuk nilai 70-79.' }
    ]);
  });

  test('kelulusan-v2 catatan-masal memakai Generate & Simpan per baris anak saja', async ({
    page
  }) => {
    const savedPayloads = await installAlquranCatatanMocks(page);

    await page.goto(
      '/guru/rapor/kelulusan-v2/kelas/10/catatan-masal?kelas=IX%20A&rombel=A&sekolah_id=1&tahun_ajaran_id=2&semester_id=3'
    );

    await expect(page.getByRole('button', { name: /Generate Otomatis/i })).toHaveCount(0);

    const rowAhmad = page.locator('tbody tr').filter({ hasText: 'Ahmad Jayyid' });
    const rowBudi = page.locator('tbody tr').filter({ hasText: 'Budi Mumtaz' });

    await rowAhmad.getByRole('button', { name: /Generate/i }).click();
    await expect(rowAhmad.locator('textarea')).toHaveValue(
      'Selamat atas kelulusannya. Semoga hafalan yang telah dicapai menjadi berkah.'
    );
    await expect(rowBudi.locator('textarea')).toHaveValue('Catatan existing guru lain');

    await page.getByRole('button', { name: /Simpan Perubahan/i }).click();
    await expect.poll(() => savedPayloads.length).toBe(1);
    expect(savedPayloads[0].data).toEqual([
      {
        siswa_id: 1,
        catatan: 'Selamat atas kelulusannya. Semoga hafalan yang telah dicapai menjadi berkah.'
      }
    ]);
  });

  test('halaman rapor individu [siswaId] ujian-tahfiz-v2 dan tasmi-v2 punya tombol Generate Catatan & Simpan Catatan per anak', async ({
    page
  }) => {
    const savedPayloads = await installAlquranCatatanMocks(page);

    await page.goto(
      '/guru/rapor/ujian-tahfiz-v2/1?sekolah_id=1&tahun_ajaran_id=2&semester_id=3'
    );

    const editorTextarea = page.locator('#single-rapor-catatan-input');
    await expect(editorTextarea).toBeVisible();

    await page.getByRole('button', { name: /Generate Catatan/i }).click();
    await expect(editorTextarea).toHaveValue('Catatan khusus Jayyid untuk nilai 70-79.');
    await expect(page.locator('.catatan-box p').nth(1)).toHaveText(
      'Catatan khusus Jayyid untuk nilai 70-79.'
    );

    await page.getByRole('button', { name: /Simpan Catatan/i }).click();
    await expect.poll(() => savedPayloads.length).toBe(1);
    expect(savedPayloads[0]).toMatchObject({
      jenis_rapor: 'tahfiz',
      data: [{ siswa_id: 1, catatan: 'Catatan khusus Jayyid untuk nilai 70-79.' }]
    });

    await page.goto(
      '/guru/rapor/tasmi-v2/1?sekolah_id=1&tahun_ajaran_id=2&semester_id=3'
    );
    await expect(page.locator('#single-rapor-catatan-input')).toBeVisible();
    await page.getByRole('button', { name: /Generate Catatan/i }).click();
    await expect(page.locator('#single-rapor-catatan-input')).toHaveValue(
      'Catatan khusus Jayyid untuk nilai 70-79.'
    );
  });
});
