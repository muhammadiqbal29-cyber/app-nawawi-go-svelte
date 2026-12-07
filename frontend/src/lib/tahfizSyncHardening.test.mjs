import test from 'node:test';
import assert from 'node:assert/strict';

import {
  computeRetryBackoffMs,
  upsertQueueItem,
  fetchWithTimeout
} from './syncQueueCore.js';

import {
  TAHFIZ_V1_FIELDS,
  TAHFIZ_V2_FIELDS,
  isRowComplete,
  hasRowAnyScore,
  getTahfizStudentStatus,
  getTahfizV1StudentStatus,
  getTahfizV2StudentStatus,
  hasPendingDetailInQueue,
  flushDebounceTimers,
  getPostEnqueueRowStatus,
  getAckRowStatus,
  getTahsinStudentStatus,
  getPendingTahsinDetailMap,
  getPendingTahsinJilid,
  mapTahsinMasalStudentEntry
} from './components/guru/tahfizSyncHelpers.js';

import {
  computeNormalizedHeaderPreview,
  evaluateRowMetrics,
  mapDetailToSurahRow,
  normalizeIndicatorList
} from './components/guru/alquranSheetUtils.js';

test('upsertQueueItem protects active in-flight item from being overwritten by newer edit', () => {
  const activeItem = {
    id: 'item-1',
    url: '/api/guru/siswa/10/nilai-tahfiz/detail',
    payload: { siswa_id: 10, nama_materi: 'An-Naba', jenis_penilaian: 'semester', skor_kelancaran: 4 },
    options: { method: 'POST' }
  };
  const newerEdit = {
    id: 'item-2',
    url: '/api/guru/siswa/10/nilai-tahfiz/detail',
    payload: { siswa_id: 10, nama_materi: 'An-Naba', jenis_penilaian: 'semester', skor_kelancaran: 4, skor_tajwid: 5 },
    options: { method: 'POST' }
  };

  // Saat item-1 sedang in-flight (activeItemId === 'item-1'), item-2 harus antri di belakang item-1
  const queueAfterSecondEdit = upsertQueueItem([activeItem], newerEdit, 'item-1');
  assert.equal(queueAfterSecondEdit.length, 2);
  assert.equal(queueAfterSecondEdit[0].id, 'item-1');
  assert.equal(queueAfterSecondEdit[1].id, 'item-2');

  // Sedangkan edit ke-3 saat item-2 masih idle menunggu boleh merge menggantikan item-2 (tetap menjaga item-1)
  const thirdEdit = {
    id: 'item-3',
    url: '/api/guru/siswa/10/nilai-tahfiz/detail',
    payload: { siswa_id: 10, nama_materi: 'An-Naba', jenis_penilaian: 'semester', skor_kelancaran: 5, skor_tajwid: 5 },
    options: { method: 'POST' }
  };
  const queueAfterThirdEdit = upsertQueueItem(queueAfterSecondEdit, thirdEdit, 'item-1');
  assert.equal(queueAfterThirdEdit.length, 2);
  assert.equal(queueAfterThirdEdit[1].id, 'item-3');
});

test('computeRetryBackoffMs scales exponentially up to 15s cap', () => {
  assert.equal(computeRetryBackoffMs(1), 3000);
  assert.equal(computeRetryBackoffMs(2), 6000);
  assert.equal(computeRetryBackoffMs(3), 12000);
  assert.equal(computeRetryBackoffMs(4), 15000);
  assert.equal(computeRetryBackoffMs(10), 15000);
});

test('fetchWithTimeout aborts slow request cleanly', async () => {
  const hangingFetch = (_url, opts) =>
    new Promise((_resolve, reject) => {
      opts.signal.addEventListener('abort', () => {
        const err = new Error('The operation was aborted');
        err.name = 'AbortError';
        reject(err);
      });
    });

  await assert.rejects(
    () => fetchWithTimeout(hangingFetch, '/api/test', { method: 'POST' }, 25),
    (err) => err.name === 'AbortError'
  );
});

test('getTahfizV1StudentStatus distinguishes graded vs draft vs ungraded accurately', () => {
  assert.equal(getTahfizV1StudentStatus([], null), 'ungraded');
  assert.equal(getTahfizV1StudentStatus(null, { jumlah_materi: 0 }), 'ungraded');
  assert.equal(getTahfizV1StudentStatus(null, { jumlah_materi: 2 }), 'graded');

  // Sebagian komponen terisi -> draft
  assert.equal(
    getTahfizV1StudentStatus([
      {
        nama_materi: 'An-Naba',
        skor_hafalan: 4,
        skor_kelancaran: 5,
        skor_mad: null,
        skor_tajwid: null,
        skor_makharijul_huruf: null
      }
    ]),
    'draft'
  );

  // Semua 5 komponen pada minimal 1 surah terisi -> graded
  assert.equal(
    getTahfizV1StudentStatus([
      {
        nama_materi: 'An-Naba',
        skor_hafalan: 4,
        skor_kelancaran: 5,
        skor_mad: 4,
        skor_tajwid: 5,
        skor_makharijul_huruf: 4
      }
    ]),
    'graded'
  );
});

