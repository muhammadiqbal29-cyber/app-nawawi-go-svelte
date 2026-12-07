import { test, expect } from '@playwright/test';

async function installInputNilaiMocks(page, { sekolahFitur, guruAkses, multipleSchools = false }) {
  const sekolahList = multipleSchools
    ? [
        {
          id: 2,
          nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
          fitur: JSON.stringify(['paket_alquran', 'input_tahfiz_v2', 'input_tasmi_v2'])
        },
        {
          id: 3,
          nama_sekolah: 'SD ISLAM IMAM NAWAWI PALANGKARAYA',
          fitur: JSON.stringify(sekolahFitur)
        }
      ]
    : [
        {
          id: 3,
          nama_sekolah: 'SD ISLAM IMAM NAWAWI PALANGKARAYA',
          fitur: JSON.stringify(sekolahFitur)
        }
      ];

  await page.route('http://localhost:8080/api/**', async (route) => {
    const url = route.request().url();
    const json = (data, status = 200) =>
      route.fulfill({
        status,
        contentType: 'application/json',
        body: JSON.stringify(data)
      });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) {
      return json({
        id: 2,
        role: 'guru',
        nama_lengkap: 'Muhammad Iqbal',
        fitur_akses: guruAkses
      });
    }
    if (url.includes('/api/guru/me/profil')) {
      return json({
        id: 2,
        nama_lengkap: 'Muhammad Iqbal',
        akses_sekolah: JSON.stringify({ '2': guruAkses, '3': guruAkses })
      });
    }
    if (url.includes('/api/guru/me/presensi/hari-ini')) return json({});
    if (url.includes('/api/guru/me/presensi/push/status')) {
      return json({ jam_masuk: '07:00', jam_pulang: '16:00', is_libur_today: false });
    }
    if (url.includes('/api/guru/sekolah/3/kelas')) return json([]);
    if (url.includes('/api/guru/sekolah/3/materi-tahfiz')) return json([]);
    if (url.includes('/api/guru/sekolah')) {
      return json({ data: sekolahList });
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
    return json({});
  });
}

test.describe('Resiliensi Navigasi & Pengalihan /guru/input-nilai', () => {
  test('pengalihan otomatis dari /guru/input-nilai langsung menuju tahfiz V1 SD berjalan normal', async ({
    page
  }) => {
    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'guru');
      localStorage.setItem('siakad_active_sekolah_id', '3');
      localStorage.setItem('siakad_active_sekolah_name', 'SD ISLAM IMAM NAWAWI PALANGKARAYA');
    });

    await installInputNilaiMocks(page, {
      sekolahFitur: ['paket_alquran', 'input_tahfiz', 'input_tasmi', 'input_tahsin'],
      guruAkses: ['paket_alquran', 'cetak_rapor']
    });

    await page.goto('/guru/input-nilai', { waitUntil: 'networkidle' });
    await expect(page).toHaveURL(/\/guru\/input-nilai\/tahfiz$/);
  });

  test('navigasi sidebar Input Nilai mengarah langsung ke /guru/input-nilai/tahfiz meskipun cache fitur masih memuat flag _v2', async ({
    page
  }) => {
    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'guru');
      localStorage.setItem('siakad_active_sekolah_id', '3');
      localStorage.setItem('siakad_active_sekolah_name', 'SD ISLAM IMAM NAWAWI PALANGKARAYA');
    });

    await installInputNilaiMocks(page, {
      sekolahFitur: ['paket_alquran', 'input_tahfiz_v2', 'input_tasmi_v2'],
      guruAkses: ['paket_alquran', 'cetak_rapor']
    });

    await page.goto('/guru', { waitUntil: 'networkidle' });
    await page.locator('aside.sidebar button.nav-link', { hasText: 'Input Nilai' }).click();
    await expect(page).toHaveURL(/\/guru\/input-nilai\/tahfiz$/);
  });

  test('saat belum ada jenjang terpilih, tampilkan UI Pilih Jenjang dan bukan Mengalihkan halaman selamanya', async ({
    page
  }) => {
    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'guru');
      localStorage.removeItem('siakad_active_sekolah_id');
    });

    await installInputNilaiMocks(page, {
      sekolahFitur: ['paket_alquran', 'input_tahfiz'],
      guruAkses: ['paket_alquran'],
      multipleSchools: true
    });

    await page.goto('/guru/input-nilai', { waitUntil: 'networkidle' });
    await expect(page.getByTestId('input-nilai-select-jenjang')).toBeVisible();
    await expect(page.getByText('Mengalihkan halaman...')).toHaveCount(0);
  });

  test.describe('simulasi chunk gagal/terhambat tanpa SW', () => {
    test.use({ serviceWorkers: 'block' });

    test('saat chunk rute tujuan lambat/macet, /guru/input-nilai menampilkan tombol pemulihan bukan nyangkut selamanya', async ({
      page
    }) => {
      await page.addInitScript(() => {
        localStorage.setItem('siakad_role', 'guru');
        localStorage.setItem('siakad_active_sekolah_id', '3');
        localStorage.setItem('siakad_active_sekolah_name', 'SD ISLAM IMAM NAWAWI PALANGKARAYA');
      });

      await installInputNilaiMocks(page, {
        sekolahFitur: ['paket_alquran', 'input_tahfiz'],
        guruAkses: ['paket_alquran']
      });

      let stallTargetChunk = true;
      await page.route('**/*', async (route) => {
        const u = route.request().url();
        if (u.includes('/nodes/45') || u.includes('tahfiz/+page.svelte')) {
          if (stallTargetChunk) {
            await new Promise((r) => setTimeout(r, 8000));
          }
        }
        return route.fallback();
      });

      await page.goto('/guru/input-nilai');
      const fallback = page.getByTestId('input-nilai-redirect-fallback');
      await expect(fallback).toBeVisible({ timeout: 7000 });
      await expect(fallback.getByRole('link', { name: /Buka Al-Qur'an/i })).toHaveAttribute(
        'href',
        '/guru/input-nilai/tahfiz'
      );

      stallTargetChunk = false;
      await fallback.getByRole('link', { name: /Buka Al-Qur'an/i }).click();
      await expect(page).toHaveURL(/\/guru\/input-nilai\/tahfiz$/);
    });
  });
});
