import test from 'node:test';
import assert from 'node:assert/strict';
import {
  angkaTerbilang,
  angkaTerbilangArab,
  buildDynamicRaporTable,
  computeTahfizAverageScore,
  computeTahfizTotalPoin,
  groupDiniyahMapel,
  hasScoredDetailRows,
  isCompleteScoredDetail,
  isScoredTasmiHistoryItem,
  toArabicNumeral
} from './components/rapor/raporUtils.js';

test('buildDynamicRaporTable handles SD 0-5 scale snapshots accurately', () => {
  const details = [
    {
      nama_materi: 'An-Naba',
      status_setor: 'selesai',
      total_poin: 20,
      total_maks_poin: 25,
      nilai_persen: 80,
      skors: [
        { kode_indikator: 'hafalan', nama_indikator: 'Hafalan', skor_min: 0, skor_maks: 5, urutan: 1, skor: 4 },
        { kode_indikator: 'kelancaran', nama_indikator: 'Kelancaran', skor_min: 0, skor_maks: 5, urutan: 2, skor: 4 },
        { kode_indikator: 'mad', nama_indikator: 'Mad', skor_min: 0, skor_maks: 5, urutan: 3, skor: 4 },
        { kode_indikator: 'tajwid', nama_indikator: 'Tajwid', skor_min: 0, skor_maks: 5, urutan: 4, skor: 4 },
        { kode_indikator: 'makharijul_huruf', nama_indikator: 'Makharijul Huruf', skor_min: 0, skor_maks: 5, urutan: 5, skor: 4 }
      ]
    }
  ];
  const activeIndikators = [
    { kode: 'hafalan', nama: 'Hafalan', skor_min: 0, skor_maks: 5, urutan: 1, aktif: true },
    { kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 5, urutan: 2, aktif: true },
    { kode: 'mad', nama: 'Mad', skor_min: 0, skor_maks: 5, urutan: 3, aktif: true },
    { kode: 'tajwid', nama: 'Tajwid', skor_min: 0, skor_maks: 5, urutan: 4, aktif: true },
    { kode: 'makharijul_huruf', nama: 'Makharijul Huruf', skor_min: 0, skor_maks: 5, urutan: 5, aktif: true }
  ];

  const tbl = buildDynamicRaporTable(details, activeIndikators, { nilai_akhir: 80 });
  assert.equal(tbl.columns.length, 5);
  assert.equal(tbl.rows.length, 1);
  assert.equal(tbl.totalPoin, 20);
  assert.equal(tbl.maxPoin, 25);
  assert.equal(tbl.hasMixedBuckets, false);
  assert.equal(tbl.hasScoredData, true);
  assert.equal(tbl.averageScore, 80);
});

test('buildDynamicRaporTable handles custom SMA 40/30/30 weights and mixed-bucket mid-semester edits', () => {
  // Surah 1 dinilai sebelum perubahan bobot (300 poin: 100/100/100)
  // Surah 2 dinilai sesudah admin ubah bobot SMA menjadi 40/30/30 (100 poin) + indikator baru 'adab' (20 poin) -> 120 poin
  const details = [
    {
      nama_materi: 'Al-Mulk',
      status_setor: 'selesai',
      total_poin: 240, // 80%
      total_maks_poin: 300,
      nilai_persen: 80,
      skors: [
        { kode_indikator: 'kelancaran', nama_indikator: 'Kelancaran', skor_min: 0, skor_maks: 100, urutan: 1, skor: 90 },
        { kode_indikator: 'tajwid', nama_indikator: 'Tajwid', skor_min: 0, skor_maks: 100, urutan: 2, skor: 75 },
        { kode_indikator: 'makharijul_huruf', nama_indikator: 'Makharijul Huruf', skor_min: 0, skor_maks: 100, urutan: 3, skor: 75 }
      ]
    },
    {
      nama_materi: 'Al-Qalam',
      status_setor: 'selesai',
      total_poin: 90, // 90/100 = 90%
      total_maks_poin: 100,
      nilai_persen: 90,
      skors: [
        { kode_indikator: 'kelancaran', nama_indikator: 'Kelancaran', skor_min: 0, skor_maks: 40, urutan: 1, skor: 36 },
        { kode_indikator: 'tajwid', nama_indikator: 'Tajwid', skor_min: 0, skor_maks: 30, urutan: 2, skor: 27 },
        { kode_indikator: 'makharijul_huruf', nama_indikator: 'Makharijul Huruf', skor_min: 0, skor_maks: 30, urutan: 3, skor: 27 }
      ]
    }
  ];
  const activeIndikators = [
    { kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 40, urutan: 1, aktif: true },
    { kode: 'tajwid', nama: 'Tajwid', skor_min: 0, skor_maks: 30, urutan: 2, aktif: true },
    { kode: 'makharijul_huruf', nama: 'Makharijul Huruf', skor_min: 0, skor_maks: 30, urutan: 3, aktif: true }
  ];

  const tbl = buildDynamicRaporTable(details, activeIndikators, null);
  assert.equal(tbl.hasMixedBuckets, true);
  assert.equal(tbl.totalPoin, 330);
  assert.equal(tbl.maxPoin, 400);
  // 0-100 normalized per bucket: (80 + 90) / 2 = 85
  assert.equal(tbl.averageScore, 85);
});

