import { test, expect } from '@playwright/test';

async function setupAnalitikRoutes(page, { sekolahList, aksesMap, handlers = {} }) {
  await page.addInitScript(() => localStorage.setItem('siakad_role', 'guru'));
  await page.route('http://localhost:8080/api/**', async (route) => {
    const url = route.request().url();
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.endsWith('/api/system/status')) return json({ maintenance_mode: false });
    if (url.endsWith('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust Test' });
    if (url.endsWith('/api/guru/me/profil')) {
      return json({ nama_lengkap: 'Ust Test', akses_sekolah: JSON.stringify(aksesMap) });
    }
    if (url.endsWith('/api/guru/sekolah')) {
      return json({ data: sekolahList });
    }
    if (url.includes('/api/guru/tahun-ajaran')) {
      return json([
        {
          id: 2,
          nama_tahun: '2026/2027',
          status: 'Active',
          semesters: [{ id: 1, tipe_semester: 'Ganjil', status_aktif: true }]
        }
      ]);
    }
    if (url.includes('/api/guru/me/presensi/')) return json({});

    if (url.includes('/analitik/meta') && handlers.meta) return json(handlers.meta(url));
    if (url.includes('/analitik/alquran') && handlers.alquran) return json(handlers.alquran(url));
    if (url.includes('/dashboard/diniyah') && handlers.diniyah) return json(handlers.diniyah(url));
    if (url.includes('/analitik/tahsin') && handlers.tahsin) return json(handlers.tahsin(url));
    if (url.includes('/analitik/tahfiz') && handlers.tahfiz) return json(handlers.tahfiz(url));
    if (url.includes('/analitik/keseharian') && handlers.keseharian) return json(handlers.keseharian(url));
    if (/\/analitik\/oaa-siswa\/\d+/.test(url) && handlers.oaaDetail) return json(handlers.oaaDetail(url));
    if (url.includes('/analitik/oaa-siswa') && handlers.oaaList) return json(handlers.oaaList(url));

    return json({ data: [] });
  });
}

