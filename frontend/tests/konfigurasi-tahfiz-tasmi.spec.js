import { test, expect } from '@playwright/test';

function setupKonfigurasiMocks(page, savedState) {
  page.addInitScript(() => {
    localStorage.setItem('siakad_role', 'guru');
    localStorage.setItem('siakad_active_sekolah_id', '1');
    localStorage.setItem('siakad_active_sekolah_name', 'SD Islam Imam Nawawi');
    localStorage.setItem('siakad_active_ta_id', '2');
    localStorage.setItem('siakad_active_sem_id', '3');
  });

  return page.route('http://localhost:8080/api/**', async (route) => {
    const req = route.request();
    const url = req.url();
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad', email: 'guru@siakad.com' });
    if (url.includes('/api/guru/me/profil')) {
      return json({
        nama_lengkap: 'Ust. Ahmad',
        akses_sekolah: JSON.stringify({
          '1': ['input_tasmi_v2', 'konfigurasi_materi']
        })
      });
    }
    if (url.includes('/api/guru/sekolah/') && url.includes('/materi-tahfiz')) {
      return json([
        { id: 1, nama_materi: 'Al-Mursalat', juz: 29, urutan: 1, aktif: true },
        { id: 2, nama_materi: 'An-Naba', juz: 30, urutan: 2, aktif: true },
        { id: 3, nama_materi: 'An-Naziat', juz: 30, urutan: 3, aktif: true },
        { id: 4, nama_materi: 'Qaf', juz: 26, urutan: 4, aktif: true }
      ]);
    }
    if (url.includes('/api/guru/sekolah/') && url.includes('/kelas')) {
      return json([
        { id: 10, nama_kelas: '6A', tingkat: '6', tingkat_level: 6 },
        { id: 11, nama_kelas: '5A', tingkat: '5', tingkat_level: 5 }
      ]);
    }
    if (url.includes('/api/guru/sekolah/') && url.includes('/konfigurasi-nilai-tahfiz')) {
      if (req.method() === 'POST') {
        const body = JSON.parse(req.postData() || '{}');
        savedState.posts.push(body);
        savedState.config = {
          ...savedState.config,
          ...body
        };
        return json(savedState.config);
      }
      return json(savedState.config);
    }
    if (url.includes('/api/guru/sekolah')) {
      return json({
        data: [
          {
            id: 1,
            nama_sekolah: 'SD ISLAM IMAM NAWAWI',
            jenjang: 'SD',
            fitur: JSON.stringify(['input_tasmi_v2', 'konfigurasi_materi'])
          }
        ]
      });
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
    return json([]);
  });
}

test.describe("Konfigurasi Tahfiz & Tasmi' Sederhana", () => {
  test("guru input_tasmi_v2 dapat mengakses tab Tahfiz & Tasmi' tanpa summary card, preset, atau tombol ganda", async ({
    page
  }) => {
    const savedState = {
      posts: [],
      config: {
        jenis_penilaian: 'kelulusan',
        pembagi: 3,
        juz_kelulusan: '29,30',
        tingkat_level_kelulusan: [6],
        total_siswa_kelulusan: 2,
        kriteria_penilaian: [
          { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa Tersimpan' },
          { min: 0, max: 89, arab: 'جَيِّد', indo: 'Baik Tersimpan' }
        ]
      }
    };

    await setupKonfigurasiMocks(page, savedState);
    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto('/guru/konfigurasi', { waitUntil: 'networkidle' });

    const tabTahfizTasmi = page.getByRole('tab', { name: /Tahfiz & Tasmi'/i });
    await expect(tabTahfizTasmi).toBeVisible();
    await tabTahfizTasmi.click();

    await expect(page.getByRole('button', { name: 'Target Ujian Lulus Sekolah' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Predikat Nilai Rapor' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Daftar Surah (30 Juz)' })).toBeVisible();

    await expect(page.locator('.target-summary-card')).toHaveCount(0);
    await expect(page.locator('.preset-section')).toHaveCount(0);
    await expect(page.getByRole('button', { name: /Simpan Konfigurasi/i })).toHaveCount(1);

    await expect(page.locator('.juz-selector-count')).toContainText('Terpilih: 2 / 30 Juz (3 Surah)');
    await expect(page.locator('.juz-selector-count')).toContainText('2 Santri Terdata');

    // Edit draft predikat di sub-tab kedua tanpa klik Simpan Kriteria
    await page.getByRole('button', { name: 'Predikat Nilai Rapor' }).click();
    await expect(
      page.getByText(/Berlaku untuk Rapor Ujian Tahfiz, Ujian Tasmi', dan Ujian Lulus Sekolah/i)
    ).toBeVisible();
    await page.locator('#tahfiz-indo-0').fill('Draft Belum Disimpan');

    // Kembali ke Target Ujian Lulus Sekolah, toggle Juz 28, lalu simpan -> tidak membocorkan draft predikat
    await page.getByRole('button', { name: 'Target Ujian Lulus Sekolah' }).click();
    await page.locator('.juz-card').filter({ hasText: /^Juz 28\b/ }).click();
    await page.getByRole('button', { name: /Simpan Konfigurasi/i }).click();

    await expect(page.getByText('Peringatan Perubahan Target')).toBeVisible();
    await page.getByRole('button', { name: /Tetap Simpan Perubahan/i }).click();

    await expect.poll(() => savedState.posts.length).toBe(1);
    expect(savedState.posts[0].juz_kelulusan).toBe('28,29,30');
    expect(savedState.posts[0].kriteria_penilaian[0].indo).toBe('Istimewa Tersimpan');

    // Tab Daftar Surah menampilkan catatan cakupan & badge Target Lulus Sekolah / Ujian Semester
    await page.getByRole('button', { name: 'Daftar Surah (30 Juz)' }).click();
    await expect(
      page.getByText(/Status Aktif\/Nonaktif menentukan surah yang diikutsertakan/i)
    ).toBeVisible();
    await expect(page.locator('.materi-table')).toContainText('Target Lulus Sekolah');
    await expect(page.locator('.materi-table')).toContainText('Ujian Semester');
  });

  test('/guru/input-nilai/tahsin redirect ke tahsin-v2 dan /guru/panduan menampilkan label Tahfiz & Tasmi', async ({
    page
  }) => {
    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'guru');
      localStorage.setItem('siakad_active_sekolah_id', '1');
      localStorage.setItem('siakad_active_sekolah_name', 'SD Islam Imam Nawawi');
      localStorage.setItem('siakad_active_ta_id', '2');
      localStorage.setItem('siakad_active_sem_id', '3');
    });

    await page.route('http://localhost:8080/api/**', async (route) => {
      const url = route.request().url();
      const json = (data) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad' });
      if (url.includes('/api/guru/me/profil')) {
        return json({
          nama_lengkap: 'Ust. Ahmad',
          akses_sekolah: JSON.stringify({ '1': ['input_tahsin_v2', 'konfigurasi_materi'] })
        });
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
      if (url.includes('/api/guru/sekolah')) {
        return json({
          data: [
            {
              id: 1,
              nama_sekolah: 'SD ISLAM IMAM NAWAWI',
              jenjang: 'SD',
              fitur: JSON.stringify(['input_tahsin_v2', 'konfigurasi_materi'])
            }
          ]
        });
      }
      return json([]);
    });

    await page.goto('/guru/input-nilai/tahsin', { waitUntil: 'networkidle' });
    await expect(page).toHaveURL(/\/guru\/input-nilai\/tahsin-v2/);

    await page.goto('/guru/panduan', { waitUntil: 'networkidle' });
    const konfigSection = page.locator('#konfigurasi');
    await expect(konfigSection).toContainText("Tahfiz & Tasmi':");
    await expect(konfigSection).toContainText('Target Ujian Lulus Sekolah');
    await expect(konfigSection).toContainText('Predikat Nilai Rapor');
  });

  test('Rapor Ujian Tahfiz V1 menghitung fallback skala 0-100 dengan benar saat nilai_akhir null', async ({
    page
  }) => {
    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'guru');
      localStorage.setItem('siakad_active_sekolah_id', '1');
    });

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
      if (url.includes('/nilai-tahfiz')) {
        return json({
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '0134567890' },
          sekolah: { id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', kepala_sekolah: 'M. Husaini' },
          kelas: { id: 10, tingkat: 'VII', nama_kelas: 'VII A' },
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
      if (url.includes('/api/guru/sekolah/1')) {
        return json({ id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', kepala_sekolah: 'M. Husaini' });
      }
      return json([]);
    });

    await page.goto('/guru/rapor/ujian-tahfiz/1?sekolah_id=1&jenis_penilaian=semester', {
      waitUntil: 'networkidle'
    });
    const row = page.locator('tr.tfoot-row', { hasText: 'Rata-rata Nilai (Skala 100)' });
    await expect(row.locator('.tfoot-value')).toHaveText('100');
  });
});
