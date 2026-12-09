import { test, expect } from '@playwright/test';

// Crisp visible horizontal & square SVG data-URL signatures so both DOM geometry & screenshots show ink strokes clearly
const SAMPLE_WIDE_PNG =
  'data:image/svg+xml;utf8,' +
  encodeURIComponent(
    '<svg xmlns="http://www.w3.org/2000/svg" width="240" height="60" viewBox="0 0 240 60"><path d="M12 42 C45 10, 80 50, 120 28 C155 8, 190 48, 228 20" stroke="#111" stroke-width="3.5" fill="none" stroke-linecap="round"/></svg>'
  );

const SAMPLE_SQUARE_PNG =
  'data:image/svg+xml;utf8,' +
  encodeURIComponent(
    '<svg xmlns="http://www.w3.org/2000/svg" width="80" height="80" viewBox="0 0 80 80"><path d="M12 58 C25 18, 45 64, 68 22 M20 45 L62 45" stroke="#1e293b" stroke-width="3.5" fill="none" stroke-linecap="round"/></svg>'
  );

const LONG_KOTA = 'Kota Palangka Raya Kalimantan Tengah';
const LONG_TANGGAL = 'Senin, 25 November 2026 Masehi';
const LONG_NAME_A = "Ust. Dr. Muhammad Abdurrahman Al-Farisy, Lc., M.Pd.I.";
const LONG_NAME_B = "Dr. H. Ahmad Hidayatullah Al-Banjari, S.Pd.I., M.Pd.";

