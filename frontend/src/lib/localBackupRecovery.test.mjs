import test from 'node:test';
import assert from 'node:assert/strict';

import {
  LOCAL_BACKUP_SCHEMA,
  buildLocalBackupSnapshot,
  buildQueueRequestsFromOfflineCache,
  inspectLocalBackup,
  parseLocalBackupSnapshot,
  restoreLocalBackupSnapshot
} from './localBackupRecovery.js';

function createMemoryStorage(initial = {}) {
  const map = new Map(Object.entries(initial));
  return {
    get length() {
      return map.size;
    },
    key(idx) {
      return Array.from(map.keys())[idx] ?? null;
    },
    getItem(k) {
      return map.has(k) ? map.get(k) : null;
    },
    setItem(k, v) {
      map.set(k, String(v));
    },
    removeItem(k) {
      map.delete(k);
    }
  };
}

test('inspectLocalBackup dan buildLocalBackupSnapshot merangkum antrean, cache nilai, dan preferensi', () => {
  const store = createMemoryStorage({
    siakad_role: 'guru',
    siakad_remembered_email: 'ustadz@nawawi.sch.id',
    siakad_active_sekolah_id: '3',
    ttdKepala_global: 'data:image/png;base64,abc',
    siakad_sync_queue: JSON.stringify([
      {
        id: 'q1',
        url: 'https://api.islamimamnawawi.sch.id/api/guru/siswa/12/nilai-tahfiz-v2/detail',
        payload: { siswa_id: 12, nama_materi: 'An-Naba' },
        options: { method: 'POST' }
      }
    ]),
    siakad_offline_tahfiz_v2_detail_12_semester_3_6: JSON.stringify({
      selectedJuz: [30],
      allRows: [
        { namaMateri: 'An-Naba', juz: 30, urutan: 1, kelancaran: 90, tajwid: 85, makharijulHuruf: 88 },
        { namaMateri: 'An-Naziat', juz: 30, urutan: 2, kelancaran: '', tajwid: '', makharijulHuruf: '' }
      ],
      sambungAyatList: [{ juz: 30, nilai: 92, predikat: '', keterangan: 'Bagus' }]
    })
  });

  const stats = inspectLocalBackup(store);
  assert.equal(stats.queueCount, 1);
  assert.equal(stats.offlineKeyCount, 1);
  assert.equal(stats.scoreSheetCount, 1);
  assert.equal(stats.filledEntriesCount, 1);
  assert.equal(stats.hasSignatureCache, true);
  assert.deepEqual(stats.modules, [{ moduleName: 'Tahfiz V2', sheets: 1, filledRows: 1 }]);

  const snap = buildLocalBackupSnapshot(store, {
    apiUrl: 'https://api.islamimamnawawi.sch.id',
    origin: 'https://web.islamimamnawawi.sch.id',
    nama: 'Ustadz Ahmad',
    now: new Date('2026-12-07T08:00:00Z')
  });
  assert.equal(snap.schema, LOCAL_BACKUP_SCHEMA);
  assert.equal(snap.exported_at, '2026-12-07T08:00:00.000Z');
  assert.equal(snap.guru.email, 'ustadz@nawawi.sch.id');
  assert.equal(snap.sync_queue.length, 1);
  assert.ok(snap.offline_cache.siakad_offline_tahfiz_v2_detail_12_semester_3_6);
});

