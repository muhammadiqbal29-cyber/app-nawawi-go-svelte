import { test, expect } from '@playwright/test';

const JILID_3_INDIKATORS = Array.from({ length: 18 }, (_, idx) => ({
  id: 300 + idx + 1,
  jilid: 3,
  kode: `J3.${idx + 1}`,
  indikator: `Indikator Jilid 3 ke-${idx + 1}`,
  urutan: idx + 1,
  aktif: true
}));

const JILID_LIST = [1, 2, 3, 4, 5, 6].map((j) => ({
  id: j,
  jilid: j,
  nama_jilid: `Jilid ${j}`,
  fokus: `Fokus Jilid ${j}`,
  kriteria_kelulusan: `Kriteria Jilid ${j}`
}));

async function setupTahsinHardeningMocks(page, onRequest) {
  const fitur = ['input_tahsin_v2', 'input_tahsin', 'cetak_rapor'];

  await page.addInitScript((fiturList) => {
    if (!sessionStorage.getItem('__tahsin_hardening_init')) {
      localStorage.clear();
      localStorage.setItem('siakad_role', 'guru');
      localStorage.setItem('siakad_active_sekolah_id', '1');
      localStorage.setItem('siakad_active_sekolah_name', 'SD Islam Imam Nawawi');
      localStorage.setItem('siakad_active_ta_id', '2');
      localStorage.setItem('siakad_active_sem_id', '3');
      localStorage.setItem('siakad_active_ta_name', '2026/2027 - Ganjil');
      localStorage.setItem(
        'siakad_offline_sekolahList',
        JSON.stringify([{ id: 1, nama_sekolah: 'SD Islam Imam Nawawi', jenjang: 'SD', fitur: JSON.stringify(fiturList) }])
      );
      localStorage.setItem('siakad_offline_aksesMap', JSON.stringify({ '1': fiturList }));
      sessionStorage.setItem('__tahsin_hardening_init', '1');
    }
  }, fitur);

  await page.route('http://localhost:8080/api/**', async (route) => {
    const req = route.request();
    const url = req.url();
    const json = async (data, status = 200) => {
      await route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });
      return true;
    };

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) {
      return json({
        id: 1,
        role: 'guru',
        nama_lengkap: 'Ustadz Tahsin',
        sekolah_list: [{ id: 1, nama_sekolah: 'SD Islam Imam Nawawi', jenjang: 'SD', fitur: JSON.stringify(fitur) }],
        akses_map: { '1': fitur }
      });
    }
    if (url.includes('/api/guru/me/profil')) {
      return json({ id: 1, nama_lengkap: 'Ustadz Tahsin', akses_sekolah: JSON.stringify({ '1': fitur }) });
    }
    if (/\/api\/guru\/sekolah(\?|$)/.test(url)) {
      return json({
        data: [{ id: 1, nama_sekolah: 'SD Islam Imam Nawawi', jenjang: 'SD', fitur: JSON.stringify(fitur) }]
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
    if (url.includes('/api/guru/presensi/hari-ini')) {
      return json({ presensi: null, schedule: { jam_masuk: '07:00', jam_pulang: '15:00' } });
    }

    if (onRequest) {
      const handled = await onRequest(req, route, json);
      if (handled) return;
    }

    return json({});
  });
}

