import { test, expect } from '@playwright/test';

test('Admin dapat menambah siswa secara manual dengan tanggal lahir DD/MM/YYYY tanpa loncat tahun', async ({
  page
}) => {
  const createdPayloads = [];

  await page.addInitScript(() => localStorage.setItem('siakad_role', 'admin'));

  await page.route('http://localhost:8080/api/**', async (route) => {
    const req = route.request();
    const url = req.url();
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) return json({ id: 1, role: 'admin', nama: 'Admin SIAKAD' });
    if (url.includes('/api/tahun-ajaran')) {
      return json([
        {
          id: 2,
          nama_tahun: '2026/2027',
          status: 'Active',
          semesters: [{ id: 3, tipe_semester: 'Ganjil', status_aktif: true }]
        }
      ]);
    }
    if (url.includes('/api/sekolah/3/siswa') && req.method() === 'GET') {
      return json({
        data: [],
        meta: { total: 0, page: 1, limit: 10, total_pages: 1 }
      });
    }
    if (url.includes('/api/sekolah')) {
      return json({ data: [{ id: 3, nama_sekolah: 'SD ISLAM IMAM NAWAWI', jenjang: 'SD' }] });
    }
    if (url.includes('/api/siswa/check/20260099')) {
      return json({
        id: 88,
        nis: '20260099',
        nama_lengkap: 'Siswa Unit Lain',
        status: 'Aktif',
        already_in_school: false,
        in_trash: false
      });
    }
    if (url.includes('/api/siswa/check/20260088')) {
      return json({
        id: 77,
        nis: '20260088',
        nama_lengkap: 'Siswa Sudah Ada',
        status: 'Aktif',
        already_in_school: true,
        in_trash: false
      });
    }
    if (url.includes('/api/siswa') && req.method() === 'POST') {
      const payload = JSON.parse(req.postData() || '{}');
      createdPayloads.push(payload);
      return json({ ...payload, id: 999 }, 201);
    }
    return json({});
  });

  await page.goto('/akademik/3', { waitUntil: 'networkidle' });

  await page.getByRole('button', { name: /Tambah Siswa/i }).click();
  const modal = page.locator('.modal');
  await expect(modal).toBeVisible();

  // 1. Cek Data jika NIS sudah terdaftar di sekolah ini -> tampilkan pesan jelas (tidak memicu 403 mutasi)
  await modal.locator('#siswa-nis').fill('20260088');
  await modal.getByRole('button', { name: 'Cek Data' }).click();
  await expect(modal.getByRole('alert')).toContainText('sudah terdaftar di sekolah ini');

  // 2. Klik Isi Manual & ketik Tanggal Lahir karakter per karakter (19/08/2019)
  await modal.locator('#siswa-nis').fill('20260099');
  await modal.getByRole('button', { name: 'Isi Manual' }).click();

  await modal.locator('#siswa-nama').fill('Abdurrahman Auf');
  await modal.locator('#siswa-nisn').fill('3199824107');
  await modal.locator('#siswa-kota').fill('Kediri');

  const tglInput = modal.getByLabel('Tanggal lahir DD/MM/YYYY');
  await tglInput.click();
  await tglInput.pressSequentially('19/08/2019');
  await expect(tglInput).toHaveValue('19/08/2019');

  await modal.locator('#siswa-telp').fill('0812-3456-789012');
  await modal.getByRole('button', { name: 'Simpan Data Siswa' }).click();

  await expect(modal).not.toBeVisible();
  expect(createdPayloads.length).toBe(1);
  expect(createdPayloads[0]).toMatchObject({
    nis: '20260099',
    nisn: '3199824107',
    nama_lengkap: 'Abdurrahman Auf',
    tempat_lahir: 'Kediri',
    tanggal_lahir: '2019-08-19',
    telepon_ortu: '08123456789012',
    sekolah_id: 3
  });
});
