import { test, expect } from '@playwright/test';

const SAMPLE_SISWA = {
  id: 1,
  nama_lengkap: 'Ahmad Fauzan',
  nis: '24001',
  nisn: '0134567890',
  jenis_kelamin: 'L'
};

const SAMPLE_SEKOLAH = {
  id: 1,
  nama_sekolah: 'SMP ISLAM IMAM NAWAWI',
  alamat: 'Palangka Raya',
  kepala_sekolah: 'M. HUSAINI, S.Pd.I.'
};

const SAMPLE_KELAS = { id: 10, tingkat: 'VII', nama_kelas: 'VII (Tujuh)' };
const SAMPLE_RIWAYAT = { id: 1, kelas_id: 10, rombel: 'A' };
const SAMPLE_SEMESTER = { id: 3, tipe_semester: 'Ganjil' };
const SAMPLE_TAHUN = { id: 2, nama_tahun: '2026/2027' };

async function installStandardFormMocks(page) {
  await page.addInitScript(() => localStorage.setItem('siakad_role', 'guru'));

  await page.route('http://localhost:8080/api/**', async (route) => {
    const url = route.request().url();
    const json = (data, status = 200) =>
      route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad' });
    if (url.includes('/konfigurasi-nilai')) return json({ kriteria_penilaian: [], pembagi: 1 });
    if (url.includes('/materi-tahfiz')) {
      return json([{ id: 1, nama_materi: 'An-Naba', juz: 30, urutan: 1 }]);
    }
    if (url.includes('/api/guru/sekolah/1')) return json(SAMPLE_SEKOLAH);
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
    if (url.includes('/catatan-rapor')) {
      if (url.includes('/kelas/')) return json({ catatan: [{ siswa_id: 1, catatan: 'Baik' }] });
      return json({ catatan: 'Baik' });
    }

    if (url.includes('/rapor-diniyah-masal')) {
      return json([
        {
          siswa: SAMPLE_SISWA,
          sekolah: SAMPLE_SEKOLAH,
          kelas: SAMPLE_KELAS,
          rombel: 'A',
          semester: SAMPLE_SEMESTER,
          tahun_ajaran: SAMPLE_TAHUN,
          mapel_nilai: []
        }
      ]);
    }
    if (url.includes('/rapor-diniyah')) {
      return json({
        siswa: SAMPLE_SISWA,
        sekolah: SAMPLE_SEKOLAH,
        kelas: SAMPLE_KELAS,
        rombel: 'A',
        semester: SAMPLE_SEMESTER,
        tahun_ajaran: SAMPLE_TAHUN,
        mapel_nilai: []
      });
    }

    if (url.includes('/keseharian-masal')) {
      return json([
        {
          siswa: SAMPLE_SISWA,
          sekolah: SAMPLE_SEKOLAH,
          kelas: SAMPLE_KELAS,
          riwayat: SAMPLE_RIWAYAT,
          semester: SAMPLE_SEMESTER,
          tahun_ajaran: SAMPLE_TAHUN,
          indikators: [{ id: 1, nama: 'Kedisiplinan Shalat' }],
          rekaps: [{ indikator_id: 1, poin_akhir: 95 }],
          pelanggaran: [],
          iqob: []
        }
      ]);
    }
    if (url.includes('/api/guru/keseharian/rapor/')) {
      return json({
        data: {
          siswa: SAMPLE_SISWA,
          sekolah: SAMPLE_SEKOLAH,
          kelas: SAMPLE_KELAS,
          riwayat: SAMPLE_RIWAYAT,
          semester: SAMPLE_SEMESTER,
          tahun_ajaran: SAMPLE_TAHUN,
          indikators: [{ id: 1, nama: 'Kedisiplinan Shalat' }],
          rekaps: [{ indikator_id: 1, poin_akhir: 95 }],
          pelanggaran: [],
          iqob: []
        }
      });
    }

    if (url.includes('/tahsin-v2-masal') || url.includes('/tahsin-masal')) {
      return json([
        {
          siswa: SAMPLE_SISWA,
          sekolah: SAMPLE_SEKOLAH,
          kelas: SAMPLE_KELAS,
          riwayat: SAMPLE_RIWAYAT,
          semester: SAMPLE_SEMESTER,
          tahun_ajaran: SAMPLE_TAHUN,
          nilai: { jilid: 6, nilai_akhir: 92 },
          indikator_list: [{ jilid: 6, kode: 'T1', indikator: 'Kelancaran', urutan: 1 }],
          details: [{ kode: 'T1', nilai: 92 }]
        }
      ]);
    }
    if (url.includes('/nilai-tahsin-v2') || url.includes('/nilai-tahsin')) {
      return json({
        siswa: SAMPLE_SISWA,
        sekolah: SAMPLE_SEKOLAH,
        kelas: SAMPLE_KELAS,
        riwayat: SAMPLE_RIWAYAT,
        semester: SAMPLE_SEMESTER,
        tahun_ajaran: SAMPLE_TAHUN,
        nilai: { jilid: 6, nilai_akhir: 92 },
        indikator_list: [{ jilid: 6, kode: 'T1', indikator: 'Kelancaran', urutan: 1 }],
        details: [{ kode: 'T1', nilai: 92 }]
      });
    }

    if (url.includes('/tahfiz-v2-masal') || url.includes('/tahfiz-masal')) {
      return json([
        {
          siswa: SAMPLE_SISWA,
          sekolah: SAMPLE_SEKOLAH,
          kelas: SAMPLE_KELAS,
          riwayat: SAMPLE_RIWAYAT,
          semester: SAMPLE_SEMESTER,
          tahun_ajaran: SAMPLE_TAHUN,
          nilai: { juz_yang_diujikan: '30', nilai_akhir: 91 },
          details: [
            {
              nama_materi: 'An-Naba',
              juz: 30,
              skor_hafalan: 25,
              skor_kelancaran: 92,
              skor_mad: 25,
              skor_tajwid: 90,
              skor_makharijul_huruf: 91,
              total_poin: 273
            }
          ]
        }
      ]);
    }
    if (url.includes('/nilai-tahfiz-v2') || url.includes('/nilai-tahfiz')) {
      return json({
        siswa: SAMPLE_SISWA,
        sekolah: SAMPLE_SEKOLAH,
        kelas: SAMPLE_KELAS,
        riwayat: SAMPLE_RIWAYAT,
        semester: SAMPLE_SEMESTER,
        tahun_ajaran: SAMPLE_TAHUN,
        nilai: { juz_yang_diujikan: '30', nilai_akhir: 91 },
        details: [
          {
            nama_materi: 'An-Naba',
            juz: 30,
            skor_hafalan: 25,
            skor_kelancaran: 92,
            skor_mad: 25,
            skor_tajwid: 90,
            skor_makharijul_huruf: 91,
            total_poin: 273
          }
        ]
      });
    }

    if (url.includes('/riwayat-tasmi')) {
      return json({ riwayat: [{ tahap: 1, tahun_ajaran_id: 2, semester_id: 3, nilai_akhir: 90 }] });
    }
    if (url.includes('/nilai-tasmi-v2') || url.includes('/nilai-tasmi')) {
      return json({
        siswa: SAMPLE_SISWA,
        sekolah: SAMPLE_SEKOLAH,
        kelas: SAMPLE_KELAS,
        riwayat: SAMPLE_RIWAYAT,
        semester: SAMPLE_SEMESTER,
        tahun_ajaran: SAMPLE_TAHUN,
        tahap: 1,
        nilai: { tahap: 1, juz_yang_diujikan: '30', nilai_akhir: 90 },
        details: [
          {
            nama_materi: 'An-Naba',
            juz: 30,
            skor_hafalan: 25,
            skor_kelancaran: 90,
            skor_mad: 25,
            skor_tajwid: 90,
            skor_makharijul_huruf: 90,
            total_poin: 270
          }
        ]
      });
    }

    return json({});
  });
}