test('buildDynamicRaporTable preserves deleted historical indicator columns alongside active indicators', () => {
  const details = [
    {
      nama_materi: 'Al-Jin',
      status_setor: 'selesai',
      total_poin: 16,
      total_maks_poin: 20,
      nilai_persen: 80,
      skors: [
        { kode_indikator: 'kelancaran', nama_indikator: 'Kelancaran', skor_min: 0, skor_maks: 10, urutan: 1, skor: 8 },
        { kode_indikator: 'iramaku', nama_indikator: 'Irama Lama', skor_min: 0, skor_maks: 10, urutan: 2, skor: 8 }
      ]
    },
    {
      nama_materi: 'Al-Muzzammil',
      status_setor: 'selesai',
      total_poin: 9,
      total_maks_poin: 10,
      nilai_persen: 90,
      skors: [
        { kode_indikator: 'kelancaran', nama_indikator: 'Kelancaran', skor_min: 0, skor_maks: 10, urutan: 1, skor: 9 }
      ]
    }
  ];
  const activeIndikators = [
    { kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 10, urutan: 1, aktif: true }
  ];

  const tbl = buildDynamicRaporTable(details, activeIndikators, null);
  assert.deepEqual(
    tbl.columns.map((c) => c.kode),
    ['kelancaran', 'iramaku']
  );
  // Surah 2 did not have 'iramaku' at grading time, so displays '—' rather than 0
  assert.equal(tbl.rows[1].cells[1].displayVal, '—');
  assert.equal(tbl.averageScore, 85);
});

test('detail scoring helpers distinguish draft, zeroed, and completed snapshot rows', () => {
  assert.equal(
    isCompleteScoredDetail({
      status_setor: 'selesai',
      skors: [{ kode_indikator: 'kelancaran', skor: 0 }]
    }),
    true
  );
  assert.equal(
    isCompleteScoredDetail({
      status_setor: 'draft',
      skors: [{ kode_indikator: 'kelancaran', skor: 80 }]
    }),
    false
  );
  assert.equal(
    hasScoredDetailRows(null, [
      {
        status_setor: 'selesai',
        total_poin: 50,
        skors: [{ kode_indikator: 'kelancaran', skor: 50 }]
      }
    ]),
    true
  );
  assert.equal(computeTahfizTotalPoin({ total_poin: 120 }, []), 120);
  assert.equal(computeTahfizAverageScore({ nilai_akhir: 91.5 }, []), 91.5);
  assert.equal(
    isScoredTasmiHistoryItem({
      jumlah_materi: 1,
      nilai_akhir: 0,
      details: [{ status_setor: 'selesai', skors: [{ kode_indikator: 'kelancaran', skor: 0 }] }]
    }),
    true
  );
  assert.equal(isScoredTasmiHistoryItem({ jumlah_materi: 0, nilai_akhir: 0, details: [] }), false);
});

test('Diniyah rapor helpers format score 100 and boundary numbers into Indonesian and Arabic words', () => {
  assert.equal(angkaTerbilang(0), 'Nol');
  assert.equal(angkaTerbilang(0.2), 'Nol');
  assert.equal(angkaTerbilang(5), 'Lima');
  assert.equal(angkaTerbilang(11), 'Sebelas');
  assert.equal(angkaTerbilang(90), 'Sembilan Puluh');
  assert.equal(angkaTerbilang(95), 'Sembilan Puluh Lima');
  assert.equal(angkaTerbilang(99.6), 'Seratus');
  assert.equal(angkaTerbilang(100), 'Seratus');
  assert.equal(angkaTerbilang(105), 'Seratus Lima');

  assert.equal(angkaTerbilangArab(0), 'صفر');
  assert.equal(angkaTerbilangArab(11), 'إحدى عشرة');
  assert.equal(angkaTerbilangArab(95), 'خمس وتسعون');
  assert.equal(angkaTerbilangArab(100), 'مائة');

  assert.equal(toArabicNumeral(1), '١');
  assert.equal(toArabicNumeral(100), '١٠٠');

  const grouped = groupDiniyahMapel([
    { mapel: { nama_mapel: 'Fikih', kategori: 'tes_tulis' }, nilai: { nilai_rapor: 100 } },
    { mapel: { nama_mapel: 'Muhadatsah', kategori: 'tes_lisan' }, nilai: { nilai_rapor: 95 } }
  ]);
  assert.equal(grouped.tes_tulis.length, 1);
  assert.equal(grouped.tes_lisan.length, 1);
});
