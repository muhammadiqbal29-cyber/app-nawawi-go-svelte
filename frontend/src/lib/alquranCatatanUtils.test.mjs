import test from 'node:test';
import assert from 'node:assert/strict';
import {
  computeAlquranAspectAverages,
  generateSingleStudentCatatan,
  KELULUSAN_DEFAULT_CATATAN,
  matchBankCatatanRule,
  normalizePredicateRuleLabel,
  scoreToBankPredicate
} from './components/rapor/alquranCatatanUtils.js';

const SAMPLE_KRITERIA = [
  { min: 90, max: 100, arab: 'مُمْتَاز', indo: 'Istimewa' },
  { min: 80, max: 89, arab: 'جَيِّد جِدًّا', indo: 'Sangat Baik' },
  { min: 70, max: 79, arab: 'جَيِّد', indo: 'Baik' },
  { min: 60, max: 69, arab: 'مَقْبُول', indo: 'Cukup' },
  { min: 0, max: 59, arab: 'رَاسِب', indo: 'Mengulang' }
];

const SAMPLE_BANK = [
  { kelancaran: 'Mumtaz', tajwid: 'Mumtaz', makharij: 'Mumtaz', teks_catatan: 'Catatan Mumtaz penuh' },
  { kelancaran: 'Jayyid', tajwid: 'Jayyid', makharij: 'Jayyid', teks_catatan: 'Catatan Jayyid seimbang' },
  { kelancaran: "Dha'if", tajwid: 'Semua Kriteria', makharij: 'Semua Kriteria', teks_catatan: 'Perlu bimbingan kelancaran' },
  { kelancaran: 'Maqbul', tajwid: 'Semua Kriteria', makharij: 'Semua Kriteria', teks_catatan: 'Tingkatkan murajaah Maqbul' }
];

test('normalizePredicateRuleLabel maps Arabic and Indonesian/Latin labels cleanly', () => {
  assert.equal(normalizePredicateRuleLabel('مُمْتَاز'), 'Mumtaz');
  assert.equal(normalizePredicateRuleLabel('جَيِّد جِدًّا'), 'Jayyid Jiddan');
  assert.equal(normalizePredicateRuleLabel('جَيِّد'), 'Jayyid');
  assert.equal(normalizePredicateRuleLabel('مَقْبُول'), 'Maqbul');
  assert.equal(normalizePredicateRuleLabel('رَاسِب'), "Dha'if");
  assert.equal(normalizePredicateRuleLabel('ضَعِيْف'), "Dha'if");
  assert.equal(normalizePredicateRuleLabel('Sangat Baik'), 'Jayyid Jiddan');
});

test('scoreToBankPredicate separates V1 (1-5) and V2 (1-100) scales accurately', () => {
  // V1 (1-5)
  assert.equal(scoreToBankPredicate(5, { version: 'v1' }), 'Mumtaz');
  assert.equal(scoreToBankPredicate(4, { version: 'v1' }), 'Jayyid Jiddan');
  assert.equal(scoreToBankPredicate(3, { version: 'v1' }), 'Jayyid');
  assert.equal(scoreToBankPredicate(2, { version: 'v1' }), 'Maqbul');
  assert.equal(scoreToBankPredicate(1, { version: 'v1' }), "Dha'if");

  // V2 (1-100): nilai 55 atau 72 tidak boleh dianggap Mumtaz
  assert.equal(scoreToBankPredicate(95, { version: 'v2', kriteriaPenilaian: SAMPLE_KRITERIA }), 'Mumtaz');
  assert.equal(scoreToBankPredicate(84, { version: 'v2', kriteriaPenilaian: SAMPLE_KRITERIA }), 'Jayyid Jiddan');
  assert.equal(scoreToBankPredicate(72, { version: 'v2', kriteriaPenilaian: SAMPLE_KRITERIA }), 'Jayyid');
  assert.equal(scoreToBankPredicate(64, { version: 'v2', kriteriaPenilaian: SAMPLE_KRITERIA }), 'Maqbul');
  assert.equal(scoreToBankPredicate(55, { version: 'v2', kriteriaPenilaian: SAMPLE_KRITERIA }), "Dha'if");
});

test('computeAlquranAspectAverages ignores unsubmitted null-padded rows and averages active rows', () => {
  const emptyTasmi = [
    { nama_materi: 'An-Naba', skor_kelancaran: null, skor_tajwid: null, skor_makharijul_huruf: null }
  ];
  assert.equal(computeAlquranAspectAverages(emptyTasmi, 'v2').hasScored, false);

  const mixedV2 = [
    { nama_materi: 'An-Naba', skor_kelancaran: 70, skor_tajwid: 75, skor_makharijul_huruf: 72 },
    { nama_materi: "An-Nazi'at", skor_kelancaran: 74, skor_tajwid: 75, skor_makharijul_huruf: 76 },
    { nama_materi: "'Abasa", skor_kelancaran: null, skor_tajwid: null, skor_makharijul_huruf: null }
  ];
  const avg = computeAlquranAspectAverages(mixedV2, 'v2');
  assert.equal(avg.hasScored, true);
  assert.equal(avg.count, 2);
  assert.equal(avg.avgKelancaran, 72);
  assert.equal(avg.avgTajwid, 75);
  assert.equal(avg.avgMakharij, 74);

  assert.equal(
    matchBankCatatanRule(SAMPLE_BANK, avg, { version: 'v2', kriteriaPenilaian: SAMPLE_KRITERIA }),
    'Catatan Jayyid seimbang'
  );
});

test('generateSingleStudentCatatan rejects unscored students and computes per-child note cleanly', async () => {
  const unscoredRes = await generateSingleStudentCatatan('http://unused', {
    mode: 'tahfiz',
    version: 'v2',
    sekolahId: 1,
    details: [],
    hasScored: false,
    bankRules: SAMPLE_BANK,
    kriteriaPenilaian: SAMPLE_KRITERIA
  });
  assert.equal(unscoredRes.ok, false);
  assert.equal(unscoredRes.reason, 'unscored');

  const lowScoreRes = await generateSingleStudentCatatan('http://unused', {
    mode: 'tahfiz',
    version: 'v2',
    sekolahId: 1,
    details: [{ skor_kelancaran: 50, skor_tajwid: 75, skor_makharijul_huruf: 70 }],
    hasScored: true,
    bankRules: SAMPLE_BANK,
    kriteriaPenilaian: SAMPLE_KRITERIA
  });
  assert.equal(lowScoreRes.ok, true);
  assert.equal(lowScoreRes.catatan, 'Perlu bimbingan kelancaran');

  const kelulusanRes = await generateSingleStudentCatatan('http://unused', {
    mode: 'kelulusan',
    version: 'v2',
    sekolahId: 1
  });
  assert.equal(kelulusanRes.ok, true);
  assert.equal(kelulusanRes.catatan, KELULUSAN_DEFAULT_CATATAN);
});
