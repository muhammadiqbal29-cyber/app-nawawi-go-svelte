import { test, expect } from '@playwright/test';
import fs from 'node:fs/promises';

test.describe('Guru LocalStorage Emergency Backup & Recovery', () => {
  test('tetap menampilkan Brankas Data HP saat server offline, bisa unduh JSON dan dorong ulang cache', async ({ page }) => {
    let pushedDetailPayload = null;

    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'guru');
      localStorage.setItem('siakad_active_sekolah_id', '1');
      localStorage.setItem('siakad_active_sekolah_name', 'SMP Islam Imam Nawawi');
      localStorage.setItem('siakad_active_ta_id', '2');
      localStorage.setItem('siakad_active_sem_id', '3');
      localStorage.setItem('siakad_active_ta_name', '2026/2027 - Ganjil');
      localStorage.setItem(
        'siakad_offline_tahfiz_v2_detail_55_semester_2_3',
        JSON.stringify({
          selectedJuz: [30],
          allRows: [
            {
              namaMateri: 'An-Naba',
              juz: 30,
              urutan: 1,
              kelancaran: 90,
              tajwid: 85,
              makharijulHuruf: 88
            }
          ],
          sambungAyatList: []
        })
      );
      localStorage.setItem(
        'siakad_sync_queue',
        JSON.stringify([
          {
            id: 'q-pending-1',
            url: 'http://localhost:8080/api/guru/siswa/55/nilai-tahfiz-v2/detail',
            payload: { siswa_id: 55, nama_materi: 'An-Naba', skor_kelancaran: 90 },
            options: { method: 'POST' },
            timestamp: Date.now()
          }
        ])
      );
    });

    await page.route('http://localhost:8080/api/**', async (route) => {
      const url = route.request().url();
      const json = (data, status = 200) =>
        route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad' });
      if (url.includes('/api/guru/me/profil')) {
        // Simulasi server error / gagal ambil profil
        return route.abort('failed');
      }
      if (url.includes('/api/guru/sekolah')) {
        return json({ data: [{ id: 1, nama_sekolah: 'SMP', fitur: '["paket_alquran"]' }] });
      }
      if (url.includes('/api/guru/tahun-ajaran')) {
        return json([{ id: 2, nama_tahun: '2026/2027', status: 'Active', semesters: [{ id: 3, tipe_semester: 'Ganjil', status_aktif: true }] }]);
      }
      if (url.includes('/api/guru/siswa/55/nilai-tahfiz-v2/detail')) {
        pushedDetailPayload = route.request().postDataJSON();
        return json({ ok: true });
      }
      return json({});
    });

    await page.goto('/guru/profil');

    const backupCard = page.locator('#brankas-lokal').first();
    await expect(backupCard).toBeVisible();
    await expect(backupCard).toContainText('Brankas Data HP');
    await expect(backupCard).toContainText('Tahfiz V2: 1 lembar (1 baris)');

    const [download] = await Promise.all([
      page.waitForEvent('download'),
      backupCard.getByRole('button', { name: /Unduh Cadangan Nilai HP/i }).click()
    ]);

    const downloadPath = await download.path();
    const rawJson = await fs.readFile(downloadPath, 'utf8');
    const parsed = JSON.parse(rawJson);
    expect(parsed.schema).toBe('siakad-local-backup-v1');
    expect(parsed.offline_cache['siakad_offline_tahfiz_v2_detail_55_semester_2_3']).toBeTruthy();

    // Uji dorong ulang cache ke server dengan konfirmasi modal
    await backupCard.getByRole('button', { name: /Dorong Ulang Cache HP ke Server/i }).click();
    await expect(page.getByRole('button', { name: /Kirim \d+ Data Sekarang/i })).toBeVisible();
    await page.getByRole('button', { name: /Kirim \d+ Data Sekarang/i }).click();

    await expect.poll(() => pushedDetailPayload).toMatchObject({
      siswa_id: 55,
      nama_materi: 'An-Naba',
      skor_kelancaran: 90,
      skor_tajwid: 85,
      skor_makharijul_huruf: 88
    });
  });
});
