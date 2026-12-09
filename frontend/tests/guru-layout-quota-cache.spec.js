import { test, expect } from '@playwright/test';

test('kembali dari halaman cetak tidak mengulang fetch profil, sekolah, dan tahun ajaran', async ({ page }) => {
  const counts = { profile: 0, schools: 0, years: 0 };

  await page.addInitScript(() => localStorage.setItem('siakad_role', 'guru'));
  await page.route('http://localhost:8080/api/**', async (route) => {
    const url = route.request().url();
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.endsWith('/api/system/status')) return json({ maintenance_mode: false });
    if (url.endsWith('/api/me')) return json({ id: 1, role: 'guru', nama: 'Guru Test' });
    if (url.endsWith('/api/guru/me/profil')) {
      counts.profile += 1;
      return json({ nama_lengkap: 'Guru Test', akses_sekolah: '{"1":["input_tahsin"]}' });
    }
    if (url.endsWith('/api/guru/sekolah')) {
      counts.schools += 1;
      return json({ data: [{ id: 1, nama_sekolah: 'SMP Test', fitur: '["input_tahsin"]' }] });
    }
    if (url.includes('/api/guru/tahun-ajaran')) {
      counts.years += 1;
      return json([
        {
          id: 1,
          nama_tahun: '2026/2027',
          status: 'Active',
          semesters: [{ id: 1, tipe_semester: 'Ganjil', status_aktif: true }]
        }
      ]);
    }
    if (url.includes('/api/guru/me/presensi/')) return json({});
    if (url.includes('/tahsin-masal')) return json([]);
    if (url.includes('/nilai-tahsin-v2') || url.includes('/nilai-tahsin')) {
      return json({
        siswa: { id: 33, nama_lengkap: 'Siswa Test' },
        sekolah: { id: 1, nama_sekolah: 'SMP Test', logo_base64: 'data:image/png;base64,dGVzdA==' },
        riwayat: { rombel: 'A' },
        kelas: { nama_kelas: '7A' },
        tahun_ajaran: { id: 1, nama_tahun: '2026/2027' },
        semester: { id: 1, tipe_semester: 'Ganjil' },
        nilai: null,
        details: [],
        indikator_list: []
      });
    }
    if (url.endsWith('/api/guru/sekolah/1')) {
      return json({ id: 1, nama_sekolah: 'SMP Test', logo_base64: 'data:image/png;base64,dGVzdA==' });
    }
    if (url.includes('/catatan-rapor')) return json({ catatan: '' });
    return json({ data: [] });
  });

  await page.goto('/guru/input-nilai/tahsin/kelas/1');
  await expect.poll(() => counts).toEqual({ profile: 1, schools: 1, years: 1 });

  await page.evaluate(() => {
    const link = document.createElement('a');
    link.href = '/guru/rapor/tahsin/33?sekolah_id=1';
    document.body.append(link);
    link.click();
  });
  await page.waitForURL('**/guru/rapor/tahsin/33?sekolah_id=1');
  await expect(page.locator('.header-section').first()).toBeVisible();

  await page.evaluate(() => {
    const link = document.createElement('a');
    link.href = '/guru/input-nilai/tahsin/kelas/1';
    document.body.append(link);
    link.click();
  });
  await page.waitForURL('**/guru/input-nilai/tahsin/kelas/1');
  await expect.poll(() => counts).toEqual({ profile: 1, schools: 1, years: 1 });
});
