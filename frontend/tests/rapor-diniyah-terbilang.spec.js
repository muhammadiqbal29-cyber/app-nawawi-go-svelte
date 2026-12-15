import { test, expect } from '@playwright/test';

const SAMPLE_SISWA = {
  id: 1,
  nama_lengkap: 'Ahmad Fauzan',
  nis: '24001',
  nisn: '0134567890',
  jenis_kelamin: 'L'
};

const SAMPLE_SEKOLAH = {
  id: 1,
  nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
  alamat: 'Palangka Raya',
  kepala_sekolah: 'M. HUSAINI, S.Pd.I.'
};

const SAMPLE_KELAS = { id: 10, tingkat: 'VII', nama_kelas: 'VII (Tujuh)' };
const SAMPLE_SEMESTER = { id: 3, tipe_semester: 'Ganjil' };
const SAMPLE_TAHUN = { id: 2, nama_tahun: '2026/2027' };

const SAMPLE_MAPEL_NILAI = [
  {
    mapel: { nama_mapel: 'Fikih', nama_mapel_arab: 'الفقه', kategori: 'tes_tulis' },
    nilai: { nilai_rapor: 100 }
  },
  {
    mapel: { nama_mapel: 'Muhadatsah', nama_mapel_arab: 'المحادثة', kategori: 'tes_lisan' },
    nilai: { nilai_rapor: 99.6 }
  }
];

async function installRaporDiniyahMocks(page) {
  await page.addInitScript(() => localStorage.setItem('siakad_role', 'guru'));

  await page.route('http://localhost:8080/api/**', async (route) => {
    const url = route.request().url();
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad' });
    if (url.includes('/api/guru/sekolah/1')) return json(SAMPLE_SEKOLAH);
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
    if (url.includes('/catatan-rapor')) {
      if (url.includes('/kelas/')) return json({ catatan: [{ siswa_id: 1, catatan: 'Mumtaz' }] });
      return json({ catatan: 'Mumtaz' });
    }
    if (url.includes('/rapor-diniyah-masal')) {
      return json([
        {
          siswa: SAMPLE_SISWA,
          sekolah: SAMPLE_SEKOLAH,
          kelas: SAMPLE_KELAS,
          rombel: 'A',
          semester: SAMPLE_SEMESTER,
          tahun_ajaran: SAMPLE_TAHUN,
          mapel_nilai: SAMPLE_MAPEL_NILAI
        }
      ]);
    }
    if (url.includes('/rapor-diniyah')) {
      return json({
        siswa: SAMPLE_SISWA,
        sekolah: SAMPLE_SEKOLAH,
        kelas: SAMPLE_KELAS,
        rombel: 'A',
        semester: SAMPLE_SEMESTER,
        tahun_ajaran: SAMPLE_TAHUN,
        mapel_nilai: SAMPLE_MAPEL_NILAI
      });
    }
    return json({});
  });
}

test('Rapor Diniyah satuan menuliskan "Seratus" untuk nilai 100 di kolom TULISAN', async ({ page }) => {
  await installRaporDiniyahMocks(page);
  await page.goto('/guru/rapor/diniyah/1');

  const fikihRow = page.locator('.rapor-table tbody tr', { hasText: 'Fikih' });
  await expect(fikihRow.locator('td').nth(2)).toHaveText('100');
  await expect(fikihRow.locator('td').nth(3)).toHaveText('Seratus');
  await expect(fikihRow.locator('td').nth(4)).toHaveText('مائة');
  await expect(fikihRow.locator('td').nth(5)).toHaveText('١٠٠');

  const lisanRow = page.locator('.rapor-table tbody tr', { hasText: 'Muhadatsah' });
  await expect(lisanRow.locator('td').nth(2)).toHaveText('100');
  await expect(lisanRow.locator('td').nth(3)).toHaveText('Seratus');
});

test('Rapor Diniyah masal menuliskan "Seratus" untuk nilai 100 di kolom TULISAN', async ({ page }) => {
  await installRaporDiniyahMocks(page);
  await page.goto('/guru/rapor/diniyah/kelas/10/masal');

  const fikihRow = page.locator('.rapor-table tbody tr', { hasText: 'Fikih' });
  await expect(fikihRow.locator('td').nth(2)).toHaveText('100');
  await expect(fikihRow.locator('td').nth(3)).toHaveText('Seratus');
  await expect(fikihRow.locator('td').nth(4)).toHaveText('مائة');
  await expect(fikihRow.locator('td').nth(5)).toHaveText('١٠٠');
});
