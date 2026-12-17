import { test, expect } from '@playwright/test';

test('Siswa NIS opsional: Cek Data kosong/00000 buka form, kirim nis kosong, tabel mask TMP-/00000, edit bisa isi NIS resmi', async ({
  page
}) => {
  const createdPayloads = [];
  const updatedPayloads = [];
  const students = [
    {
      id: 101,
      sekolah_id: 3,
      nis: 'TMP-A1B2C3D4',
      nisn: '3199824107',
      nama_lengkap: 'Abdurrahman Temp',
      jenis_kelamin: 'L',
      tempat_lahir: 'Palangka Raya',
      tanggal_lahir: '2019-08-19',
      status: 'Aktif'
    },
    {
      id: 102,
      sekolah_id: 3,
      nis: '00000',
      nisn: '',
      nama_lengkap: 'Fatimah Legacy Nol',
      jenis_kelamin: 'P',
      tempat_lahir: 'Kediri',
      tanggal_lahir: '2019-09-10',
      status: 'Aktif'
    }
  ];

  await page.addInitScript(() => localStorage.setItem('siakad_role', 'admin'));

  await page.route('http://localhost:8080/api/**', async (route) => {
    const req = route.request();
    const url = req.url();
    const method = req.method();
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) {
      return json({ id: 1, role: 'admin', nama_lengkap: 'Admin Sekolah', fitur_akses: [] });
    }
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
    if (url.includes('/api/siswa/check/')) {
      return json({ message: 'Not found' }, 404);
    }
    if (url.match(/\/api\/siswa\/\d+$/) && method === 'PUT') {
      const payload = JSON.parse(req.postData() || '{}');
      updatedPayloads.push(payload);
      const id = Number(url.split('/').pop());
      const idx = students.findIndex((s) => s.id === id);
      if (idx >= 0) {
        students[idx] = { ...students[idx], ...payload };
      }
      return json(students[idx] || payload, 200);
    }
    if (url.includes('/siswa') && method === 'GET') {
      return json({
        data: students,
        meta: { total: students.length, page: 1, limit: 25, total_pages: 1 }
      });
    }
    if (url.includes('/siswa') && method === 'POST') {
      const payload = JSON.parse(req.postData() || '{}');
      createdPayloads.push(payload);
      const created = {
        ...payload,
        id: 201 + createdPayloads.length,
        nis: 'TMP-99887766'
      };
      students.push(created);
      return json(created, 201);
    }
    if (url.includes('/api/sekolah')) {
      return json({
        data: [{ id: 3, nama_sekolah: 'SD ISLAM IMAM NAWAWI', jenjang: 'SD' }]
      });
    }
    if (url.includes('/api/kelas')) {
      return json([{ id: 14, nama_kelas: '1', sekolah_id: 3 }]);
    }
    if (url.includes('/api/rombel')) {
      return json([{ id: 1, nama_rombel: 'A' }]);
    }
    return json({});
  });

  await page.goto('/akademik/3', { waitUntil: 'networkidle' });

  // 1. Tabel menyembunyikan TMP-* dan 00000 menjadi label Belum diisi
  await expect(page.getByText('Abdurrahman Temp')).toBeVisible();
  await expect(page.getByText('TMP-A1B2C3D4')).toHaveCount(0);
  await expect(page.getByText('00000')).toHaveCount(0);
  await expect(page.getByText('NIS: Belum diisi')).toHaveCount(2);

  // 2. Tambah siswa baru dengan NIS diisi 00000 -> Cek Data langsung membuka form manual, payload nis === ''
  await page.getByRole('button', { name: /Tambah Siswa/i }).click();
  const modal = page.locator('.modal');
  await expect(modal).toBeVisible();

  await modal.locator('#siswa-nis').fill('00000');
  await modal.getByRole('button', { name: 'Cek Data' }).click();
  await expect(modal.locator('#siswa-nama')).toBeVisible();
  await expect(modal.locator('#siswa-nis')).toHaveValue('');

  await modal.locator('#siswa-nama').fill('Umar Baru Tanpa NIS');
  await modal.getByRole('button', { name: 'Simpan Data Siswa' }).click();

  await expect.poll(() => createdPayloads.length).toBe(1);
  expect(createdPayloads[0].nis).toBe('');
  expect(createdPayloads[0].nama_lengkap).toBe('Umar Baru Tanpa NIS');

  // 3. Edit siswa ber-NIS TMP-A1B2C3D4 -> #siswa-nis tidak disabled, kosong awal, bisa diisi NIS resmi
  const rowTemp = page.locator('tr', { hasText: 'Abdurrahman Temp' });
  await rowTemp.getByRole('button', { name: /Edit/i }).click();
  await expect(modal).toBeVisible();
  await expect(modal.locator('#siswa-nis')).toBeEnabled();
  await expect(modal.locator('#siswa-nis')).toHaveValue('');

  await modal.locator('#siswa-nis').fill('20260777');
  await modal.getByRole('button', { name: /Simpan|Update/i }).click();

  await expect.poll(() => updatedPayloads.length).toBe(1);
  expect(updatedPayloads[0].nis).toBe('20260777');
});