const RAPOR_TEMPLATES = [
  { url: '/guru/rapor/diniyah/1?sekolah_id=1', extra: null, screenshot: 'form_diniyah.png' },
  { url: '/guru/rapor/diniyah/kelas/10/masal?sekolah_id=1', extra: null },
  { url: '/guru/rapor/keseharian/1?sekolah_id=1', extra: null, forbid: ['KAMAR', 'MUSYRIF'] },
  { url: '/guru/rapor/keseharian/kelas/10/masal?sekolah_id=1', extra: null, forbid: ['KAMAR', 'MUSYRIF'] },
  { url: '/guru/rapor/tahsin/1?sekolah_id=1', extra: ['IQRO DIUJIKAN', 'Jilid 6'], screenshot: 'form_tahsin.png' },
  { url: '/guru/rapor/tahsin/kelas/10/masal?sekolah_id=1', extra: ['IQRO DIUJIKAN', 'Jilid 6'] },
  { url: '/guru/rapor/ujian-tahfiz/1?sekolah_id=1', extra: ['JUZ DIUJIKAN', 'Juz 30'], hasPredicate: true, screenshot: 'form_tahfiz.png' },
  { url: '/guru/rapor/ujian-tahfiz/kelas/10/masal?sekolah_id=1', extra: ['JUZ DIUJIKAN', 'Juz 30'], hasPredicate: true },
  { url: '/guru/rapor/ujian-tahfiz-v2/1?sekolah_id=1', extra: ['JUZ DIUJIKAN', 'Juz 30'], hasPredicate: true },
  { url: '/guru/rapor/ujian-tahfiz-v2/kelas/10/masal?sekolah_id=1', extra: ['JUZ DIUJIKAN', 'Juz 30'], hasPredicate: true },
  { url: '/guru/rapor/kelulusan/1?sekolah_id=1', extra: ['JUZ DIUJIKAN', 'Juz 30'], hasPredicate: true },
  { url: '/guru/rapor/kelulusan-v2/1?sekolah_id=1', extra: ['JUZ DIUJIKAN', 'Juz 30'], hasPredicate: true },
  { url: '/guru/rapor/kelulusan-v2/kelas/10/masal?sekolah_id=1', extra: ['JUZ DIUJIKAN', 'Juz 30'], hasPredicate: true },
  { url: '/guru/rapor/tasmi/1?sekolah_id=1', extra: ["TAHAP TASMI'", 'Tahap 1', 'JUZ DIUJIKAN', 'Juz 30'], hasPredicate: true, screenshot: 'form_tasmi.png' },
  { url: '/guru/rapor/tasmi-v2/1?sekolah_id=1', extra: ["TAHAP TASMI'", 'Tahap 1', 'JUZ DIUJIKAN', 'Juz 30'], hasPredicate: true }
];