test('parseLocalBackupSnapshot menolak file rusak dan restoreLocalBackupSnapshot menggabungkan antrean secara aman', () => {
  assert.throws(() => parseLocalBackupSnapshot(''), /kosong/i);
  assert.throws(() => parseLocalBackupSnapshot('{not-json'), /JSON/i);
  assert.throws(() => parseLocalBackupSnapshot('{"hello":"world"}'), /bukan arsip cadangan/i);

  const parsed = parseLocalBackupSnapshot(
    JSON.stringify({
      schema: LOCAL_BACKUP_SCHEMA,
      sync_queue: [
        {
          id: 'old-1',
          url: 'https://api-staging.islamimamnawawi.sch.id/api/guru/siswa/12/nilai-tahfiz-v2/detail',
          payload: { siswa_id: 12, nama_materi: 'An-Naba', jenis_penilaian: 'semester', skor_kelancaran: 88 },
          options: { method: 'POST' }
        },
        {
          id: 'old-2',
          url: 'https://api-staging.islamimamnawawi.sch.id/api/guru/siswa/15/nilai-tahfiz-v2/detail',
          payload: { siswa_id: 15, nama_materi: 'Al-Mulk', jenis_penilaian: 'semester', skor_kelancaran: 90 },
          options: { method: 'POST' }
        }
      ],
      offline_cache: {
        siakad_offline_tahfiz_v2_detail_15_semester_3_6: { allRows: [], selectedJuz: [29] },
        ignored_arbitrary_key: 'skip'
      },
      preferences: {
        ttdKepala_global: 'data:image/png;base64,xyz'
      }
    })
  );

  // Target storage already has a queued item for siswa 12 An-Naba; import should remap domain and preserve both safely
  const targetStore = createMemoryStorage({
    siakad_sync_queue: JSON.stringify([
      {
        id: 'existing-1',
        url: 'https://api.islamimamnawawi.sch.id/api/guru/siswa/12/nilai-tahfiz-v2/detail',
        payload: { siswa_id: 12, nama_materi: 'An-Naba', jenis_penilaian: 'semester', skor_kelancaran: 95 },
        options: { method: 'POST' }
      }
    ])
  });

  const res = restoreLocalBackupSnapshot(targetStore, parsed, {
    apiUrl: 'https://api.islamimamnawawi.sch.id'
  });

  assert.equal(res.restoredOfflineKeys, 1);
  assert.equal(res.restoredPrefs, 1);
  assert.equal(res.mergedQueueItems, 2);
  assert.equal(res.totalQueueAfterMerge, 2);
  assert.equal(targetStore.getItem('ignored_arbitrary_key'), null);

  const mergedQueue = JSON.parse(targetStore.getItem('siakad_sync_queue'));
  assert.equal(
    mergedQueue.every((item) => item.url.startsWith('https://api.islamimamnawawi.sch.id/api/')),
    true
  );
});