test('SD paket_alquran hanya menampilkan tab Tahsin & Tahfiz serta OAA khusus Al-Quran', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('siakad_active_sekolah_id', '3');
    localStorage.setItem('siakad_active_sekolah_name', 'SD Nawawi');
  });

  await setupAnalitikRoutes(page, {
    sekolahList: [
      {
        id: 3,
        nama_sekolah: 'SD Nawawi',
        jenjang: 'SD',
        fitur: JSON.stringify(['paket_alquran', 'input_tahfiz', 'input_tasmi', 'input_tahsin'])
      }
    ],
    aksesMap: { 3: ['paket_alquran', 'input_tahfiz', 'input_tasmi', 'input_tahsin'] },
    handlers: {
      meta: () => ({
        sekolah: { id: 3, nama_sekolah: 'SD Nawawi', jenjang: 'SD' },
        allowed_modules: ['tahsin', 'tahfiz'],
        combined_alquran: true,
        total_siswa_aktif: 53,
        kelas_rombels: [{ key: '14:A', kelas_id: 14, tingkat: 'I', rombel: 'A', label: 'I A', total_siswa: 26 }]
      }),
      alquran: () => ({
        kpi: {
          total_siswa: 53,
          sudah_dinilai: 17,
          belum_dinilai: 36,
          persen_tuntas: 32.1,
          is_sempurna: false,
          tahsin_count: 6,
          tahfiz_count: 11,
          tahsin_only_count: 6,
          tahfiz_only_count: 11,
          ganda_count: 0,
          rata_nilai: 84.0,
          rata_tahsin: 82.0,
          rata_tahfiz: 85.1,
          kelas_sempurna_count: 0,
          total_kelas: 2
        },
        class_bars: [
          {
            kelas_id: 14,
            rombel: 'A',
            label: 'I A',
            total_siswa: 26,
            sudah_dinilai: 10,
            belum_dinilai: 16,
            persen_tuntas: 38.5,
            is_sempurna: false,
            tahsin_count: 4,
            tahfiz_count: 6,
            tahsin_only_count: 4,
            tahfiz_only_count: 6,
            ganda_count: 0,
            avg_nilai: 84.8
          },
          {
            kelas_id: 14,
            rombel: 'B',
            label: 'I B',
            total_siswa: 27,
            sudah_dinilai: 7,
            belum_dinilai: 20,
            persen_tuntas: 25.9,
            is_sempurna: false,
            tahsin_count: 2,
            tahfiz_count: 5,
            tahsin_only_count: 2,
            tahfiz_only_count: 5,
            ganda_count: 0,
            avg_nilai: 82.9
          }
        ],
        predikats: [
          { arab: 'مُمْتَاز', indo: 'Istimewa', label: 'مُمْتَاز (Istimewa)', count: 7, pct: 41.2 },
          { arab: '-', indo: 'Belum Dinilai', label: 'Belum Dinilai', count: 36, pct: 0 }
        ],
        unassessed_students: [
          { siswa_id: 30, nama: 'Budi Kosong', nis: '3099', kelas_label: 'I A', status_draft: 'Belum ada nilai Tahsin/Tahfiz' }
        ],
        overlap_students: []
      }),
      tahsin: () => ({
        skor_min: 1,
        skor_maks: 5,
        weak_threshold_label: 'Skor < 3 (Skala 1–5)',
        cross_track: { other_label: 'Tahfiz Semester', other_assessed: 11, combined_assessed: 17, combined_unassessed: 36 },
        kriteria: [
          { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa' },
          { min: 80, max: 89, arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik' },
          { min: 70, max: 79, arab: 'جَيِّد', indo: 'Baik' },
          { min: 60, max: 69, arab: 'مَقْبُول', indo: 'Cukup' },
          { min: 0, max: 59, arab: 'رَاسِب', indo: 'Mengulang' }
        ],
        kpi: {
          total_siswa: 53,
          terdata_jilid: 8,
          belum_masuk_jilid: 45,
          sudah_dinilai: 6,
          belum_dinilai: 47,
          jilid_utama: 3,
          rata_nilai_jilid: 82.0
        },
        class_bars: [
          { label: 'I A', total_siswa: 26, sudah_dinilai: 4, avg_nilai: 85.0, avg_pct: 85.0 },
          { label: 'I B', total_siswa: 27, sudah_dinilai: 2, avg_nilai: 76.0, avg_pct: 76.0 }
        ],
        jilid_bars: [1, 2, 3, 4, 5, 6].map((j) => ({
          jilid: j,
          nama_jilid: `Jilid ${j}`,
          fokus: j === 3 ? 'Harakat & Sukun' : '',
          total_terdata: j === 3 ? 6 : 0,
          sudah_dinilai: j === 3 ? 6 : 0,
          belum_dinilai: 0,
          rata_nilai: j === 3 ? 82.0 : 0
        })),
        jilid_details: {
          '3': {
            jilid: 3,
            nama_jilid: 'Jilid 3',
            fokus: 'Harakat & Sukun',
            total_terdata: 6,
            sudah_dinilai: 6,
            belum_dinilai: 0,
            rata_nilai: 82.0,
            jumlah_indikator: 1,
            indicators: [
              { kode: 'j3_sukun', nama: 'Bacaan Sukun', bobot_persen: 65, avg_score: 2.5, filled_count: 6, weak_count: 2, classes: { 'I A': 2 } }
            ],
            predikats: [
              { kode: 'مُمْتَاز', indo: 'Istimewa', label: 'مُمْتَاز (Istimewa)', count: 4, pct: 66.7, classes: { 'I A': 4 } },
              { kode: 'جَيِّد', indo: 'Baik', label: 'جَيِّد (Baik)', count: 2, pct: 33.3, classes: { 'I A': 2 } }
            ],
            priority_students: [
              { siswa_id: 30, nama: 'Ali SD', kelas_label: 'I A', jilid: 3, nilai_akhir: 72.0, predikat: 'جَيِّد', jumlah_indikator: 5 }
            ]
          }
        }
      }),
      tahfiz: (url) => ({
        submodul: url.includes('tasmi') ? 'tasmi' : 'semester',
        aktif_sambung_ayat: false,
        cross_track: url.includes('tasmi')
          ? null
          : { other_label: 'Tahsin', other_assessed: 6, combined_assessed: 17, combined_unassessed: 36 },
        counts: { semester: 11, kelulusan: 0, sambung_ayat: 0, tasmi: 7, tasmi_by_tahap: { '1': 4, '2': 3 } },
        detail_count: 25,
        kpi: {
          total_siswa: 53,
          sudah_dinilai: 11,
          rata_nilai: 85.1,
          rata_jumlah_materi: 11.4,
          sambung_ayat_avg: 0,
          sambung_ayat_count: 0,
          tasmi_avg: 87.5,
          tasmi_count: 7,
          weakest_indikator: { kode: 'mad', nama: 'Mad', skor_min: 0, skor_maks: 5, avg_raw: 3.8, avg_pct: 76 }
        },
        indikator_bars: [
          { kode: 'hafalan', nama: 'Hafalan', skor_min: 0, skor_maks: 5, avg_raw: 4.4, avg_pct: 88, sample_count: 25 },
          { kode: 'mad', nama: 'Mad', skor_min: 0, skor_maks: 5, avg_raw: 3.8, avg_pct: 76, sample_count: 25 }
        ],
        predikats: [
          { arab: 'مُمْتَاز', indo: 'Mumtaz', label: 'Mumtaz (100)', count: 3, pct: 27.3 },
          { arab: 'جَيِّد', indo: 'Jayyid', label: 'Jayyid (70–89)', count: 8, pct: 72.7 }
        ],
        priority_students: []
      }),
      oaaList: () => ({
        students: [{ siswa_id: 30, nama: 'Ali SD', nis: '3001', kelas_id: 14, kelas_label: 'I A', rombel: 'A' }],
        total: 1
      }),
      oaaDetail: () => ({
        siswa: { siswa_id: 30, nama: 'Ali SD', nis: '3001', kelas_label: 'I A', jenjang: 'SD' },
        allowed_modules: ['tahsin', 'tahfiz'],
        indeks_oaa: 82.0,
        predikat_oaa: 'Jayyid Jiddan (Baik Sekali)',
        axes: [{ key: 'alquran', label: "Al-Qur'an", score: 82.0, available: true, subtitle: 'Tahfiz 84.0 • Tahsin Jilid 3' }],
        ringkasan: ["Al-Qur'an: Tahfiz 84.0 (11 materi)."],
        rekomendasi: 'Prioritas pembinaan terdekat ada pada pilar Al-Qur\'an.',
        detail: {
          alquran: { tahfiz_nilai: 84, tahfiz_surah: 11, sambung_ayat: 0, tasmi_nilai: 87.5, tahsin_jilid: 3, tahsin_nilai_asli: 2.5, tahsin_skala_maks: 5, tahsin_predikat: 'C' }
        }
      })
    }
  });

  await page.goto('/guru/analitik', { waitUntil: 'networkidle' });
  await expect(page.getByRole('button', { name: "Al-Qur'an (Gabungan)", exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Tahsin', exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: "Tahfiz & Tasmi'", exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Diniyah', exact: true })).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Keseharian', exact: true })).toHaveCount(0);

  await expect(page.getByText('Penilaian Belum Sempurna — 36 dari 53 Siswa Belum Dinilai')).toBeVisible();
  await expect(page.getByText('Budi Kosong')).toBeVisible();

  await page.getByRole('button', { name: 'Tahsin', exact: true }).click();
  await expect(page.getByText(/Catatan jalur:/)).toBeVisible();
  await page.getByRole('button', { name: /Lihat Detail Jilid 3/i }).click();
  await expect(page.getByText('I A: 2 siswa')).toBeVisible();
  await expect(page.getByText('I A: 4 siswa')).toBeVisible();
  await expect(page.getByText('(65%)')).toBeVisible();
  await page.getByText('Ali SD').click();
  await expect(page.getByText('Kartu Profil Lintas Pilar')).toBeVisible();
  await expect(page.locator('.oaa-index-box strong')).toHaveText('82,0');
  await page.getByRole('button', { name: 'Tutup panel' }).click();

  await page.getByRole('button', { name: "Tahfiz & Tasmi'", exact: true }).click();
  await expect(page.getByText(/Catatan jalur:/)).toBeVisible();
  await expect(page.getByText('4,40/5')).toBeVisible();
  await page.getByRole('button', { name: /Lihat Gabungan Al-Qur'an/i }).click();
  await expect(page.getByText('Penilaian Belum Sempurna — 36 dari 53 Siswa Belum Dinilai')).toBeVisible();

  await page.getByRole('button', { name: "Tahfiz & Tasmi'", exact: true }).click();
  await page.getByRole('button', { name: /Tasmi' Tahap 1–5/i }).click();
  await expect(page.getByRole('button', { name: 'Semua Tahap' })).toBeVisible();
});

test('SMP 4 pilar menampilkan toggle PTS/PAS Diniyah, Keseharian, dan Radar 4 sumbu OAA', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('siakad_active_sekolah_id', '1');
    localStorage.setItem('siakad_active_sekolah_name', 'SMP Nawawi');
  });

  await setupAnalitikRoutes(page, {
    sekolahList: [
      {
        id: 1,
        nama_sekolah: 'SMP Nawawi',
        jenjang: 'SMP',
        fitur: JSON.stringify(['input_diniyah', 'rapor_keseharian', 'paket_alquran'])
      }
    ],
    aksesMap: { 1: ['input_diniyah', 'rapor_keseharian', 'paket_alquran'] },
    handlers: {
      meta: () => ({
        sekolah: { id: 1, nama_sekolah: 'SMP Nawawi', jenjang: 'SMP' },
        allowed_modules: ['diniyah', 'tahsin', 'tahfiz', 'keseharian'],
        total_siswa_aktif: 105,
        kelas_rombels: [
          { key: '1:A', kelas_id: 1, tingkat: 'VII', tingkat_level: 1, rombel: 'A', label: 'VII A', total_siswa: 29 },
          { key: '1:B', kelas_id: 1, tingkat: 'VII', tingkat_level: 1, rombel: 'B', label: 'VII B', total_siswa: 28 }
        ]
      }),
      diniyah: () => [
        { id: 10, nama: 'Ahmad SMP', tingkat: 'VII', tingkat_level: 1, rombel: 'A', mapel: 'Fikih', rata_uh: 90, murni_pts: 58, remidi_pts: 76, na_pts: 76, pas: 84, nilai: 84, kelas_id: 1 },
        { id: 11, nama: 'Zaki SMP', tingkat: 'VII', tingkat_level: 1, rombel: 'B', mapel: 'Fikih', rata_uh: 62, murni_pts: 52, remidi_pts: null, na_pts: 52, pas: 58, nilai: 57.8, kelas_id: 1 },
        { id: 12, nama: 'Budi SMP', tingkat: 'VIII', tingkat_level: 2, rombel: 'A', mapel: 'Fikih', rata_uh: 85, murni_pts: 80, remidi_pts: null, na_pts: 80, pas: 82, nilai: 82.6, kelas_id: 2 }
      ],
      keseharian: () => ({
        kpi: {
          total_siswa: 105,
          jumlah_indikator_aktif: 14,
          rata_adab_keseluruhan: 91.2,
          adab_tertinggi: { nama: 'Sholat 5 waktu', avg_poin: 95.4 },
          adab_terlemah: { nama: 'Keaktifan Bahasa Arab', avg_poin: 79.1 },
          total_pelanggaran: 128,
          total_poin_pelanggaran: 2400,
          total_iqob: 86,
          total_poin_iqob: 1600,
          total_pemutihan: 2,
          total_poin_pemutihan: 90
        },
        indikator_bars: [{ id: 1, nama: 'Sholat 5 waktu', avg_poin: 95.4, sample_count: 105 }],
        top_violations: [{ nama: 'Tabdzir', count: 42, total_poin: 630 }],
        top_iqobs: [{ nama: 'Bersih Masjid', count: 41, total_poin: 410 }],
        class_bars: [
          { label: 'VII A', total_siswa: 29, sudah_dinilai: 29, avg_nilai: 93.1, avg_pct: 93.1, secondary_count: 12, tertiary_count: 10 },
          { label: 'VII B', total_siswa: 28, sudah_dinilai: 28, avg_nilai: 88.5, avg_pct: 88.5, secondary_count: 25, tertiary_count: 18 }
        ],
        priority_students: [{ siswa_id: 11, nama: 'Zaki SMP', kelas_label: 'VII B', avg_adab: 82.5, pelanggaran_count: 2, iqob_count: 1, pemutihan_count: 0 }]
      }),
      oaaList: () => ({
        students: [{ siswa_id: 11, nama: 'Zaki SMP', nis: '1002', kelas_id: 1, kelas_label: 'VII A', rombel: 'A' }],
        total: 1
      }),
      oaaDetail: () => ({
        siswa: { siswa_id: 11, nama: 'Zaki SMP', nis: '1002', kelas_label: 'VII A', jenjang: 'SMP' },
        allowed_modules: ['diniyah', 'tahsin', 'tahfiz', 'keseharian'],
        indeks_oaa: 74.5,
        predikat_oaa: 'Jayyid (Baik)',
        axes: [
          { key: 'alquran', label: "Al-Qur'an", score: 85, available: true, subtitle: 'Tahfiz 85' },
          { key: 'diniyah', label: 'Diniyah', score: 58, available: true, subtitle: 'Fikih 58' },
          { key: 'adab', label: 'Adab', score: 82.5, available: true, subtitle: '14 indikator' },
          { key: 'disiplin', label: 'Disiplin', score: 65, available: true, subtitle: 'Sisa 35 poin' }
        ],
        ringkasan: ['Diniyah: Fokus perbaikan Fikih.'],
        rekomendasi: 'Prioritas pembinaan terdekat ada pada pilar Diniyah.',
        detail: {
          diniyah: { rata_rapor: 57.8, jumlah_mapel: 1, daftar_mapel: [{ mapel: 'Fikih', rata_uh: 62, na_pts: 52, pas: 58, nilai_rapor: 57.8 }] },
          disiplin: { skor_disiplin: 65, pelanggaran_count: 2, poin_pelanggaran: 45, iqob_count: 1, pemutihan_count: 0 }
        }
      })
    }
  });

  await page.goto('/guru/analitik', { waitUntil: 'networkidle' });
  await expect(page.getByRole('button', { name: 'Diniyah', exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: "Al-Qur'an (Gabungan)", exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Keseharian', exact: true })).toBeVisible();

  await expect(page.getByLabel('Grafik Mapel Kelas VII A')).toBeVisible();
  await expect(page.getByLabel('Grafik Mapel Kelas VII B')).toBeVisible();
  await expect(page.getByLabel('Grafik Mapel Kelas VIII A')).toBeVisible();
  await expect(page.getByText('Ketuntasan KKM per Rombel')).toBeVisible();
  await expect(page.getByText('Siswa Prioritas Diniyah')).toHaveCount(0);

  await page.getByRole('button', { name: 'Per Angkatan' }).click();
  await expect(page.getByLabel('Grafik Mapel Kelas VII', { exact: true })).toBeVisible();
  await expect(page.getByLabel('Grafik Mapel Kelas VIII', { exact: true })).toBeVisible();

  await page.getByRole('button', { name: 'PAS & Nilai Rapor' }).click();
  await expect(page.getByText('Rata-rata Nilai PAS')).toBeVisible();

  await page.getByRole('button', { name: 'Keseharian' }).click();
  await expect(page.getByText('14 Indikator Keseharian (Skala 0–100)')).toBeVisible();
  await expect(page.getByText('Perbandingan Adab & Jumlah Pelanggaran Antar Kelas')).toBeVisible();
  await expect(page.getByText('42 kasus')).toBeVisible();
  await expect(page.getByText('630 p')).toHaveCount(0);
  await expect(page.getByText('2 kali')).toBeVisible();

  await page.getByRole('button', { name: 'Panduan Raker' }).click();
  await expect(page.getByText('Cara Membaca & Memakai Analitik Terpadu')).toBeVisible();
  await page.getByRole('button', { name: 'Mengerti, Tutup Panduan' }).click();

  await page.getByText('Zaki SMP').click();
  await expect(page.getByLabel('Grafik Radar OAA')).toBeVisible();
});

test('Guru dengan izin parsial di SMP hanya melihat tab sesuai izinnya', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('siakad_active_sekolah_id', '1');
    localStorage.setItem('siakad_active_sekolah_name', 'SMP Nawawi');
  });

  await setupAnalitikRoutes(page, {
    sekolahList: [
      {
        id: 1,
        nama_sekolah: 'SMP Nawawi',
        jenjang: 'SMP',
        fitur: JSON.stringify(['input_diniyah', 'rapor_keseharian', 'paket_alquran'])
      }
    ],
    aksesMap: { 1: ['paket_alquran'] },
    handlers: {
      meta: () => ({
        sekolah: { id: 1, nama_sekolah: 'SMP Nawawi', jenjang: 'SMP' },
        allowed_modules: ['tahsin', 'tahfiz'],
        combined_alquran: true,
        total_siswa_aktif: 105,
        kelas_rombels: []
      }),
      alquran: () => ({
        kpi: {
          total_siswa: 105,
          sudah_dinilai: 105,
          belum_dinilai: 0,
          persen_tuntas: 100,
          is_sempurna: true,
          tahsin_count: 41,
          tahfiz_count: 66,
          tahsin_only_count: 39,
          tahfiz_only_count: 64,
          ganda_count: 2,
          rata_nilai: 80.1,
          rata_tahsin: 76.5,
          rata_tahfiz: 82.0,
          kelas_sempurna_count: 2,
          total_kelas: 2
        },
        class_bars: [
          {
            kelas_id: 1,
            rombel: 'A',
            label: 'VII A',
            total_siswa: 53,
            sudah_dinilai: 53,
            belum_dinilai: 0,
            persen_tuntas: 100,
            is_sempurna: true,
            tahsin_count: 21,
            tahfiz_count: 34,
            tahsin_only_count: 19,
            tahfiz_only_count: 32,
            ganda_count: 2,
            avg_nilai: 81.2
          }
        ],
        predikats: [
          { arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik', label: 'جَيِّد جِدًّا (Sangat Baik)', count: 60, pct: 57.1 }
        ],
        unassessed_students: [],
        overlap_students: [
          {
            siswa_id: 901,
            nama: 'Zaid Ganda',
            kelas_label: 'VII A',
            tahsin_jilid: 6,
            tahsin_nilai: 80.5,
            tahsin_predikat: 'جَيِّد جِدًّا',
            tahfiz_materi: 12,
            tahfiz_nilai: 86.0,
            tahfiz_predikat: 'جَيِّد جِدًّا'
          }
        ]
      }),
      tahsin: () => ({
        skor_min: 1,
        skor_maks: 100,
        weak_threshold_label: 'Skor < 70 (Skala 1–100)',
        kpi: { total_siswa: 105, terdata_jilid: 41, belum_masuk_jilid: 64, sudah_dinilai: 37, belum_dinilai: 68, jilid_utama: 6, rata_nilai_jilid: 76.5 },
        jilid_bars: [1, 2, 3, 4, 5, 6].map((j) => ({ jilid: j, nama_jilid: `Jilid ${j}`, fokus: '', total_terdata: j === 6 ? 39 : 0, sudah_dinilai: j === 6 ? 37 : 0, belum_dinilai: j === 6 ? 2 : 0, rata_nilai: j === 6 ? 76.5 : 0 })),
        jilid_details: { '6': { jilid: 6, nama_jilid: 'Jilid 6', fokus: '', total_terdata: 39, sudah_dinilai: 37, belum_dinilai: 2, rata_nilai: 76.5, jumlah_indikator: 0, indicators: [], predikats: [], priority_students: [] } }
      }),
      tahfiz: () => ({
        submodul: 'semester',
        aktif_sambung_ayat: true,
        counts: { semester: 65, kelulusan: 0, sambung_ayat: 91, tasmi: 3, tasmi_by_tahap: {} },
        detail_count: 100,
        kpi: { total_siswa: 105, sudah_dinilai: 65, rata_nilai: 82.0, rata_jumlah_materi: 15, sambung_ayat_avg: 78, sambung_ayat_count: 91, tasmi_avg: 84, tasmi_count: 3, weakest_indikator: null },
        indikator_bars: [],
        predikats: [],
        priority_students: []
      })
    }
  });

  await page.goto('/guru/analitik', { waitUntil: 'networkidle' });
  await expect(page.getByRole('button', { name: "Al-Qur'an (Gabungan)", exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Tahsin', exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: "Tahfiz & Tasmi'", exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Diniyah', exact: true })).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Keseharian', exact: true })).toHaveCount(0);
  await expect(page.getByText('Cakupan 100%, Terdapat 2 Siswa Terdata di Kedua Jalur')).toBeVisible();
  await expect(page.getByText('Zaid Ganda')).toBeVisible();
});