test.describe('Hardening Tahsin V2 & V1: Serial Queue Autosave & Badge Draft Parsial', () => {
  test('input-nilai-tahsin-v2 mengirim POST detail secara serial (maxConcurrent = 1) dan flush saat Kembali', async ({
    page
  }) => {
    let inFlightCount = 0;
    let maxConcurrent = 0;
    const postedDetails = [];

    await setupTahsinHardeningMocks(page, async (req, _route, json) => {
      const url = req.url();
      if ((url.includes('/api/guru/siswa/1/nilai-tahsin/detail') || url.includes('/api/guru/siswa/1/nilai-tahsin-v2/detail')) && req.method() === 'POST') {
        inFlightCount += 1;
        if (inFlightCount > maxConcurrent) maxConcurrent = inFlightCount;
        // Simulasi latensi server 60ms agar request paralel akan tertangkap jelas bila terjadi
        await new Promise((r) => setTimeout(r, 60));
        const body = req.postDataJSON();
        postedDetails.push(body);
        inFlightCount -= 1;
        return json({
          detail: body,
          header: { id: 11, jilid: body.jilid, jumlah_indikator: postedDetails.length, nilai_akhir: body.nilai }
        });
      }
      if (url.includes('/api/guru/siswa/1/nilai-tahsin?') || url.includes('/api/guru/siswa/1/nilai-tahsin-v2?')) {
        return json({
          siswa: { id: 1, nama_lengkap: 'Ahmad Tahsin' },
          nilai: { id: 11, jilid: 3, jumlah_indikator: 0, nilai_akhir: 0 },
          details: [],
          indikator_list: JILID_3_INDIKATORS,
          jilid_list: JILID_LIST
        });
      }
      if (url.includes('/api/guru/kelas/10/tahsin-masal') || url.includes('/api/guru/kelas/10/tahsin-v2-masal')) {
        return json([]);
      }
      return false;
    });

    await page.goto(
      '/guru/input-nilai-tahsin/1?kelas=VII%20A%20-%20Rombel%20A&nama=Ahmad%20Tahsin&sekolah_id=1&kelas_id=10&rombel=A&kelas_label=VII%20A&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3'
    );

    await expect(page.locator('#score-input-0')).toBeVisible();

    // Ketik cepat pada 4 indikator sekaligus (< 400ms), lalu langsung klik Kembali sebelum debounce sempat selesai
    await page.locator('#score-input-0').fill('85');
    await page.locator('#score-input-1').fill('88');
    await page.locator('#score-input-2').fill('90');
    await page.locator('#score-input-3').fill('92');

    await page.getByRole('button', { name: /Kembali ke Kelas/i }).click();
    await expect(page).toHaveURL(/\/guru\/input-nilai\/tahsin\/kelas\/10/);

    // Pastikan seluruh 4 baris tersimpan dan TIDAK pernah paralel bersamaan
    await expect.poll(() => postedDetails.length, { timeout: 5000 }).toBe(4);
    expect(maxConcurrent).toBe(1);
    expect(postedDetails.map((d) => d.kode)).toEqual(['J3.1', 'J3.2', 'J3.3', 'J3.4']);
  });

  test('tahsin-v2/kelas/[kelasId] menandai nilai parsial (3/18) maupun lengkap (18/18) sebagai Sudah Dinilai tanpa status Draft', async ({
    page
  }) => {
    const partialDetails = [1, 2, 3].map((n) => ({
      id: n,
      jilid: 3,
      kode: `J3.${n}`,
      nilai: 85
    }));
    const fullDetails = JILID_3_INDIKATORS.map((ind, idx) => ({
      id: 100 + idx,
      jilid: 3,
      kode: ind.kode,
      nilai: 90
    }));

    await setupTahsinHardeningMocks(page, async (req, _route, json) => {
      if (req.url().includes('/api/guru/kelas/10/tahsin-masal') || req.url().includes('/api/guru/kelas/10/tahsin-v2-masal')) {
        return json([
          {
            siswa: { id: 1, nama_lengkap: 'Siswa Parsial', nisn: '1001' },
            nilai: { id: 11, jilid: 3, jumlah_indikator: 3, nilai_akhir: 14.17 },
            details: partialDetails,
            indikator_list: JILID_3_INDIKATORS,
            jenis_penilaian: 'semester'
          },
          {
            siswa: { id: 2, nama_lengkap: 'Siswa Lengkap', nisn: '1002' },
            nilai: { id: 12, jilid: 3, jumlah_indikator: 18, nilai_akhir: 90 },
            details: fullDetails,
            indikator_list: JILID_3_INDIKATORS,
            jenis_penilaian: 'semester'
          },
          {
            siswa: { id: 3, nama_lengkap: 'Siswa Kosong', nisn: '1003' },
            nilai: null,
            details: [],
            indikator_list: JILID_3_INDIKATORS,
            jenis_penilaian: 'semester'
          }
        ]);
      }
      return false;
    });

    await page.goto(
      '/guru/input-nilai/tahsin-v2/kelas/10?kelas=VII%20A&rombel=A&sekolah_id=1&jenis_penilaian=semester&tahun_ajaran_id=2&semester_id=3'
    );

    await expect(page.locator('.hero-title')).toContainText('2 dari 3 Siswa Selesai Dinilai');
    await expect(page.getByRole('tab', { name: /Draft/i })).toHaveCount(0);
    await expect(page.locator('.badge-draft')).toHaveCount(0);

    const partialRow = page.locator('.student-row').filter({ hasText: 'Siswa Parsial' });
    await expect(partialRow.locator('.badge-graded')).toContainText('Sudah Dinilai (Iqro 3)');
    await expect(partialRow.getByRole('link', { name: /Edit Nilai/i })).toBeVisible();

    const fullRow = page.locator('.student-row').filter({ hasText: 'Siswa Lengkap' });
    await expect(fullRow.locator('.badge-graded')).toContainText('Sudah Dinilai (Iqro 3)');

    const emptyRow = page.locator('.student-row').filter({ hasText: 'Siswa Kosong' });
    await expect(emptyRow.locator('.badge-ungraded')).toContainText('Belum Dinilai');

    await page.getByRole('tab', { name: /Sudah Dinilai/i }).click();
    await expect(page.locator('.student-row')).toHaveCount(2);

    await page.getByRole('tab', { name: /Belum Dinilai/i }).click();
    await expect(page.locator('.student-row')).toHaveCount(1);
    await expect(page.locator('.student-row')).toContainText('Siswa Kosong');
  });
});