test('getTahfizStudentStatus & alquranSheetUtils normalize mixed indicator snapshots accurately', () => {
  assert.equal(
    getTahfizStudentStatus([{ nama_materi: 'An-Naba', status_setor: 'selesai' }], []),
    'graded'
  );
  assert.equal(
    getTahfizStudentStatus([{ nama_materi: 'An-Naba', skors: [{ kode_indikator: 'k', skor: 10 }, { kode_indikator: 't', skor: null }] }], []),
    'draft'
  );

  const activeCols = normalizeIndicatorList([
    { id: 1, kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 40, urutan: 1, aktif: true },
    { id: 2, kode: 'tajwid', nama: 'Tajwid', skor_min: 0, skor_maks: 60, urutan: 2, aktif: true }
  ]);
  // Surah 1 masih memakai snapshot lama (maks 200 -> 160/200 = 80%)
  const rowOld = mapDetailToSurahRow(
    { namaMateri: 'An-Naba', juz: 30, urutan: 1 },
    {
      nama_materi: 'An-Naba',
      skors: [
        { kode_indikator: 'kelancaran', nama_indikator: 'Kelancaran', skor_min: 0, skor_maks: 100, urutan: 1, skor: 80 },
        { kode_indikator: 'tajwid', nama_indikator: 'Tajwid', skor_min: 0, skor_maks: 100, urutan: 2, skor: 80 }
      ]
    },
    activeCols
  );
  assert.equal(rowOld.isHistoricalSnapshot, true);
  assert.equal(evaluateRowMetrics(rowOld, activeCols).nilaiPersen, 80);

  // Surah 2 diisi dengan indikator baru 40/60 -> (36+54)/100 = 90%
  const rowNew = mapDetailToSurahRow(
    { namaMateri: 'Abasa', juz: 30, urutan: 2 },
    {
      nama_materi: 'Abasa',
      skors: [
        { indikator_id: 1, kode_indikator: 'kelancaran', nama_indikator: 'Kelancaran', skor_min: 0, skor_maks: 40, urutan: 1, skor: 36 },
        { indikator_id: 2, kode_indikator: 'tajwid', nama_indikator: 'Tajwid', skor_min: 0, skor_maks: 60, urutan: 2, skor: 54 }
      ]
    },
    activeCols
  );
  assert.equal(rowNew.isHistoricalSnapshot, false);
  const preview = computeNormalizedHeaderPreview([rowOld, rowNew], activeCols, false);
  assert.equal(preview.submittedCount, 2);
  assert.equal(preview.rataRataPoin, 85);
});

test('getTahfizV2StudentStatus recognizes sambung_ayat and 3-component surah completion', () => {
  assert.equal(getTahfizV2StudentStatus([], []), 'ungraded');

  // Hanya 1 atau 2 komponen -> draft
  assert.equal(
    getTahfizV2StudentStatus(
      [{ nama_materi: 'An-Naba', skor_kelancaran: 85, skor_tajwid: null, skor_makharijul_huruf: null }],
      []
    ),
    'draft'
  );

  // Sambung ayat terisi meski surah kosong -> graded
  assert.equal(
    getTahfizV2StudentStatus([], [{ juz: 30, nilai: 90 }]),
    'graded'
  );

  // 3 komponen lengkap -> graded
  assert.equal(
    getTahfizV2StudentStatus(
      [{ nama_materi: 'An-Naba', skor_kelancaran: 85, skor_tajwid: 88, skor_makharijul_huruf: 90 }],
      []
    ),
    'graded'
  );
});

