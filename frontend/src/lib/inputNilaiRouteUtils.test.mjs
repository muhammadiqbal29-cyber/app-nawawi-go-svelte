import test from 'node:test';
import assert from 'node:assert/strict';
import {
  getAksesForSekolah,
  getInputNilaiTabs,
  hasInputNilaiAccess,
  hasPaketAlquranFeature,
  resolveAlquranIsV2,
  resolveDefaultInputNilaiTarget
} from './inputNilaiRouteUtils.js';

test('hasPaketAlquranFeature dan hasInputNilaiAccess mengenali semua flag Input Nilai', () => {
  assert.equal(hasPaketAlquranFeature(['paket_alquran']), true);
  assert.equal(hasPaketAlquranFeature(['input_tahsin_v2']), true);
  assert.equal(hasPaketAlquranFeature(['input_diniyah']), false);
  assert.equal(hasInputNilaiAccess(['input_diniyah']), true);
  assert.equal(hasInputNilaiAccess(['rapor_keseharian']), true);
  assert.equal(hasInputNilaiAccess(['cetak_rapor']), false);
});

test('getAksesForSekolah mendukung kunci numerik maupun string tanpa crash', () => {
  const aksesMap = { '3': ['paket_alquran', 'cetak_rapor'] };
  assert.deepEqual(getAksesForSekolah(aksesMap, 3), ['paket_alquran', 'cetak_rapor']);
  assert.deepEqual(getAksesForSekolah(aksesMap, '3'), ['paket_alquran', 'cetak_rapor']);
  assert.equal(getAksesForSekolah(aksesMap, 99), null);
  assert.equal(getAksesForSekolah(aksesMap, null), null);
});

test('resolveDefaultInputNilaiTarget memilih tahfiz V1/V2, diniyah, keseharian, dan fallback /guru', () => {
  const sekolahList = [
    { id: 3, fitur: '["paket_alquran","input_tahfiz","input_tasmi"]' },
    { id: 2, fitur: '["paket_alquran","input_tahfiz_v2","input_diniyah"]' },
    { id: 4, fitur: ['input_tahsin_v2', 'rapor_keseharian'] }
  ];

  assert.deepEqual(
    resolveDefaultInputNilaiTarget({ '3': ['paket_alquran'] }, sekolahList, 3),
    { href: '/guru/input-nilai/tahfiz', label: "Al-Qur'an" }
  );

  // Seluruh sekolah terpadu menuju /guru/input-nilai/tahfiz meskipun cache fitur lama masih memuat flag _v2
  assert.deepEqual(
    resolveDefaultInputNilaiTarget({ '2': ['paket_alquran', 'input_diniyah'] }, sekolahList, '2'),
    { href: '/guru/input-nilai/tahfiz', label: "Al-Qur'an" }
  );

  assert.equal(resolveAlquranIsV2(['paket_alquran'], sekolahList, 4), false);

  assert.deepEqual(
    resolveDefaultInputNilaiTarget({ '2': ['input_diniyah'] }, sekolahList, 2),
    { href: '/guru/input-nilai/diniyah', label: 'Diniyah' }
  );

  assert.deepEqual(
    resolveDefaultInputNilaiTarget({ '4': ['rapor_keseharian'] }, sekolahList, 4),
    { href: '/guru/input-nilai/keseharian', label: 'Keseharian' }
  );

  assert.deepEqual(
    resolveDefaultInputNilaiTarget({ '3': ['cetak_rapor'] }, sekolahList, 3),
    { href: '/guru', label: 'Beranda Guru' }
  );

  assert.equal(resolveDefaultInputNilaiTarget({}, sekolahList, 3), null);
});

test('getInputNilaiTabs menyusun urutan tab dan href konsisten', () => {
  const tabs = getInputNilaiTabs(
    ['paket_alquran', 'input_diniyah', 'rapor_keseharian'],
    [{ id: 3, fitur: '["paket_alquran","input_tahfiz_v2"]' }],
    3
  );
  assert.deepEqual(
    tabs.map((t) => ({ id: t.id, href: t.href })),
    [
      { id: 'alquran', href: '/guru/input-nilai/tahfiz' },
      { id: 'diniyah', href: '/guru/input-nilai/diniyah' },
      { id: 'keseharian', href: '/guru/input-nilai/keseharian' }
    ]
  );
});
