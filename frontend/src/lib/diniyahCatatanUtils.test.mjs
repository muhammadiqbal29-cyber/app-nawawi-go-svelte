import test from 'node:test';
import assert from 'node:assert/strict';
import {
  generateDiniyahCatatanForStudent,
  resolveDiniyahKriteriaItem,
  resolveDiniyahPredicateCandidates,
  summarizeSiswaDiniyahScores
} from './components/rapor/diniyahCatatanUtils.js';

const DEFAULT_DINIYAH_KRITERIA = [
  { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa' },
  { min: 80, max: 89, arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik' },
  { min: 70, max: 79, arab: 'جَيِّد', indo: 'Baik' },
  { min: 60, max: 69, arab: 'مَقْبُول', indo: 'Cukup' },
  { min: 0, max: 59, arab: 'رَاسِب', indo: 'Mengulang' }
];

const SEEDED_BANK_DINIYAH = [
  {
    id: 1,
    predikat: 'Mumtaz',
    teks_catatan: 'Ananda Mumtaz. Unggul di [MAPEL_TERTINGGI], murajaah [MAPEL_TERENDAH].'
  },
  {
    id: 2,
    predikat: 'Jayyid Jiddan',
    teks_catatan: 'Ananda Jayyid Jiddan. Unggul di [MAPEL_TERTINGGI], tingkatkan [MAPEL_TERENDAH].'
  },
  {
    id: 3,
    predikat: 'Jayyid',
    teks_catatan: 'Ananda Jayyid. Kuat di [MAPEL_TERTINGGI], perbaiki [MAPEL_TERENDAH].'
  },
  {
    id: 4,
    predikat: 'Maqbul',
    teks_catatan: 'Ananda Maqbul. Cukup di [MAPEL_TERTINGGI], giatkan [MAPEL_TERENDAH].'
  },
  {
    id: 5,
    predikat: "Dha'if",
    teks_catatan: "Ananda Dha'if. Terbaik [MAPEL_TERTINGGI], fokus ekstra [MAPEL_TERENDAH]."
  }
];

test('Diniyah catatan matches seeded Arab-Latin bank rules even with default Indonesian criteria', () => {
  const tiers = [
    { nilai: [94, 90], expected: 'Mumtaz', highest: 'Fikih', lowest: 'Akhlaq' },
    { nilai: [86, 82], expected: 'Jayyid Jiddan', highest: 'Fikih', lowest: 'Akhlaq' },
    { nilai: [76, 72], expected: 'Jayyid', highest: 'Fikih', lowest: 'Akhlaq' },
    { nilai: [66, 62], expected: 'Maqbul', highest: 'Fikih', lowest: 'Akhlaq' },
    { nilai: [56, 52], expected: "Dha'if", highest: 'Fikih', lowest: 'Akhlaq' }
  ];

  for (const tier of tiers) {
    const summary = summarizeSiswaDiniyahScores(
      {
        siswa: { id: 1, nama_lengkap: 'Santri Uji', nisn: '1001' },
        mapel_nilai: [
          { mapel: { nama_mapel: 'Fikih' }, nilai: { nilai_rapor: tier.nilai[0] } },
          { mapel: { nama_mapel: 'Akhlaq' }, nilai: { nilai_rapor: tier.nilai[1] } }
        ]
      },
      DEFAULT_DINIYAH_KRITERIA
    );

    assert.equal(summary.hasNilai, true);
    assert.equal(summary.predikat, tier.expected);

    const res = generateDiniyahCatatanForStudent(summary, SEEDED_BANK_DINIYAH, {
      kriteriaPenilaian: DEFAULT_DINIYAH_KRITERIA,
      pickRandom: () => 0
    });
    assert.equal(res.updated, true);
    assert.ok(res.catatan.includes(tier.expected), `expected bank template for ${tier.expected}, got: ${res.catatan}`);
    assert.ok(res.catatan.includes('Fikih'));
    assert.ok(res.catatan.includes('Akhlaq'));
  }
});

test('Decimal Diniyah averages round cleanly at integer criteria boundaries without falling through gaps', () => {
  assert.equal(resolveDiniyahKriteriaItem(89.5, DEFAULT_DINIYAH_KRITERIA)?.indo, 'Istimewa');
  assert.equal(resolveDiniyahKriteriaItem(89.4, DEFAULT_DINIYAH_KRITERIA)?.indo, 'Sangat Baik');
  assert.equal(resolveDiniyahKriteriaItem(79.5, DEFAULT_DINIYAH_KRITERIA)?.indo, 'Sangat Baik');
  assert.equal(resolveDiniyahKriteriaItem(69.5, DEFAULT_DINIYAH_KRITERIA)?.indo, 'Baik');
  assert.equal(resolveDiniyahKriteriaItem(59.5, DEFAULT_DINIYAH_KRITERIA)?.indo, 'Cukup');
  assert.equal(resolveDiniyahKriteriaItem(59.4, DEFAULT_DINIYAH_KRITERIA)?.indo, 'Mengulang');

  const pred = resolveDiniyahPredicateCandidates(89.5, DEFAULT_DINIYAH_KRITERIA, true);
  assert.equal(pred.predikat, 'Mumtaz');
});

test('Empty all-zero Diniyah mapel records are ignored and ungraded students are preserved without fake Dhaif notes', () => {
  // Siswa punya 1 mapel bernilai 90 dan 1 mapel kosong (0 semua karena baru dihapus)
  const partialCleared = summarizeSiswaDiniyahScores(
    {
      siswa: { id: 2, nama_lengkap: 'Ahmad', nisn: '1002' },
      mapel_nilai: [
        { mapel: { nama_mapel: 'Tauhid' }, nilai: { rata_uh: 90, murni_pts: 90, na_pts: 90, pas: 90, nilai_rapor: 90 } },
        { mapel: { nama_mapel: 'Tarikh' }, nilai: { rata_uh: 0, murni_pts: 0, na_pts: 0, pas: 0, nilai_rapor: 0 } }
      ]
    },
    DEFAULT_DINIYAH_KRITERIA
  );
  assert.equal(partialCleared.hasNilai, true);
  assert.equal(partialCleared.jumlahMapel, 1);
  assert.equal(partialCleared.rata_rata, 90);
  assert.equal(partialCleared.mapelTerendah.mapel.nama_mapel, 'Tauhid');

  // Siswa belum dinilai sama sekali
  const ungraded = summarizeSiswaDiniyahScores(
    {
      siswa: { id: 3, nama_lengkap: 'Zaki', nisn: '1003' },
      mapel_nilai: [
        { mapel: { nama_mapel: 'Fikih' }, nilai: { rata_uh: 0, murni_pts: 0, na_pts: 0, pas: 0, nilai_rapor: 0 } }
      ]
    },
    DEFAULT_DINIYAH_KRITERIA,
    { 3: 'Catatan manual lama' }
  );
  assert.equal(ungraded.hasNilai, false);
  assert.equal(ungraded.predikat, '');

  const res = generateDiniyahCatatanForStudent(ungraded, SEEDED_BANK_DINIYAH, {
    kriteriaPenilaian: DEFAULT_DINIYAH_KRITERIA
  });
  assert.equal(res.updated, false);
  assert.equal(res.catatan, 'Catatan manual lama');
});

test('Custom Indonesian bank labels and empty-bank fallback work cleanly', () => {
  const customBank = [
    { predikat: 'Istimewa', teks_catatan: 'Custom Istimewa: [MAPEL_TERTINGGI]' }
  ];
  const summary = summarizeSiswaDiniyahScores(
    {
      siswa: { id: 4, nama_lengkap: 'Budi', nisn: '1004' },
      mapel_nilai: [{ mapel: { nama_mapel: 'Nahwu' }, nilai: { nilai_rapor: 95 } }]
    },
    DEFAULT_DINIYAH_KRITERIA
  );

  const matchedCustom = generateDiniyahCatatanForStudent(summary, customBank, {
    kriteriaPenilaian: DEFAULT_DINIYAH_KRITERIA,
    pickRandom: () => 0
  });
  assert.equal(matchedCustom.catatan, 'Custom Istimewa: Nahwu');

  const fallbackOnly = generateDiniyahCatatanForStudent(summary, [], {
    kriteriaPenilaian: DEFAULT_DINIYAH_KRITERIA
  });
  assert.equal(fallbackOnly.updated, true);
  assert.match(fallbackOnly.catatan, /sangat baik/i);
});
