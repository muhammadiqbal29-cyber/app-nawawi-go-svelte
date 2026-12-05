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
  getTahfizV1StudentStatus,
  getTahfizV2StudentStatus,
  hasPendingDetailInQueue,
  flushDebounceTimers,
  getPostEnqueueRowStatus,
  getAckRowStatus
} from './components/guru/tahfizSyncHelpers.js';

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
