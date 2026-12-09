import { test, expect } from '@playwright/test';

const LEGACY_KOP_ARRAY = JSON.stringify([
  { text: 'YAYASAN IMAM NAWAWI', color: '#558b2f', size: 18, bold: true },
  { text: 'SMP ISLAM IMAM NAWAWI', color: '#1565c0', size: 16, bold: true },
  { text: 'Jl. Tjilik Riwut KM 8', color: '#000000', size: 12, bold: false }
]);

const CUSTOM_KOP_OBJECT = JSON.stringify({
  lines: [
    {
      text: 'YAYASAN IMAM NAWAWI',
      color: '#558b2f',
      size: 18,
      bold: true,
      italic: true,
      margin_top: 8,
      margin_bottom: -4
    },
    {
      text: 'SMP ISLAM IMAM NAWAWI',
      color: '#1565c0',
      size: 16,
      bold: true,
      italic: false,
      margin_top: -2,
      margin_bottom: 6
    },
    {
      text: 'Jl. Tjilik Riwut KM 8 Palangka Raya',
      color: '#000000',
      size: 12,
      bold: false,
      italic: true,
      margin_top: 0,
      margin_bottom: -3
    }
  ],
  spacing_top: -8,
  spacing_bottom: -4,
  divider_spacing_bottom: 10
});

