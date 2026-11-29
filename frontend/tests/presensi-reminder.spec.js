import { test, expect } from '@playwright/test';

const ADMIN_ME = { id: 1, role: 'admin', nama: 'Admin Sekolah', email: 'admin@siakad.com' };
const GURU_ME = { id: 2, role: 'guru', nama: 'Ustadz Ahmad', email: 'guru@siakad.com' };

const MOCK_SEKOLAH = [
  {
    id: 1,
    nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
    jenjang: 'SMP',
    fitur: JSON.stringify(['input_diniyah', 'input_tahfiz', 'cetak_rapor'])
  }
];

test.describe('Pengingat Presensi Web Push & Banner Guru', () => {
  test('Admin kelola tab Pengingat Notif: simpan konfigurasi dan kirim pengingat manual', async ({ page }) => {
    let putPayload = null;
    const triggeredPayloads = [];
    let currentConfig = {
      id: 1,
      aktif: true,
      ingatkan_masuk: true,
      offset_masuk_menit: 0,
      ingatkan_pulang: true,
      offset_pulang_menit: 5,
      vapid_public_key: 'BTestVapidPublicKeyExample1234567890'
    };

    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'admin');
    });

    await page.route('http://localhost:8080/api/**', async (route) => {
      const req = route.request();
      const url = req.url();
      const json = (data, status = 200) =>
        route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json(ADMIN_ME);
      if (url.includes('/api/sekolah')) return json({ data: MOCK_SEKOLAH });
      if (url.includes('/api/guru?')) {
        return json({ data: [{ id: 10, nama_lengkap: 'Ustadz Ahmad' }, { id: 11, nama_lengkap: 'Ustadzah Fatimah' }] });
      }
      if (url.endsWith('/api/presensi/konfigurasi')) {
        return json({
          id: 1,
          jam_masuk: '07:00',
          jam_pulang: '16:00',
          batas_telat: 15,
          latitude: -6.2,
          longitude: 106.816666,
          radius_meter: 50
        });
      }
      if (url.includes('/api/presensi/riwayat')) return json({ data: [], meta: { total_pages: 1 } });
      if (url.includes('/api/presensi/pengingat/konfigurasi') && req.method() === 'GET') {
        return json({
          konfigurasi: currentConfig,
          jam_kerja: { jam_masuk: '07:00', jam_pulang: '16:00' },
          ringkasan: {
            total_guru_aktif: 2,
            guru_terdaftar_notif: 1,
            total_perangkat: 1,
            terkirim_masuk_hari_ini: 1,
            terkirim_pulang_hari_ini: 0
          },
          daftar_guru: [
            {
              guru_id: 10,
              nama_lengkap: 'Ustadz Ahmad',
              jumlah_perangkat: 1,
              terakhir_aktif: '2026-11-27T07:00:00Z'
            },
            {
              guru_id: 11,
              nama_lengkap: 'Ustadzah Fatimah',
              jumlah_perangkat: 0,
              terakhir_aktif: null
            }
          ]
        });
      }
      if (url.includes('/api/presensi/pengingat/konfigurasi') && req.method() === 'PUT') {
        putPayload = JSON.parse(req.postData() || '{}');
        currentConfig = { ...currentConfig, ...putPayload };
        return json({
          message: 'Konfigurasi pengingat presensi berhasil disimpan.',
          konfigurasi: currentConfig
        });
      }
      if (url.includes('/api/presensi/pengingat/kirim-sekarang') && req.method() === 'POST') {
        const body = JSON.parse(req.postData() || '{}');
        triggeredPayloads.push(body);
        return json({
          message: `Pengingat ${body.tipe} terkirim.`,
          tipe: body.tipe,
          target_guru: 1,
          perangkat_terjangkau: 1,
          terkirim: 1,
          gagal: 0,
          dihapus_kedaluwarsa: 0
        });
      }
      return json({ data: [] });
    });

    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto('/presensi', { waitUntil: 'networkidle' });

    const tabPengingat = page.getByRole('tab', { name: 'Pengingat Notif' });
    await expect(tabPengingat).toBeVisible();
    await tabPengingat.click();

    await expect(page.getByText('1 / 2')).toBeVisible();
    await expect(page.getByText('Ustadz Ahmad')).toBeVisible();
    await expect(page.getByRole('table').getByText('1 perangkat aktif')).toBeVisible();
    await expect(page.getByRole('table').getByText('Belum diaktifkan')).toBeVisible();

    await page.locator('#offset-masuk').fill('-5');
    await page.locator('#offset-pulang').fill('10');
    await expect(page.getByText('06:55 WIB')).toBeVisible();
    await expect(page.getByText('16:10 WIB')).toBeVisible();

    await page.getByRole('button', { name: /Simpan Pengaturan Pengingat/i }).click();
    await expect.poll(() => putPayload).not.toBeNull();
    expect(putPayload).toMatchObject({
      aktif: true,
      ingatkan_masuk: true,
      offset_masuk_menit: -5,
      ingatkan_pulang: true,
      offset_pulang_menit: 10
    });

    await page.getByRole('button', { name: /Ingatkan Belum Masuk/i }).click();
    await page.getByRole('button', { name: /Ingatkan Belum Pulang/i }).click();
    await page.getByRole('button', { name: /Kirim Notif Uji Coba/i }).click();

    await expect.poll(() => triggeredPayloads.length).toBe(3);
    expect(triggeredPayloads).toEqual([
      { tipe: 'masuk' },
      { tipe: 'pulang' },
      { tipe: 'test' }
    ]);
  });

  test('Guru melihat sticky banner belum absen masuk/pulang di halaman kerja dan tersembunyi di Beranda', async ({ page }) => {
    let hariIniPayload = null;
    let isLiburToday = false;

    // Senin 30 Nov 2026 jam 16:15 WIB (sudah lewat jam masuk 07:00 dan jam pulang 16:00)
    await page.clock.install({ time: new Date('2026-11-30T16:15:00+07:00') });

    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'guru');
      localStorage.setItem('siakad_active_sekolah_id', '1');
      localStorage.setItem('siakad_active_tahun_id', '1');
      localStorage.setItem('siakad_active_semester_id', '1');
    });

    await page.route('http://localhost:8080/api/**', async (route) => {
      const url = route.request().url();
      const json = (data, status = 200) =>
        route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json(GURU_ME);
      if (url.includes('/api/guru/me/profil')) {
        return json({
          id: 10,
          nama_lengkap: 'Ustadz Ahmad',
          akses_sekolah: JSON.stringify({ '1': ['input_diniyah', 'cetak_rapor'] })
        });
      }
      if (url.includes('/api/guru/sekolah')) return json({ data: MOCK_SEKOLAH });
      if (url.includes('/api/guru/tahun-ajaran')) {
        return json({ data: [{ id: 1, nama: '2026/2027', aktif: true, semesters: [{ id: 1, nama: 'Ganjil', aktif: true }] }] });
      }
      if (url.includes('/api/guru/me/presensi/hari-ini')) return json(hariIniPayload);
      if (url.includes('/api/guru/me/presensi/konfigurasi')) {
        return json({ jam_masuk: '07:00', jam_pulang: '16:00', radius_meter: 50, latitude: -6.2, longitude: 106.8 });
      }
      if (url.includes('/api/guru/me/presensi/push/status')) {
        return json({
          aktif: true,
          public_key: 'BTestVapidPublicKeyExample1234567890',
          subscription_count: 0,
          jam_masuk: '07:00',
          jam_pulang: '16:00',
          is_libur_today: isLiburToday
        });
      }
      return json({ data: [] });
    });

    await page.setViewportSize({ width: 1280, height: 900 });

    // 1. Belum absen masuk sama sekali saat buka halaman panduan guru -> sticky banner masuk tampil
    await page.goto('/guru/panduan', { waitUntil: 'networkidle' });
    const banner = page.locator('[data-testid="sticky-presensi-banner"]');
    await expect(banner).toBeVisible();
    await expect(banner).toContainText('Belum Absen Masuk');
    await expect(banner.locator('a[href="/guru"]')).toContainText('Absen Sekarang');

    // 2. Sudah absen masuk tapi belum absen pulang di jam 16:15 -> sticky banner pulang tampil
    hariIniPayload = { waktu_masuk: '06:58', waktu_pulang: null, status: 'Hadir' };
    await page.reload({ waitUntil: 'networkidle' });
    await expect(banner).toBeVisible();
    await expect(banner).toContainText('Waktunya Absen Pulang');

    // 3. Jika hari libur atau status Izin -> sticky banner tidak muncul
    isLiburToday = true;
    await page.reload({ waitUntil: 'networkidle' });
    await expect(banner).toHaveCount(0);

    // 4. Di Beranda /guru -> sticky banner disembunyikan, kartu Pengingat Notif HP muncul di widget
    isLiburToday = false;
    await page.goto('/guru', { waitUntil: 'networkidle' });
    await expect(banner).toHaveCount(0);
    await expect(page.locator('[data-testid="guru-push-reminder-card"]').first()).toBeVisible();
  });
});