test.describe('Standarisasi form biodata rapor (Single & Masal)', () => {
  for (const tpl of RAPOR_TEMPLATES) {
    test(`Form biodata seragam pada ${tpl.url}`, async ({ page }) => {
      await installStandardFormMocks(page);
      await page.setViewportSize({ width: 1280, height: 900 });
      await page.goto(tpl.url, { waitUntil: 'networkidle' });

      const form = page.locator('.student-info').first();
      await form.waitFor({ state: 'visible', timeout: 10000 });

      const labels = await form.locator('.info-label').allInnerTexts();
      const normalized = labels.map((s) => s.trim());
      expect(normalized.slice(0, 5)).toEqual([
        'NAMA SISWA',
        'NIS / NISN',
        'KELAS',
        'SEMESTER',
        'TAHUN AJARAN'
      ]);

      const text = await form.innerText();
      expect(text).toContain('Ahmad Fauzan');
      expect(text).toContain('24001 / 0134567890');
      expect(text).toContain('VII (Tujuh) A');
      expect(text).toContain('Ganjil');
      expect(text).toContain('2026/2027');

      if (tpl.extra) {
        for (const item of tpl.extra) {
          expect(text).toContain(item);
        }
      }
      if (tpl.forbid) {
        for (const bad of tpl.forbid) {
          expect(text).not.toContain(bad);
        }
      }

      if (tpl.hasPredicate) {
        const predBox = form.locator('.predicate-box');
        await expect(predBox).toBeVisible();
        await expect(predBox).toContainText('PREDIKAT');

        // Ensure .info-columns and .predicate-box sit cleanly side-by-side without overlapping or overflow
        const layout = await form.evaluate((el) => {
          const cols = el.querySelector('.info-columns').getBoundingClientRect();
          const pred = el.querySelector('.predicate-box').getBoundingClientRect();
          return {
            colsRight: cols.right,
            predLeft: pred.left,
            overflowX: el.scrollWidth > el.clientWidth + 1
          };
        });
        expect(layout.overflowX).toBe(false);
        expect(layout.colsRight).toBeLessThanOrEqual(layout.predLeft + 1);
      }

      if (tpl.screenshot) {
        await page.locator('.a4-container, .page').first().screenshot({
          path: `/home/muhammad-iqbal/.gemini/antigravity/brain/f1de3f3f-08fb-4c34-80c9-6135ae34d804/scratch/${tpl.screenshot}`
        });
      }
    });
  }
});