test.describe('Konfigurasi Kop Surat: Spasi Atas/Bawah & Italic', () => {
  test('Konfigurasi Kop menyimpan dan mempratinjau spasi atas/bawah serta italic', async ({ page }) => {
    let savedPayload = null;
    let detailFetchCount = 0;

    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'admin');
      localStorage.setItem('siakad_active_sekolah_id', '1');
    });

    await page.route('http://localhost:8080/api/**', async (route) => {
      const req = route.request();
      const url = req.url();
      const json = (data, status = 200) =>
        route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json({ id: 1, role: 'admin', nama: 'Admin Test', email: 'admin@siakad.com' });
      if (url.includes('/api/sekolah?')) {
        return json({
          data: [
            {
              id: 1,
              nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
              jenjang: 'SMP',
              alamat: 'Jl. Tjilik Riwut KM 8',
              fitur: JSON.stringify(['input_diniyah', 'input_keseharian', 'cetak_rapor']),
              logo_x: 600,
              logo_y: 20,
              logo_size: 80,
              divider_thickness: 3,
              kop_surat: LEGACY_KOP_ARRAY
            }
          ]
        });
      }
      if (url.endsWith('/api/guru/sekolah/1')) {
        detailFetchCount += 1;
        return json({
          id: 1,
          nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
          jenjang: 'SMP',
          alamat: 'Jl. Tjilik Riwut KM 8',
          logo_base64: 'data:image/png;base64,dGVzdA==',
          logo_x: 600,
          logo_y: 20,
          logo_size: 80,
          divider_thickness: 3,
          kop_surat: LEGACY_KOP_ARRAY
        });
      }
      if (url.includes('/materi-tahfiz/all') || url.includes('/mapel-diniyah/all')) return json([]);
      if (url.includes('/konfigurasi-nilai-tahfiz')) return json({ kriteria_penilaian: [] });
      if (url.includes('/konfigurasi-nilai-diniyah')) return json({ kriteria_penilaian: [] });
      if (url.includes('/keseharian/indikator')) return json({ data: [] });
      if (url.includes('/pelanggaran/jenis') || url.includes('/iqob/jenis')) return json({ data: [] });
      if (url.includes('/api/guru/tahun-ajaran')) {
        return json([{ id: 1, nama_tahun: '2026/2027', status: 'Active', semesters: [{ id: 1, tipe_semester: 'Ganjil', status_aktif: true }] }]);
      }
      if (url.includes('/api/guru/sekolah/1/rapor-logo') && req.method() === 'PUT') {
        savedPayload = JSON.parse(req.postData() || '{}');
        return json({ id: 1, ...savedPayload });
      }
      return json({ data: [] });
    });

    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto('/guru/konfigurasi', { waitUntil: 'networkidle' });

    const tabKop = page.getByRole('tab', { name: /Kop & Logo Rapor/i });
    await tabKop.waitFor({ state: 'visible', timeout: 10000 });
    await tabKop.click();
    await expect.poll(() => detailFetchCount).toBe(1);
    await expect(page.locator('.a4-preview-scroll img[alt="Logo"]')).toHaveAttribute(
      'src',
      'data:image/png;base64,dGVzdA=='
    );

    await expect(page.locator('#kop-spacing-top')).toHaveValue('0');
    await expect(page.locator('#kop-spacing-bottom')).toHaveValue('16');
    await expect(page.locator('#kop-divider-spacing-bottom')).toHaveValue('24');

    const firstCard = page.locator('.kop-line-card').first();
    const numInputs = firstCard.locator('input[type="number"]');
    await expect(numInputs.nth(1)).toHaveValue('4');
    await expect(numInputs.nth(2)).toHaveValue('4');

    await page.locator('#kop-spacing-top').fill('-8');
    await page.locator('#kop-spacing-bottom').fill('-4');
    await page.locator('#kop-divider-spacing-bottom').fill('-6');

    await numInputs.nth(1).fill('-3');
    await numInputs.nth(2).fill('-5');
    await firstCard.locator('.kop-style-toggle', { hasText: 'Italic' }).locator('input[type="checkbox"]').check();

    const previewHeader = page.locator('.a4-preview-scroll .header-section');
    await expect(previewHeader).toHaveCSS('margin-top', '-8px');
    await expect(previewHeader).toHaveCSS('margin-bottom', '-4px');

    const previewFirstLine = previewHeader.locator('.kop-line').first();
    await expect(previewFirstLine).toHaveCSS('font-style', 'italic');
    await expect(previewFirstLine).toHaveCSS('margin-top', '-3px');
    await expect(previewFirstLine).toHaveCSS('margin-bottom', '-5px');

    const previewDivider = page.locator('.a4-preview-scroll .kop-divider');
    await expect(previewDivider).toHaveCSS('margin-bottom', '-6px');

    await page.getByRole('button', { name: /Simpan Pengaturan/i }).click();
    await expect.poll(() => savedPayload).not.toBeNull();

    const parsedSaved = JSON.parse(savedPayload.kop_surat);
    expect(parsedSaved.spacing_top).toBe(-8);
    expect(parsedSaved.spacing_bottom).toBe(-4);
    expect(parsedSaved.divider_spacing_bottom).toBe(-6);
    expect(parsedSaved.lines[0]).toMatchObject({
      text: 'YAYASAN IMAM NAWAWI',
      bold: true,
      italic: true,
      margin_top: -3,
      margin_bottom: -5
    });
  });

  const reportUrls = [
    '/guru/rapor/diniyah/1?sekolah_id=1',
    '/guru/rapor/diniyah/kelas/1/masal?sekolah_id=1',
    '/guru/rapor/keseharian/1?sekolah_id=1',
    '/guru/rapor/keseharian/kelas/1/masal?sekolah_id=1',
    '/guru/rapor/tahsin/kelas/1/masal?sekolah_id=1',
    '/guru/rapor/kelulusan/1?sekolah_id=1',
    '/guru/rapor/ujian-tahfiz/1?sekolah_id=1',
    '/guru/rapor/ujian-tahfiz/kelas/1/masal?sekolah_id=1',
    '/guru/rapor/ujian-tahfiz/kelas/1/masal?jenis_penilaian=kelulusan'
  ];

  for (const rUrl of reportUrls) {
    test(`Rapor merender kop italic & spasi atas/bawah kustom: ${rUrl}`, async ({ page }) => {
      await page.addInitScript(() => localStorage.setItem('siakad_role', 'guru'));

      await page.route('http://localhost:8080/api/**', async (route) => {
        const url = route.request().url();
        const json = (data) =>
          route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(data) });

        const sekolahWithCustomKop = {
          id: 1,
          nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
          alamat: 'Jl. Tjilik Riwut KM 8',
          kepala_sekolah: 'M. HUSAINI, S.Pd.I.',
          logo_base64: 'data:image/png;base64,dGVzdA==',
          logo_x: 600,
          logo_y: 20,
          logo_size: 80,
          divider_thickness: 3,
          kop_surat: CUSTOM_KOP_OBJECT
        };
        const sekolahWithoutLogo = { ...sekolahWithCustomKop, logo_base64: '' };

        if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
        if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad' });
        if (url.endsWith('/api/guru/sekolah/1')) return json(sekolahWithCustomKop);
        if (url.includes('/konfigurasi-nilai')) return json({ kriteria_penilaian: [] });
        if (url.includes('/materi-tahfiz')) return json([]);
        if (url.includes('/catatan-rapor')) {
          if (url.includes('/kelas/')) return json({ catatan: [{ siswa_id: 1, catatan: 'Baik' }] });
          return json({ catatan: 'Baik' });
        }

        if (url.includes('/rapor-diniyah-masal')) {
          return json([
            {
              siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456' },
              sekolah: sekolahWithoutLogo,
              kelas: { id: 1, nama_kelas: 'VIII A' },
              riwayat: { id: 1, kelas_id: 1, rombel: 'A' },
              semester: { id: 3, tipe_semester: 'Ganjil' },
              tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
              mapel_nilai: []
            }
          ]);
        }
        if (url.includes('/rapor-diniyah')) {
          return json({
            siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456' },
            sekolah: sekolahWithCustomKop,
            kelas: { id: 1, nama_kelas: 'VIII A' },
            semester: { id: 3, tipe_semester: 'Ganjil' },
            mapel_nilai: []
          });
        }
        if (url.includes('/keseharian-masal')) {
          return json([
            {
              siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', jenis_kelamin: 'L' },
              sekolah: sekolahWithoutLogo,
              kelas: { id: 1, nama_kelas: 'VIII', tingkat: 'SMP' },
              riwayat: { id: 1, kelas_id: 1, rombel: 'A' },
              indikators: [],
              rekaps: [],
              pelanggaran: [],
              iqob: []
            }
          ]);
        }
        if (url.includes('/api/guru/keseharian/rapor/')) {
          return json({
            data: {
              siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', jenis_kelamin: 'L' },
              sekolah: sekolahWithCustomKop,
              kelas: { id: 1, nama_kelas: 'VIII', tingkat: 'SMP' },
              riwayat: { id: 1, kelas_id: 1, rombel: 'A' },
              indikators: [],
              rekaps: [],
              pelanggaran: [],
              iqob: []
            }
          });
        }
        if (url.includes('/tahsin-v2-masal') || url.includes('/tahsin-masal')) {
          return json([
            {
              siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456' },
              sekolah: sekolahWithoutLogo,
              kelas: { id: 1, nama_kelas: 'VIII A' },
              semester: { id: 3, tipe_semester: 'Ganjil' },
              nilai: { id: 1, jilid: 4, nilai_akhir: 90 },
              details: [{ id: 1, indikator_id: 1, nilai: 90 }],
              indikator_list: [{ id: 1, nama_indikator: 'Makhraj', jilid: 4 }],
              jilid_list: []
            }
          ]);
        }
        if (url.includes('/tahfiz-masal')) {
          return json([
            {
              siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456' },
              sekolah: sekolahWithoutLogo,
              kelas: { id: 1, nama_kelas: 'VIII A' },
              riwayat: { id: 1, kelas_id: 1, rombel: 'A' },
              semester: { id: 3, tipe_semester: 'Ganjil' },
              tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
              nilai: { juz_yang_diujikan: '30', nilai_akhir: 90 },
              details: []
            }
          ]);
        }
        return json({ details: [], data: [] });
      });

      await page.setViewportSize({ width: 1280, height: 900 });
      await page.goto(rUrl, { waitUntil: 'networkidle' });

      const header = page.locator('.header-section').first();
      await header.waitFor({ state: 'visible', timeout: 10000 });
      await expect(header.locator('img[alt="Logo"]')).toHaveAttribute(
        'src',
        'data:image/png;base64,dGVzdA=='
      );
      await expect(header).toHaveCSS('margin-top', '-8px');
      await expect(header).toHaveCSS('margin-bottom', '-4px');

      const lines = header.locator('.kop-line');
      await expect(lines).toHaveCount(3);
      await expect(lines.nth(0)).toHaveCSS('font-style', 'italic');
      await expect(lines.nth(0)).toHaveCSS('margin-top', '8px');
      await expect(lines.nth(0)).toHaveCSS('margin-bottom', '-4px');
      await expect(lines.nth(1)).toHaveCSS('margin-top', '-2px');
      await expect(lines.nth(1)).toHaveCSS('font-style', 'normal');
      await expect(lines.nth(2)).toHaveCSS('font-style', 'italic');
      await expect(lines.nth(2)).toHaveCSS('margin-bottom', '-3px');

      const divider = page.locator('.kop-divider').first();
      await expect(divider).toHaveCSS('margin-bottom', '10px');
    });
  }

  test('Konfigurasi Kop menyimpan toggle tampilkan_rombel aktif/nonaktif', async ({ page }) => {
    let savedPayload = null;

    await page.addInitScript(() => {
      localStorage.setItem('siakad_role', 'admin');
      localStorage.setItem('siakad_active_sekolah_id', '1');
    });

    await page.route('http://localhost:8080/api/**', async (route) => {
      const req = route.request();
      const url = req.url();
      const json = (data) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(data) });

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json({ id: 1, role: 'admin', nama: 'Admin Test', email: 'admin@siakad.com' });
      if (url.includes('/api/sekolah')) {
        return json({
          data: [
            {
              id: 1,
              nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
              jenjang: 'SMP',
              alamat: 'Jl. Tjilik Riwut KM 8',
              fitur: JSON.stringify(['input_diniyah', 'cetak_rapor']),
              kop_surat: LEGACY_KOP_ARRAY
            }
          ]
        });
      }
      if (url.endsWith('/api/guru/sekolah/1')) {
        return json({
          id: 1,
          nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
          jenjang: 'SMP',
          alamat: 'Jl. Tjilik Riwut KM 8',
          logo_base64: 'data:image/png;base64,dGVzdA==',
          logo_x: 600,
          logo_y: 20,
          logo_size: 80,
          divider_thickness: 3,
          kop_surat: LEGACY_KOP_ARRAY
        });
      }
      if (url.includes('/materi-tahfiz/all') || url.includes('/mapel-diniyah/all')) return json([]);
      if (url.includes('/konfigurasi-nilai-tahfiz')) return json({ kriteria_penilaian: [] });
      if (url.includes('/konfigurasi-nilai-diniyah')) return json({ kriteria_penilaian: [] });
      if (url.includes('/keseharian/indikator')) return json({ data: [] });
      if (url.includes('/pelanggaran/jenis') || url.includes('/iqob/jenis')) return json({ data: [] });
      if (url.includes('/api/guru/tahun-ajaran')) {
        return json([{ id: 1, nama_tahun: '2026/2027', status: 'Active', semesters: [{ id: 1, tipe_semester: 'Ganjil', status_aktif: true }] }]);
      }
      if (url.includes('/api/guru/sekolah/1/rapor-logo') && req.method() === 'PUT') {
        savedPayload = JSON.parse(req.postData() || '{}');
        return json({ id: 1, ...savedPayload });
      }
      return json({ data: [] });
    });

    await page.goto('/guru/konfigurasi', { waitUntil: 'networkidle' });
    await page.getByRole('tab', { name: /Kop & Logo Rapor/i }).click();

    const rombelCheckbox = page.locator('#kop-tampilkan-rombel');
    await expect(rombelCheckbox).toBeChecked();
    await expect(page.locator('.rapor-rombel-card')).toContainText('Aktif');

    await rombelCheckbox.uncheck();
    await expect(page.locator('.rapor-rombel-card')).toContainText('Nonaktif');
    await expect(page.locator('.rapor-rombel-card')).toContainText('contoh: VII');

    await page.getByRole('button', { name: /Simpan Pengaturan/i }).click();
    await expect.poll(() => savedPayload).not.toBeNull();
    expect(JSON.parse(savedPayload.kop_surat).tampilkan_rombel).toBe(false);
  });

  test('Rapor menyembunyikan rombel saat tampilkan_rombel=false dan menampilkannya saat true', async ({
    page
  }) => {
    let showRombel = false;

    await page.addInitScript(() => localStorage.setItem('siakad_role', 'guru'));

    await page.route('http://localhost:8080/api/**', async (route) => {
      const url = route.request().url();
      const json = (data) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(data) });

      const kopObj = JSON.stringify({
        lines: [{ text: 'SMP ISLAM IMAM NAWAWI', color: '#000', size: 16, bold: true }],
        tampilkan_rombel: showRombel
      });
      const sekolahMock = {
        id: 1,
        nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
        jenjang: 'SMP',
        alamat: 'Jl. Tjilik Riwut KM 8',
        kepala_sekolah: 'M. HUSAINI, S.Pd.I.',
        kop_surat: kopObj
      };

      if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
      if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad' });
      if (url.includes('/konfigurasi-nilai')) return json({ kriteria_penilaian: [], pembagi: 1 });
      if (url.includes('/materi-tahfiz')) return json([]);
      if (url.includes('/catatan-rapor')) {
        return json(url.includes('/kelas/') ? { catatan: [] } : { catatan: '' });
      }
      if (url.includes('/api/guru/sekolah/1')) return json(sekolahMock);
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
      if (url.includes('/rapor-diniyah')) {
        return json({
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
          sekolah: sekolahMock,
          kelas: { id: 1, nama_kelas: 'VIII' },
          riwayat: { id: 1, kelas_id: 1, rombel: 'Ikhwan' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          mapel_nilai: []
        });
      }
      if (url.includes('/keseharian-masal')) {
        return json([
          {
            siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', jenis_kelamin: 'L' },
            sekolah: sekolahMock,
            kelas: { id: 1, nama_kelas: 'VII (Tujuh)', tingkat: 'SMP' },
            riwayat: { id: 1, kelas_id: 1, rombel: 'A' },
            indikators: [],
            rekaps: [],
            pelanggaran: [],
            iqob: []
          }
        ]);
      }
      if (url.includes('/nilai-tahsin')) {
        return json({
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
          sekolah: sekolahMock,
          kelas: { id: 1, nama_kelas: 'VIII' },
          riwayat: { id: 1, kelas_id: 1, rombel: 'Akhwat' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          nilai: { id: 1, jilid: 4, nilai_akhir: 90 },
          details: [{ id: 1, indikator_id: 1, nilai: 90 }],
          indikator_list: [{ id: 1, nama_indikator: 'Makhraj', jilid: 4 }]
        });
      }
      if (url.includes('/riwayat-tasmi')) return json([{ tahap: 1, tahun_ajaran_id: 2, semester_id: 3 }]);
      if (url.includes('/nilai-tasmi') || url.includes('/nilai-tahfiz')) {
        return json({
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nis: '24001', nisn: '123456' },
          kelas: { id: 1, nama_kelas: 'IX' },
          riwayat: { id: 1, kelas_id: 1, rombel: 'B' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          nilai: { juz_yang_diujikan: '30', nilai_akhir: 95 },
          details: []
        });
      }
      return json([]);
    });

    // Mode Nonaktif -> rombel tidak muncul pada berbagai rapor
    await page.goto('/guru/rapor/diniyah/1?sekolah_id=1', { waitUntil: 'networkidle' });
    await page.locator('#student-class').waitFor({ state: 'visible', timeout: 10000 });
    await expect(page.locator('#student-class')).toHaveText('VIII');

    await page.goto('/guru/rapor/keseharian/kelas/1/masal?sekolah_id=1', { waitUntil: 'networkidle' });
    await expect(page.locator('.info-value').nth(2)).toHaveText('VII (Tujuh)');

    await page.goto('/guru/rapor/tahsin/1?sekolah_id=1', { waitUntil: 'networkidle' });
    await expect(page.locator('#student-class')).toHaveText('VIII');

    await page.goto('/guru/rapor/kelulusan-v2/1?sekolah_id=1', { waitUntil: 'networkidle' });
    await expect(page.locator('#student-class')).toHaveText('IX');

    // URL legacy berisi `- Rombel B` juga tetap dibersihkan bila backend tidak kirim kelas
    await page.goto(
      '/guru/rapor/tasmi/1?sekolah_id=1&kelas=IX%20-%20Rombel%20B&rombel=B',
      { waitUntil: 'networkidle' }
    );
    await expect(page.locator('#student-class')).toHaveText('IX');

    // Mode Aktif -> rombel tampil kembali
    showRombel = true;
    await page.goto('/guru/rapor/diniyah/1?sekolah_id=1', { waitUntil: 'networkidle' });
    await expect(page.locator('#student-class')).toHaveText('VIII Ikhwan');

    await page.goto('/guru/rapor/kelulusan-v2/1?sekolah_id=1', { waitUntil: 'networkidle' });
    await expect(page.locator('#student-class')).toHaveText('IX B');
  });
});