test('buildQueueRequestsFromOfflineCache merekonstruksi payload valid untuk Tahfiz V1/V2, Tasmi, Tahsin, dan Diniyah', () => {
  const store = createMemoryStorage({
    siakad_offline_kelas_3_4_7: JSON.stringify([{ id: 10, nama_kelas: '7A' }]),
    siakad_offline_nilai_tahfiz_v1_rows_101_ujian_kelulusan_4_7: JSON.stringify({
      selectedJuz: [30],
      lastSavedSummary: { mata_pelajaran: 'Tahfiz' },
      allRows: [
        {
          namaMateri: 'An-Nas',
          juz: 30,
          urutan: 1,
          hafalan: 4,
          kelancaran: 5,
          mad: 4,
          tajwid: 5,
          makharijulHuruf: 4
        },
        {
          namaMateri: 'Al-Falaq',
          juz: 30,
          urutan: 2,
          hafalan: '',
          kelancaran: '',
          mad: '',
          tajwid: '',
          makharijulHuruf: ''
        }
      ]
    }),
    siakad_offline_tahfiz_v2_detail_102_semester_4_7: JSON.stringify({
      selectedJuz: [29, 30],
      allRows: [{ namaMateri: 'Al-Mulk', juz: 29, urutan: 1, kelancaran: 95, tajwid: 90, makharijulHuruf: '' }],
      sambungAyatList: [{ juz: 30, nilai: 91, predikat: '', keterangan: '' }]
    }),
    siakad_offline_tasmi_v2_detail_103_semester_4_7_tahap2: JSON.stringify({
      selectedJuz: [30],
      tahap: 2,
      allRows: [{ namaMateri: 'An-Naba', juz: 30, urutan: 1, kelancaran: 88, tajwid: 86, makharijulHuruf: 85 }]
    }),
    siakad_offline_tahsin_v1_detail_104_semester_4_7: JSON.stringify({
      selectedJilid: 3,
      allIndikators: [{ kode: 'IND-1', indikator: 'Mad Thabi-i', jilid: 3, urutan: 2 }],
      scoreMap: { 'IND-1': 5 }
    }),
    siakad_offline_diniyah_data_10_8_4_7_A: JSON.stringify({
      nilaiMap: {
        '201': { uh_scores: [85, 90, 0, 0], murni_pts: 80, remidi_pts: null, pas: 88 }
      }
    })
  });

  const reqs = buildQueueRequestsFromOfflineCache(store, {
    apiUrl: 'https://api.islamimamnawawi.sch.id/'
  });

  assert.equal(reqs.some((r) => r.url.endsWith('/siswa/101/nilai-tahfiz/juz') && r.payload.jenis_penilaian === 'ujian_kelulusan'), true);
  assert.equal(
    reqs.some(
      (r) =>
        r.url.endsWith('/siswa/101/nilai-tahfiz/detail') &&
        r.payload.nama_materi === 'An-Nas' &&
        r.payload.skor_hafalan === 4
    ),
    true
  );
  assert.equal(reqs.some((r) => r.url.endsWith('/siswa/101/nilai-tahfiz/detail') && r.payload.nama_materi === 'Al-Falaq'), false);

  assert.equal(reqs.some((r) => r.url.endsWith('/siswa/102/nilai-tahfiz-v2/sambung-ayat') && r.payload.items.length === 1), true);
  assert.equal(
    reqs.some(
      (r) =>
        r.url.endsWith('/siswa/102/nilai-tahfiz-v2/detail') &&
        r.payload.skor_kelancaran === 95 &&
        r.payload.skor_makharijul_huruf === null
    ),
    true
  );

  assert.equal(
    reqs.some((r) => r.url.endsWith('/siswa/103/nilai-tasmi-v2/detail') && r.payload.tahap === 2),
    true
  );

  assert.equal(
    reqs.some((r) => r.url.endsWith('/siswa/104/nilai-tahsin/jilid') && r.payload.jilid === 3),
    true
  );
  assert.equal(
    reqs.some((r) => r.url.endsWith('/siswa/104/nilai-tahsin/detail') && r.payload.kode === 'IND-1' && r.payload.nilai === 5),
    true
  );

  const diniyahReq = reqs.find((r) => r.url.endsWith('/api/guru/nilai-diniyah'));
  assert.ok(diniyahReq);
  assert.equal(diniyahReq.payload.sekolah_id, 3);
  assert.equal(diniyahReq.payload.siswa_id, 201);
  assert.equal(diniyahReq.payload.update_uh, true);
  assert.equal(diniyahReq.payload.update_remidi, false);
});

test('inspectLocalBackup dan buildQueueRequestsFromOfflineCache mendukung format terpadu skorsByKode', () => {
  const store = createMemoryStorage({
    siakad_offline_tahfiz_detail_55_semester_4_7: JSON.stringify({
      selectedJuz: [30],
      indikators: [
        { id: 10, kode: 'kelancaran', nama: 'Kelancaran', skor_min: 0, skor_maks: 40 },
        { id: 11, kode: 'tajwid', nama: 'Tajwid', skor_min: 0, skor_maks: 60 }
      ],
      allRows: [
        { namaMateri: 'An-Naba', juz: 30, urutan: 1, skorsByKode: { kelancaran: 35, tajwid: 55 } }
      ],
      sambungAyatList: [{ juz: 30, nilai: 90, predikat: '', keterangan: '' }]
    })
  });

  const stats = inspectLocalBackup(store);
  assert.equal(stats.filledEntriesCount, 1);
  assert.deepEqual(stats.modules, [{ moduleName: 'Tahfiz', sheets: 1, filledRows: 1 }]);

  const reqs = buildQueueRequestsFromOfflineCache(store, { apiUrl: 'http://localhost:8080' });
  const detailReq = reqs.find((r) => r.url.endsWith('/siswa/55/nilai-tahfiz/detail'));
  assert.ok(detailReq);
  assert.equal(detailReq.payload.skors.length, 2);
  assert.equal(detailReq.payload.skors[0].skor, 35);
  assert.equal(reqs.some((r) => r.url.endsWith('/siswa/55/nilai-tahfiz/sambung-ayat')), true);
});