test('sheet helpers: row completeness, pending queue matching, status labels, and timer flush', () => {
  const draftV1 = { hafalan: 4, kelancaran: '', mad: '', tajwid: '', makharijulHuruf: '' };
  assert.equal(hasRowAnyScore(draftV1, TAHFIZ_V1_FIELDS), true);
  assert.equal(isRowComplete(draftV1, TAHFIZ_V1_FIELDS), false);

  const completeV2 = { kelancaran: 90, tajwid: 85, makharijulHuruf: 88 };
  assert.equal(hasRowAnyScore(completeV2, TAHFIZ_V2_FIELDS), true);
  assert.equal(isRowComplete(completeV2, TAHFIZ_V2_FIELDS), true);

  assert.equal(getPostEnqueueRowStatus({ isOffline: false }, false, true), 'Mengirim draft...');
  assert.equal(getPostEnqueueRowStatus({ isOffline: false }, true, true), 'Mengirim...');
  assert.equal(getPostEnqueueRowStatus({ isOffline: true }, true, true), 'Tersimpan di HP (Offline)');

  assert.equal(getAckRowStatus({ ok: true }, true, true, false), '✓ Tersimpan');
  assert.equal(getAckRowStatus({ ok: true }, false, true, false), 'Draft (belum lengkap)');
  assert.equal(getAckRowStatus({ ok: false, dropped: true }, true, true, false), 'Gagal dikirim');
  assert.equal(getAckRowStatus({ ok: false, dropped: false }, true, true, false), 'Menunggu kirim ulang...');

  const queue = [
    {
      url: 'https://api.test/api/guru/siswa/55/nilai-tahfiz/detail',
      payload: { siswa_id: 55, jenis_penilaian: 'semester', nama_materi: 'Al-Mulk' }
    }
  ];
  assert.equal(hasPendingDetailInQueue(queue, '/nilai-tahfiz/detail', 55, 'semester', 'Al-Mulk'), true);
  assert.equal(hasPendingDetailInQueue(queue, '/nilai-tahfiz/detail', 55, 'semester', 'An-Naba'), false);

  const timers = new Map();
  timers.set(2, setTimeout(() => {}, 10000));
  const flushed = [];
  flushDebounceTimers(timers, (k) => flushed.push(k));
  assert.deepEqual(flushed, [2]);
  assert.equal(timers.size, 0);
});

test('getTahsinStudentStatus distinguishes ungraded vs graded including partial filled scores (e.g. 3/18)', () => {
  const indikatorList = Array.from({ length: 18 }, (_, idx) => ({
    id: idx + 1,
    jilid: 3,
    kode: `J3.${idx + 1}`,
    urutan: idx + 1
  }));
  const header = { jilid: 3, nilai_akhir: 15 };

  assert.deepEqual(getTahsinStudentStatus([], indikatorList, header), {
    status: 'ungraded',
    filledCount: 0,
    totalCount: 18
  });

  // 3/18 -> tetap graded (tidak boleh draft pada Tahsin)
  const partialDetails = [
    { jilid: 3, kode: 'J3.1', nilai: 90 },
    { jilid: 3, kode: 'J3.2', nilai: 85 },
    { jilid: 3, kode: 'J3.3', nilai: 95 },
    { jilid: 3, kode: 'J3.4', nilai: null }
  ];
  assert.deepEqual(getTahsinStudentStatus(partialDetails, indikatorList, header), {
    status: 'graded',
    filledCount: 3,
    totalCount: 18
  });

  // 18/18 -> graded
  const fullDetails = indikatorList.map((ind) => ({ jilid: 3, kode: ind.kode, nilai: 88 }));
  assert.deepEqual(getTahsinStudentStatus(fullDetails, indikatorList, header), {
    status: 'graded',
    filledCount: 18,
    totalCount: 18
  });
});

test('mapTahsinMasalStudentEntry overlays pending queue items safely and marks partial scores as graded', () => {
  const indikatorList = [1, 2, 3, 4].map((n) => ({ id: n, jilid: 2, kode: `J2.${n}`, urutan: n }));
  const masalItem = {
    siswa: { id: 77, nama_lengkap: 'Fatimah', nisn: '001' },
    jenis_penilaian: 'semester',
    nilai: null,
    details: [],
    indikator_list: indikatorList
  };

  const queuePartial = [
    {
      url: 'https://api.test/api/guru/siswa/77/nilai-tahsin-v2/jilid',
      payload: { siswa_id: 77, jenis_penilaian: 'semester', jilid: 2 }
    },
    {
      url: 'https://api.test/api/guru/siswa/77/nilai-tahsin-v2/detail',
      payload: { siswa_id: 77, jenis_penilaian: 'semester', jilid: 2, kode: 'J2.1', nilai: 85 }
    },
    {
      url: 'https://api.test/api/guru/siswa/77/nilai-tahsin-v2/detail',
      payload: { siswa_id: 77, jenis_penilaian: 'semester', jilid: 2, kode: 'J2.2', nilai: 90 }
    }
  ];

  assert.equal(getPendingTahsinJilid(queuePartial, '/nilai-tahsin-v2/jilid', 77, 'semester'), 2);
  assert.equal(getPendingTahsinDetailMap(queuePartial, '/nilai-tahsin-v2/detail', 77, 'semester').size, 2);

  const partialMapped = mapTahsinMasalStudentEntry(masalItem, {
    detailSegment: '/nilai-tahsin-v2/detail',
    jilidSegment: '/nilai-tahsin-v2/jilid',
    queue: queuePartial
  });
  assert.equal(partialMapped.statusNilai, 'graded');
  assert.equal(partialMapped.sudahDinilai, true);
  assert.equal(partialMapped.filledCount, 2);
  assert.equal(partialMapped.totalCount, 4);
});