async function installRaporApiMocks(page) {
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
      return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad', email: 'guru@siakad.com' });
    }

    if (url.includes('/kelas/') && url.includes('/catatan-rapor')) {
      return json({ catatan: [] });
    }
    if (url.includes('/catatan-rapor')) {
      return json({ catatan: 'Tingkatkan terus hafalan dan adabnya.' });
    }

    if (url.includes('/rapor-diniyah-masal')) {
      return json([
        {
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456', jenis_kelamin: 'L' },
          sekolah: { id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', kepala_sekolah: 'M. HUSAINI, S.Pd.I.' },
          kelas: { id: 1, nama_kelas: 'VIII A', tingkat: '8' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          nilai_mapel: [
            {
              mapel: { nama_mapel: 'Aqidah', nama_arab: 'العقيدة', kategori: 'tes_tulis' },
              rata_uh: 90,
              na_pts: 88,
              pas: 92,
              nilai_rapor: 90
            }
          ],
          absensi: { sakit: 0, izin: 1, alpha: 0 },
          catatan: '-'
        }
      ]);
    }
    if (url.includes('/rapor-diniyah')) {
      return json({
        siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456', jenis_kelamin: 'L' },
        sekolah: { id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', kepala_sekolah: 'M. HUSAINI, S.Pd.I.' },
        kelas: { id: 1, nama_kelas: 'VIII A', tingkat: '8' },
        semester: { id: 3, tipe_semester: 'Ganjil' },
        tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
        nilai_mapel: [
          {
            mapel: { nama_mapel: 'Aqidah', nama_arab: 'العقيدة', kategori: 'tes_tulis' },
            rata_uh: 90,
            na_pts: 88,
            pas: 92,
            nilai_rapor: 90
          }
        ],
        absensi: { sakit: 0, izin: 1, alpha: 0 }
      });
    }

    if (url.includes('/api/guru/keseharian/rapor-masal') || url.includes('/keseharian-masal')) {
      return json([
        {
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456', jenis_kelamin: 'L' },
          sekolah: { id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI' },
          kelas: { id: 1, nama_kelas: 'VIII', tingkat: 'SMP' },
          riwayat: { id: 1, kelas_id: 1, rombel: 'A' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          indikators: [{ id: 1, nama: 'Kedisiplinan Shalat' }],
          rekaps: [{ indikator_id: 1, poin_akhir: 95 }],
          pelanggaran: [{ tanggal: '2026-10-05', pelanggaran: 'Terlambat', poin: 5 }],
          iqob: [{ nama_iqob: 'Membersihkan masjid', poin: 5 }],
          absensi: { sakit: 0, izin: 0, alpha: 0 },
          catatan: 'Baik'
        }
      ]);
    }
    if (url.includes('/api/guru/keseharian/rapor/')) {
      return json({
        data: {
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456', jenis_kelamin: 'L' },
          sekolah: { id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI' },
          kelas: { id: 1, nama_kelas: 'VIII', tingkat: 'SMP' },
          riwayat: { id: 1, kelas_id: 1, rombel: 'A' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          indikators: [{ id: 1, nama: 'Kedisiplinan Shalat' }],
          rekaps: [{ indikator_id: 1, poin_akhir: 95 }],
          pelanggaran: [{ tanggal: '2026-10-05', pelanggaran: 'Terlambat', poin: 5 }],
          iqob: [{ nama_iqob: 'Membersihkan masjid', poin: 5 }],
          absensi: { sakit: 0, izin: 0, alpha: 0 },
          catatan: 'Baik'
        }
      });
    }

    if (url.includes('/tahsin-v2-masal') || url.includes('/tahsin-masal')) {
      return json([
        {
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456' },
          sekolah: { id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', kepala_sekolah: 'M. HUSAINI, S.Pd.I.' },
          kelas: { id: 1, nama_kelas: 'VIII A' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          nilai: { id: 1, jilid: 4, nilai_akhir: 88 },
          details: [{ id: 1, kode: 'T1', nilai: 88 }],
          indikator_list: [{ id: 1, kode: 'T1', indikator: 'Makhraj', jilid: 4, urutan: 1 }],
          jilid_list: []
        }
      ]);
    }
    if (url.includes('/nilai-tahsin-v2') || url.includes('/nilai-tahsin')) {
      return json({
        siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456' },
        sekolah: { id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', kepala_sekolah: 'M. HUSAINI, S.Pd.I.' },
        kelas: { id: 1, nama_kelas: 'VIII A' },
        semester: { id: 3, tipe_semester: 'Ganjil' },
        tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
        nilai: { id: 1, jilid: 4, nilai_akhir: 88 },
        details: [{ id: 1, kode: 'T1', nilai: 88 }],
        indikator_list: [{ id: 1, kode: 'T1', indikator: 'Makhraj', jilid: 4, urutan: 1 }],
        jilid_list: []
      });
    }

    if (url.includes('/tahfiz-v2-masal') || url.includes('/tahfiz-masal')) {
      return json([
        {
          siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456', jenis_kelamin: 'L' },
          kelas: { id: 1, nama_kelas: 'VIII A' },
          semester: { id: 3, tipe_semester: 'Ganjil' },
          tahun_ajaran: { id: 2, nama_tahun: '2026/2027' },
          nilai: { id: 1, nilai_akhir: 92, catatan: 'Baik sekali' },
          details: [{ id: 1, materi_id: 1, skor_kelancaran: 23, skor_tajwid: 23, skor_fashahah: 23, skor_makharijul_huruf: 23, total_poin: 92 }]
        }
      ]);
    }

    if (url.includes('/konfigurasi-nilai-tahfiz')) {
      return json({
        kriteria_penilaian: [
          { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa' },
          { min: 80, max: 89, arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik' },
          { min: 70, max: 79, arab: 'جَيِّد', indo: 'Baik' },
          { min: 60, max: 69, arab: 'مَقْبُول', indo: 'Cukup' },
          { min: 0, max: 59, arab: 'رَاسِب', indo: 'Mengulang' }
        ],
        pembagi: 1
      });
    }
    if (url.includes('/materi-tahfiz')) {
      return json([{ id: 1, nama_materi: 'An-Naba', jilid: '30', urutan: 1 }]);
    }
    if (url.includes('/api/guru/sekolah/1')) {
      return json({ id: 1, nama_sekolah: 'SMP ISLAM IMAM NAWAWI', kepala_sekolah: 'M. HUSAINI, S.Pd.I.' });
    }
    if (url.includes('/nilai-tahfiz') || url.includes('/nilai-tasmi')) {
      return json({
        siswa: { id: 1, nama_lengkap: 'Ahmad Fauzan', nisn: '123456' },
        kelas: { id: 1, nama_kelas: 'VIII A' },
        nilai: { id: 1, nilai_akhir: 92, catatan: 'Mumtaz' },
        details: [{ id: 1, materi_id: 1, skor_kelancaran: 23, skor_tajwid: 23, skor_fashahah: 23, skor_makharijul_huruf: 23, total_poin: 92 }]
      });
    }
    if (url.includes('/api/guru/tahun-ajaran')) {
      return json([{ id: 2, nama_tahun: '2026/2027', status_aktif: true }]);
    }
    if (url.includes('/api/guru/semester')) {
      return json([{ id: 3, tipe_semester: 'Ganjil', status_aktif: true }]);
    }
    return json({});
  });
}

async function fillSignatureInputs(page) {
  const fillByLabel = async (pattern, value) => {
    const input = page.locator('.no-print label').filter({ hasText: pattern }).locator('input[type="text"]').first();
    if ((await input.count()) > 0 && (await input.isVisible())) {
      await input.fill(value);
    }
  };

  await fillByLabel(/Kota/i, LONG_KOTA);
  await fillByLabel(/Tanggal/i, LONG_TANGGAL);
  await fillByLabel(/Koordinator|Kepala Asrama|Guru Penguji|Guru Pembimbing/i, LONG_NAME_A);
  await fillByLabel(/Kepala Sekolah|Musyrif|Orang Tua/i, LONG_NAME_B);
}

async function measureSignatureGeometry(page, containerSelector) {
  return page.evaluate((selector) => {
    const sig = document.querySelector(`${selector} .rapor-sig`);
    if (!sig) throw new Error(`Missing .rapor-sig inside ${selector}`);

    const container = document.querySelector(selector);
    const dateCells = sig.querySelectorAll('.sig-row-date .sig-cell');
    const titleCells = sig.querySelectorAll('.sig-row-title .sig-cell');
    const spaceCells = sig.querySelectorAll('.sig-row-space .sig-cell');
    const nameCells = sig.querySelectorAll('.sig-row-name .sig-cell');

    const titleEls = sig.querySelectorAll('.sig-row-title .sig-title');
    const dateEls = sig.querySelectorAll('.sig-row-date .sig-text');
    const imgs = [
      spaceCells[0]?.querySelector('img') ?? null,
      spaceCells[1]?.querySelector('img') ?? null
    ];
    const nameEls = sig.querySelectorAll('.sig-row-name .sig-name, .sig-row-name .signature-line');

    const lineCountOf = (el) => {
      if (!el || !el.firstChild) return 0;
      const range = document.createRange();
      range.selectNodeContents(el);
      const rects = Array.from(range.getClientRects()).filter((r) => r.width > 0 && r.height > 0);
      const tops = new Set(rects.map((r) => Math.round(r.top)));
      return tops.size;
    };

    const noteBox = container.querySelector('.note-box');
    const noteHeader = noteBox ? noteBox.querySelector('.kriteria-header') : null;
    const noteTableRows = noteBox ? noteBox.querySelectorAll('.note-table tbody tr').length : 0;
    const noteTableCells = noteBox ? noteBox.querySelectorAll('.note-table tbody td').length : 0;
    const signaturesWrap = container.querySelector('.signatures');

    // Verify all main data tables & catatan-box retain full borders & no duplicate city string
    const tableBorderMissing = [];
    for (const tbl of container.querySelectorAll('.rapor-table, #kelulusan-table, #tahfiz-table')) {
      const th = tbl.querySelector('th');
      const lastTd = tbl.querySelector('tbody tr:last-child td:last-child');
      const firstTd = tbl.querySelector('tbody tr:first-child td:first-child');
      if (th) {
        const st = getComputedStyle(th);
        const tb = parseFloat(st.borderTopWidth) || parseFloat(getComputedStyle(tbl).borderTopWidth) || 0;
        const lb = parseFloat(st.borderLeftWidth) || parseFloat(getComputedStyle(tbl).borderLeftWidth) || 0;
        if (tb <= 0 || lb <= 0) tableBorderMissing.push(`header(top=${tb},left=${lb})`);
      }
      if (lastTd && parseFloat(getComputedStyle(lastTd).borderBottomWidth) <= 0) {
        tableBorderMissing.push('lastTd-bottom');
      }
      if (firstTd) {
        const st = getComputedStyle(firstTd);
        const lb = parseFloat(st.borderLeftWidth) || parseFloat(getComputedStyle(tbl).borderLeftWidth) || 0;
        if (lb <= 0) tableBorderMissing.push('firstTd-left');
      }
    }
    const catatanEl = container.querySelector('.catatan-box');
    const catatanHasBorder = catatanEl
      ? ['borderTopWidth', 'borderRightWidth', 'borderBottomWidth', 'borderLeftWidth'].every(
          (k) => parseFloat(getComputedStyle(catatanEl)[k]) > 0
        )
      : true;
    const rightDateText = dateEls[1]?.textContent?.trim() || '';

    const rectOf = (el) => {
      if (!el) return null;
      const r = el.getBoundingClientRect();
      return {
        left: r.left,
        right: r.right,
        top: r.top,
        bottom: r.bottom,
        width: r.width,
        height: r.height,
        centerX: r.left + r.width / 2,
        centerY: r.top + r.height / 2
      };
    };

    return {
      container: rectOf(container),
      sig: rectOf(sig),
      noteBox: rectOf(noteBox),
      noteHeaderColSpan: noteHeader ? Number(noteHeader.getAttribute('colspan')) : 0,
      noteHeaderAlign: noteHeader ? getComputedStyle(noteHeader).textAlign : '',
      noteTableRows,
      noteTableCells,
      tableBorderMissing,
      catatanHasBorder,
      rightDateText,
      signaturesWrap: rectOf(signaturesWrap),
      dateCells: [rectOf(dateCells[0]), rectOf(dateCells[1])],
      dateEls: [rectOf(dateEls[0]), rectOf(dateEls[1])],
      dateLines: [lineCountOf(dateEls[0]), lineCountOf(dateEls[1])],
      titleCells: [rectOf(titleCells[0]), rectOf(titleCells[1])],
      titleEls: [rectOf(titleEls[0]), rectOf(titleEls[1])],
      spaceCells: [rectOf(spaceCells[0]), rectOf(spaceCells[1])],
      imgs: [rectOf(imgs[0]), rectOf(imgs[1])],
      nameCells: [rectOf(nameCells[0]), rectOf(nameCells[1])],
      nameEls: [rectOf(nameEls[0]), rectOf(nameEls[1])],
      nameLines: [lineCountOf(nameEls[0]), lineCountOf(nameEls[1])]
    };
  }, containerSelector);
}

function assertSignatureAlignment(g, { variant }) {
  for (const rowCells of [g.dateCells, g.titleCells, g.spaceCells, g.nameCells]) {
    const [left, right] = rowCells;
    expect(Math.abs(left.width - right.width)).toBeLessThanOrEqual(1);
    expect(left.right).toBeLessThanOrEqual(right.left + 1);
    expect(left.left).toBeGreaterThanOrEqual(g.sig.left - 1);
    expect(right.right).toBeLessThanOrEqual(g.sig.right + 1);
  }

  expect(g.sig.left).toBeGreaterThanOrEqual(g.container.left - 1);
  expect(g.sig.right).toBeLessThanOrEqual(g.container.right + 1);

  // 3. Footer variant stacks unified Excel-style horizontal kriteria table cleanly above full-width signatures
  if (variant === 'footer' && g.noteBox && g.signaturesWrap) {
    expect(g.noteBox.bottom).toBeLessThanOrEqual(g.signaturesWrap.top + 1);
    expect(Math.abs(g.noteBox.width - g.signaturesWrap.width)).toBeLessThanOrEqual(2);
    expect(g.noteBox.right).toBeLessThanOrEqual(g.container.right + 1);
    expect(g.noteHeaderColSpan).toBe(10);
    expect(g.noteHeaderAlign).toBe('left');
    expect(g.noteTableRows).toBe(1);
    expect(g.noteTableCells).toBe(10);
  }

  expect(Math.abs(g.titleEls[0].bottom - g.titleEls[1].bottom)).toBeLessThanOrEqual(2);
  expect(Math.abs(g.titleEls[0].centerX - g.titleCells[0].centerX)).toBeLessThanOrEqual(1.5);
  expect(Math.abs(g.titleEls[1].centerX - g.titleCells[1].centerX)).toBeLessThanOrEqual(1.5);

  expect(Math.abs(g.spaceCells[0].top - g.spaceCells[1].top)).toBeLessThanOrEqual(1);
  expect(Math.abs(g.spaceCells[0].bottom - g.spaceCells[1].bottom)).toBeLessThanOrEqual(1);

  for (let i = 0; i < 2; i++) {
    if (g.imgs[i]) {
      expect(Math.abs(g.imgs[i].centerX - g.spaceCells[i].centerX)).toBeLessThanOrEqual(2);
      expect(Math.abs(g.imgs[i].centerY - g.spaceCells[i].centerY)).toBeLessThanOrEqual(2);
    }
  }

  // 8. Date & signatory names must NOT wrap and stay centered around their 50% column midpoint
  expect(g.dateLines[0]).toBeLessThanOrEqual(1);
  expect(g.dateLines[1]).toBeLessThanOrEqual(1);
  expect(Math.abs(g.dateEls[1].centerX - g.dateCells[1].centerX)).toBeLessThanOrEqual(1.5);

  for (let i = 0; i < 2; i++) {
    expect(g.nameLines[i]).toBeLessThanOrEqual(1);
    expect(Math.abs(g.nameEls[i].centerX - g.nameCells[i].centerX)).toBeLessThanOrEqual(1.5);
  }
  expect(g.nameEls[0].right).toBeLessThanOrEqual(g.nameEls[1].left + 1);

  // 9. Vertical name alignment: left and right baseline & bottom align cleanly without wrapping
  if (variant === 'footer') {
    expect(Math.abs(g.nameEls[0].bottom - g.nameEls[1].bottom)).toBeLessThanOrEqual(1.5);
  } else {
    expect(Math.abs(g.nameEls[0].top - g.nameEls[1].top)).toBeLessThanOrEqual(1.5);
  }

  // 10. Tables retain top/left/bottom/right grid lines, catatan box is bordered, and date never duplicates kota
  expect(g.tableBorderMissing).toEqual([]);
  expect(g.catatanHasBorder).toBe(true);
  expect(g.rightDateText).not.toMatch(/Palangka Raya,\s*Palangka Raya/i);
}

test.describe('Rapor Signature Alignment & Centering', () => {
  test.beforeEach(async ({ page }) => {
    await installRaporApiMocks(page);
    await page.addInitScript(
      ({ widePng, sqPng }) => {
        localStorage.setItem('siakad_role', 'guru');
        localStorage.setItem('ttdKepala_global', widePng);
        localStorage.setItem('ttdMusyrif_global', sqPng);
        localStorage.setItem('ttdPenguji_tahsin_global', sqPng);
        localStorage.setItem('ttdKepalaSize_global', '140');
        localStorage.setItem('ttdMusyrifSize_global', '160');
        localStorage.setItem('ttdPengujiSize_tahsin_global', '150');
      },
      { widePng: SAMPLE_WIDE_PNG, sqPng: SAMPLE_SQUARE_PNG }
    );
  });

  const cases = [
    { name: 'Diniyah', url: '/guru/rapor/diniyah/1?sekolah_id=1', container: '.a4-container', variant: 'full' },
    { name: 'Diniyah Masal', url: '/guru/rapor/diniyah/kelas/1/masal?sekolah_id=1', container: '.a4-container', variant: 'full' },
    { name: 'Keseharian', url: '/guru/rapor/keseharian/1?sekolah_id=1', container: '.a4-container', variant: 'full' },
    { name: 'Keseharian Masal', url: '/guru/rapor/keseharian/kelas/1/masal?sekolah_id=1', container: '.a4-container', variant: 'full' },
    { name: 'Tahsin', url: '/guru/rapor/tahsin/1?sekolah_id=1', container: '.a4-container', variant: 'full' },
    { name: 'Tahsin Masal', url: '/guru/rapor/tahsin/kelas/1/masal?sekolah_id=1', container: '.a4-container', variant: 'full' },
    { name: 'Kelulusan', url: '/guru/rapor/kelulusan/1?sekolah_id=1', container: '.page', variant: 'footer' },
    { name: 'Kelulusan V2', url: '/guru/rapor/kelulusan-v2/1?sekolah_id=1', container: '.page', variant: 'footer' },
    { name: 'Kelulusan V2 Masal', url: '/guru/rapor/kelulusan-v2/kelas/1/masal?sekolah_id=1', container: '.page', variant: 'footer' },
    { name: 'Tasmi', url: '/guru/rapor/tasmi/1?sekolah_id=1', container: '.page', variant: 'footer' },
    { name: 'Tasmi V2', url: '/guru/rapor/tasmi-v2/1?sekolah_id=1', container: '.page', variant: 'footer' },
    { name: 'Ujian Tahfiz', url: '/guru/rapor/ujian-tahfiz/1?sekolah_id=1', container: '.page', variant: 'footer' },
    { name: 'Ujian Tahfiz Masal', url: '/guru/rapor/ujian-tahfiz/kelas/1/masal?sekolah_id=1', container: '.page', variant: 'footer' },
    { name: 'Ujian Tahfiz V2', url: '/guru/rapor/ujian-tahfiz-v2/1?sekolah_id=1', container: '.page', variant: 'footer' },
    { name: 'Ujian Tahfiz V2 Masal', url: '/guru/rapor/ujian-tahfiz-v2/kelas/1/masal?sekolah_id=1', container: '.page', variant: 'footer' }
  ];

  for (const c of cases) {
    test(`${c.name} tetap sejajar & simetris untuk tanggal/nama panjang serta mode print`, async ({ page }) => {
      await page.setViewportSize({ width: 1280, height: 900 });
      await page.goto(c.url, { waitUntil: 'networkidle' });
      await page.locator(`${c.container} .rapor-sig`).first().waitFor({ state: 'visible', timeout: 10000 });

      const settingLabels = page.locator('.settings-box.no-print label');
      const labelCount = await settingLabels.count();
      for (let i = 0; i < labelCount; i++) {
        const lbl = settingLabels.nth(i);
        const textInput = lbl.locator('input[type="text"]');
        if ((await textInput.count()) === 0) continue;
        const labelText = await lbl.innerText();
        if (/Keterangan Evaluasi|Sub-Judul/i.test(labelText)) {
          await expect(textInput.first()).not.toHaveValue('');
        } else {
          await expect(textInput.first()).toHaveValue('');
        }
      }

      const initial = await measureSignatureGeometry(page, c.container);
      assertSignatureAlignment(initial, { variant: c.variant });

      await fillSignatureInputs(page);
      const longScreen = await measureSignatureGeometry(page, c.container);
      assertSignatureAlignment(longScreen, { variant: c.variant });

      if (['Diniyah', 'Keseharian', 'Tahsin', 'Kelulusan', 'Tasmi V2'].includes(c.name)) {
        const slug = c.name.toLowerCase().replace(/\s+/g, '_');
        await page
          .locator(`${c.container} ${c.variant === 'footer' ? '.report-footer' : '.rapor-sig'}`)
          .first()
          .screenshot({
            path: `/home/muhammad-iqbal/.gemini/antigravity/brain/f1de3f3f-08fb-4c34-80c9-6135ae34d804/scratch/${slug}_sig_long.png`
          });
      }

      await page.emulateMedia({ media: 'print' });
      const longPrint = await measureSignatureGeometry(page, c.container);
      assertSignatureAlignment(longPrint, { variant: c.variant });
    });
  }

  test('Kelulusan tetap sejajar meski TTD image kosong vs terupload', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.removeItem('ttdMusyrif_global');
      localStorage.removeItem('ttdKepala_global');
    });
    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto('/guru/rapor/kelulusan/1?sekolah_id=1', { waitUntil: 'networkidle' });
    await page.locator('.page .rapor-sig').first().waitFor({ state: 'visible', timeout: 10000 });

    const gEmpty = await measureSignatureGeometry(page, '.page');
    assertSignatureAlignment(gEmpty, { variant: 'footer' });
  });

  for (const kUrl of [
    '/guru/rapor/keseharian/1?sekolah_id=1',
    '/guru/rapor/keseharian/kelas/1/masal?sekolah_id=1'
  ]) {
    test(`Rapor Keseharian header menampilkan kelas dan menyembunyikan kamar/musyrif: ${kUrl}`, async ({ page }) => {
      await page.setViewportSize({ width: 1280, height: 900 });
      await page.goto(kUrl, { waitUntil: 'networkidle' });
      const info = page.locator('.a4-container .student-info').first();
      await info.waitFor({ state: 'visible', timeout: 10000 });
      const text = await info.innerText();
      expect(text).toContain('NAMA SISWA');
      expect(text).toContain('Ahmad Fauzan');
      expect(text).toContain('KELAS');
      expect(text).toContain('VIII A');
      expect(text).not.toContain('KAMAR');
      expect(text).not.toContain('MUSYRIF');
    });
  }

  for (const tUrl of [
    '/guru/rapor/tahsin/1?sekolah_id=1',
    '/guru/rapor/tahsin/kelas/1/masal?sekolah_id=1'
  ]) {
    test(`Rapor Tahsin menampilkan NILAI RATA-RATA tanpa PREDIKAT dan catatan kosong menampilkan '-': ${tUrl}`, async ({ page }) => {
      await page.route('http://localhost:8080/api/**/catatan-rapor*', async (route) => {
        const url = route.request().url();
        const body = url.includes('/kelas/') ? { catatan: [] } : { catatan: '' };
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify(body)
        });
      });

      await page.setViewportSize({ width: 1280, height: 900 });
      await page.goto(tUrl, { waitUntil: 'networkidle' });

      const table = page.locator('.a4-container .rapor-table').first();
      await table.waitFor({ state: 'visible', timeout: 10000 });
      const tableText = await table.innerText();
      expect(tableText).toContain('TOTAL POIN');
      expect(tableText).toContain('NILAI RATA-RATA');
      expect(tableText).toContain('88');
      expect(tableText).not.toContain('PREDIKAT');
      expect(tableText).not.toContain('NILAI AKHIR');

      const catatanBox = page.locator('.a4-container .catatan-box p').first();
      await expect(catatanBox).toHaveText('-');
    });
  }
});
