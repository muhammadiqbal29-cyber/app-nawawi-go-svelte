import { test, expect } from '@playwright/test';

const DEFAULT_KRITERIA = [
  { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa' },
  { min: 80, max: 89, arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik' },
  { min: 70, max: 79, arab: 'جَيِّد', indo: 'Baik' },
  { min: 60, max: 69, arab: 'مَقْبُول', indo: 'Cukup' },
  { min: 0, max: 59, arab: 'رَاسِب', indo: 'Mengulang' }
];

const BANK_DINIYAH = [
  {
    id: 1,
    predikat: 'Mumtaz',
    teks_catatan: 'Bank Mumtaz: unggul di [MAPEL_TERTINGGI], murajaah [MAPEL_TERENDAH].'
  },
  {
    id: 2,
    predikat: 'Jayyid Jiddan',
    teks_catatan: 'Bank Jayyid Jiddan: unggul di [MAPEL_TERTINGGI], tingkatkan [MAPEL_TERENDAH].'
  },
  {
    id: 3,
    predikat: "Dha'if",
    teks_catatan: "Bank Dha'if: perhatian ekstra di [MAPEL_TERENDAH]."
  }
];

test('Catatan Masal Diniyah memakai Bank Catatan Admin, pembulatan batas desimal, dan menjaga siswa kosong', async ({
  page
}) => {
  const savedPayloads = [];

  await page.addInitScript(() => localStorage.setItem('siakad_role', 'guru'));

  await page.route('http://localhost:8080/api/**', async (route) => {
    const req = route.request();
    const url = req.url();
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) {
      return json({ id: 5, role: 'guru', nama_lengkap: 'Ust. Diniyah', fitur_akses: ['input_diniyah'] });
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
    if (url.includes('/api/guru/sekolah/1/konfigurasi-nilai-diniyah')) {
      return json({ kriteria_penilaian: DEFAULT_KRITERIA, aktif: true });
    }
    if (url.includes('/api/guru/sekolah/1')) {
      return json({ id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', jenjang: 'SMP', fitur: '["input_diniyah"]' });
    }
    if (url.includes('/api/guru/sekolah')) {
      return json([{ id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', jenjang: 'SMP', fitur: '["input_diniyah"]' }]);
    }
    if (url.includes('/api/guru/bank-catatan-diniyah')) {
      return json(BANK_DINIYAH);
    }
    if (url.includes('/api/guru/kelas/10/rapor-diniyah-masal')) {
      return json([
        {
          siswa: { id: 101, nama_lengkap: 'Ahmad Desimal', nisn: '1001' },
          mapel_nilai: [
            { mapel: { nama_mapel: 'Fikih' }, nilai: { rata_uh: 90, murni_pts: 90, na_pts: 90, pas: 90, nilai_rapor: 90 } },
            { mapel: { nama_mapel: 'Akhlaq' }, nilai: { rata_uh: 89, murni_pts: 89, na_pts: 89, pas: 89, nilai_rapor: 89 } }
          ]
        },
        {
          siswa: { id: 102, nama_lengkap: 'Budi Baik', nisn: '1002' },
          mapel_nilai: [
            { mapel: { nama_mapel: 'Hadits' }, nilai: { rata_uh: 88, murni_pts: 88, na_pts: 88, pas: 88, nilai_rapor: 88 } },
            { mapel: { nama_mapel: 'Tauhid' }, nilai: { rata_uh: 82, murni_pts: 82, na_pts: 82, pas: 82, nilai_rapor: 82 } }
          ]
        },
        {
          siswa: { id: 103, nama_lengkap: 'Zaki Kosong', nisn: '1003' },
          mapel_nilai: [
            { mapel: { nama_mapel: 'Fikih' }, nilai: { rata_uh: 0, murni_pts: 0, na_pts: 0, pas: 0, nilai_rapor: 0 } }
          ]
        }
      ]);
    }
    if (url.includes('/api/guru/kelas/10/catatan-rapor')) {
      return json({ catatan: [] });
    }
    if (url.includes('/api/guru/catatan-rapor') && req.method() === 'POST') {
      savedPayloads.push(JSON.parse(req.postData() || '{}'));
      return json({ status: 'success', message: 'Catatan berhasil disimpan' });
    }
    return json({});
  });

  await page.goto(
    '/guru/rapor/diniyah/kelas/10/catatan-masal?rombel=A&sekolah_id=1&tahun_ajaran_id=2&semester_id=3&kelas=VII%20A',
    { waitUntil: 'networkidle' }
  );

  const rowAhmad = page.locator('tbody tr', { hasText: 'Ahmad Desimal' });
  const rowBudi = page.locator('tbody tr', { hasText: 'Budi Baik' });
  const rowZaki = page.locator('tbody tr', { hasText: 'Zaki Kosong' });

  await expect(rowAhmad.locator('.badge')).toHaveText('89.5');
  await expect(rowBudi.locator('.badge')).toHaveText('85.0');
  await expect(rowZaki.locator('.badge')).toHaveText('-');

  // Siswa belum bernilai tidak bisa di-generate
  await expect(rowZaki.getByRole('button', { name: 'Generate' })).toBeDisabled();
  await expect(rowZaki.getByRole('button', { name: 'Simpan' })).toBeDisabled();

  // 1. Generate & Simpan per siswa hanya untuk Ahmad (Budi dan Zaki tidak berubah & tidak terkirim)
  await rowAhmad.getByRole('button', { name: 'Generate' }).click();
  await expect(rowAhmad.locator('textarea')).toHaveValue('Bank Mumtaz: unggul di Fikih, murajaah Akhlaq.');
  await expect(rowBudi.locator('textarea')).toHaveValue('');
  await expect(rowZaki.locator('textarea')).toHaveValue('');

  await rowAhmad.getByRole('button', { name: 'Simpan' }).click();
  await expect.poll(() => savedPayloads.length).toBe(1);
  expect(savedPayloads[0]).toMatchObject({
    sekolah_id: 1,
    tahun_ajaran_id: 2,
    semester_id: 3,
    jenis_rapor: 'diniyah',
    data: [{ siswa_id: 101, catatan: 'Bank Mumtaz: unggul di Fikih, murajaah Akhlaq.' }]
  });

  // 2. Generate hanya untuk Budi, lalu Simpan Perubahan di atas -> hanya mengirim Budi (dirty row)
  await rowBudi.getByRole('button', { name: 'Generate' }).click();
  await expect(rowBudi.locator('textarea')).toHaveValue('Bank Jayyid Jiddan: unggul di Hadits, tingkatkan Tauhid.');

  await page.getByRole('button', { name: /Simpan Perubahan \(1\)/i }).click();
  await expect.poll(() => savedPayloads.length).toBe(2);
  expect(savedPayloads[1]).toMatchObject({
    sekolah_id: 1,
    tahun_ajaran_id: 2,
    semester_id: 3,
    jenis_rapor: 'diniyah',
    data: [{ siswa_id: 102, catatan: 'Bank Jayyid Jiddan: unggul di Hadits, tingkatkan Tauhid.' }]
  });
});
