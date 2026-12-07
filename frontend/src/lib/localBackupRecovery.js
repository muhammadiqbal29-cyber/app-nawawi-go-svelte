import { upsertQueueItem } from './syncQueueCore.js';

export const LOCAL_BACKUP_SCHEMA = 'siakad-local-backup-v1';

const PREF_KEYS = [
  'siakad_role',
  'siakad_remembered_email',
  'siakad_active_sekolah_id',
  'siakad_active_sekolah_name',
  'siakad_active_ta_id',
  'siakad_active_sem_id',
  'siakad_active_ta_name',
  'ttdKepala_global',
  'ttdMusyrif_global',
  'ttdKepalaSize_global',
  'ttdMusyrifSize_global'
];

const MODULE_DESCRIPTORS = [
  { prefix: 'siakad_offline_tahfiz_detail_', name: 'Tahfiz' },
  { prefix: 'siakad_offline_tasmi_detail_', name: "Tasmi'" },
  { prefix: 'siakad_offline_tahsin_detail_', name: 'Tahsin' },
  { prefix: 'siakad_offline_nilai_tahfiz_v1_rows_', name: 'Tahfiz V1' },
  { prefix: 'siakad_offline_tahfiz_v2_detail_', name: 'Tahfiz V2' },
  { prefix: 'siakad_offline_tasmi_v1_detail_', name: 'Tasmi V1' },
  { prefix: 'siakad_offline_tasmi_v2_detail_', name: 'Tasmi V2' },
  { prefix: 'siakad_offline_tahsin_v1_detail_', name: 'Tahsin V1' },
  { prefix: 'siakad_offline_tahsin_v2_detail_', name: 'Tahsin V2' },
  { prefix: 'siakad_offline_diniyah_data_', name: 'Diniyah' },
  { prefix: 'siakad_offline_keseharian_rekap_', name: 'Keseharian' },
  { prefix: 'siakad_offline_pelanggaran_detail_', name: 'Pelanggaran' }
];

function getStorage(storage) {
  if (storage) return storage;
  if (typeof window !== 'undefined' && window.localStorage) return window.localStorage;
  return null;
}

function safeJsonParse(raw, fallback = null) {
  if (typeof raw !== 'string') return fallback;
  try {
    return JSON.parse(raw);
  } catch {
    return fallback;
  }
}

function isFilledValue(v) {
  return v !== '' && v !== null && v !== undefined;
}

function toOptNumber(val) {
  if (!isFilledValue(val)) return null;
  const n = Number(val);
  return Number.isFinite(n) ? n : null;
}

function countFilledRowsInSheet(parsed, key) {
  if (!parsed || typeof parsed !== 'object') return 0;
  if (key.includes('tahsin_detail_') || key.includes('tahsin_v1_detail_') || key.includes('tahsin_v2_detail_')) {
    const scoreMap = parsed.scoreMap;
    if (!scoreMap || typeof scoreMap !== 'object') return 0;
    return Object.values(scoreMap).filter(isFilledValue).length;
  }
  if (key.includes('diniyah_data_')) {
    const nilaiMap = parsed.nilaiMap;
    if (!nilaiMap || typeof nilaiMap !== 'object') return 0;
    return Object.values(nilaiMap).filter((n) => {
      if (!n || typeof n !== 'object') return false;
      const hasUh = Array.isArray(n.uh_scores) && n.uh_scores.some((v) => Number(v) > 0);
      return hasUh || Number(n.murni_pts) > 0 || n.remidi_pts != null || Number(n.pas) > 0;
    }).length;
  }
  if (Array.isArray(parsed.allRows)) {
    const scoreFields = ['hafalan', 'kelancaran', 'mad', 'tajwid', 'makharijulHuruf'];
    return parsed.allRows.filter((r) => {
      if (r?.skorsByKode && typeof r.skorsByKode === 'object') {
        if (Object.values(r.skorsByKode).some(isFilledValue)) return true;
      }
      return scoreFields.some((f) => isFilledValue(r?.[f]));
    }).length;
  }
  return 0;
}

/**
 * Menginspeksi isi localStorage guru (antrean belum terkirim + cache nilai offline + preferensi TTD).
 */
export function inspectLocalBackup(storage) {
  const store = getStorage(storage);
  if (!store) {
    return {
      queueCount: 0,
      offlineKeyCount: 0,
      scoreSheetCount: 0,
      filledEntriesCount: 0,
      hasSignatureCache: false,
      modules: []
    };
  }

  const rawQueue = safeJsonParse(store.getItem('siakad_sync_queue'), []);
  const queueCount = Array.isArray(rawQueue) ? rawQueue.length : 0;

  let offlineKeyCount = 0;
  let scoreSheetCount = 0;
  let filledEntriesCount = 0;
  const moduleCounts = new Map();

  for (let i = 0; i < store.length; i++) {
    const key = store.key(i);
    if (!key || !key.startsWith('siakad_offline_')) continue;
    offlineKeyCount += 1;

    const desc = MODULE_DESCRIPTORS.find((d) => key.startsWith(d.prefix));
    if (desc) {
      scoreSheetCount += 1;
      const parsed = safeJsonParse(store.getItem(key), null);
      const filled = countFilledRowsInSheet(parsed, key);
      filledEntriesCount += filled;

      const prev = moduleCounts.get(desc.name) || { moduleName: desc.name, sheets: 0, filledRows: 0 };
      prev.sheets += 1;
      prev.filledRows += filled;
      moduleCounts.set(desc.name, prev);
    }
  }

  const hasSignatureCache = Boolean(
    store.getItem('ttdKepala_global') || store.getItem('ttdMusyrif_global')
  );

  return {
    queueCount,
    offlineKeyCount,
    scoreSheetCount,
    filledEntriesCount,
    hasSignatureCache,
    modules: Array.from(moduleCounts.values())
  };
}

/**
 * Membentuk payload JSON portabel dari seluruh data nilai lokal guru.
 */
export function buildLocalBackupSnapshot(storage, meta = {}) {
  const store = getStorage(storage);
  const nowIso = (meta.now instanceof Date ? meta.now : new Date()).toISOString();
  const offlineCache = {};
  const preferences = {};

  if (store) {
    for (let i = 0; i < store.length; i++) {
      const key = store.key(i);
      if (!key || !key.startsWith('siakad_offline_')) continue;
      const raw = store.getItem(key);
      const parsed = safeJsonParse(raw, null);
      offlineCache[key] = parsed !== null ? parsed : raw;
    }

    for (const prefKey of PREF_KEYS) {
      const val = store.getItem(prefKey);
      if (val !== null && val !== undefined && val !== '') {
        preferences[prefKey] = val;
      }
    }
  }

  const rawQueue = store ? safeJsonParse(store.getItem('siakad_sync_queue'), []) : [];
  const syncQueue = Array.isArray(rawQueue) ? rawQueue : [];

  return {
    schema: LOCAL_BACKUP_SCHEMA,
    version: 1,
    exported_at: nowIso,
    origin: meta.origin || '',
    api_url: meta.apiUrl || '',
    guru: {
      email: meta.email || preferences.siakad_remembered_email || '',
      nama: meta.nama || '',
      role: preferences.siakad_role || '',
      sekolah_id: preferences.siakad_active_sekolah_id || '',
      tahun_ajaran_id: preferences.siakad_active_ta_id || '',
      semester_id: preferences.siakad_active_sem_id || ''
    },
    summary: inspectLocalBackup(store),
    sync_queue: syncQueue,
    offline_cache: offlineCache,
    preferences
  };
}

/**
 * Memvalidasi isi file JSON cadangan lokal guru sebelum diimpor.
 */
export function parseLocalBackupSnapshot(rawText) {
  if (typeof rawText !== 'string' || !rawText.trim()) {
    throw new Error('File cadangan kosong atau tidak dapat dibaca.');
  }
  let parsed;
  try {
    parsed = JSON.parse(rawText);
  } catch {
    throw new Error('Format file bukan JSON yang valid.');
  }
  if (!parsed || typeof parsed !== 'object') {
    throw new Error('Struktur cadangan tidak valid.');
  }
  if (
    parsed.schema !== LOCAL_BACKUP_SCHEMA &&
    !Array.isArray(parsed.sync_queue) &&
    typeof parsed.offline_cache !== 'object'
  ) {
    throw new Error('File ini bukan arsip cadangan lokal SIAKAD.');
  }
  return {
    ...parsed,
    sync_queue: Array.isArray(parsed.sync_queue) ? parsed.sync_queue : [],
    offline_cache:
      parsed.offline_cache && typeof parsed.offline_cache === 'object' ? parsed.offline_cache : {},
    preferences:
      parsed.preferences && typeof parsed.preferences === 'object' ? parsed.preferences : {}
  };
}

function remapQueueUrl(url, targetApiUrl) {
  if (typeof url !== 'string' || !targetApiUrl) return url;
  const apiIdx = url.indexOf('/api/');
  if (apiIdx === -1) return url;
  const cleanBase = String(targetApiUrl).replace(/\/+$/, '');
  return `${cleanBase}${url.slice(apiIdx)}`;
}

/**
 * Mengembalikan isi snapshot ke localStorage tanpa menghapus antrean baru yang sudah ada.
 */
export function restoreLocalBackupSnapshot(storage, snapshot, options = {}) {
  const store = getStorage(storage);
  if (!store) {
    throw new Error('Penyimpanan lokal browser tidak tersedia.');
  }

  let restoredOfflineKeys = 0;
  for (const [key, val] of Object.entries(snapshot.offline_cache || {})) {
    if (!key.startsWith('siakad_offline_')) continue;
    const serialized = typeof val === 'string' ? val : JSON.stringify(val);
    store.setItem(key, serialized);
    restoredOfflineKeys += 1;
  }

  let restoredPrefs = 0;
  for (const [key, val] of Object.entries(snapshot.preferences || {})) {
    if (!PREF_KEYS.includes(key) || val == null) continue;
    store.setItem(key, String(val));
    restoredPrefs += 1;
  }

  const currentQueue = safeJsonParse(store.getItem('siakad_sync_queue'), []);
  let mergedQueue = Array.isArray(currentQueue) ? [...currentQueue] : [];
  let mergedQueueItems = 0;

  for (const item of snapshot.sync_queue || []) {
    if (!item || typeof item.url !== 'string' || !item.payload) continue;
    const normalized = {
      ...item,
      id: item.id || `${Date.now()}_${Math.random().toString(36).slice(2, 9)}`,
      url: remapQueueUrl(item.url, options.apiUrl)
    };
    mergedQueue = upsertQueueItem(mergedQueue, normalized, null);
    mergedQueueItems += 1;
  }

  store.setItem('siakad_sync_queue', JSON.stringify(mergedQueue));

  return {
    restoredOfflineKeys,
    restoredPrefs,
    mergedQueueItems,
    totalQueueAfterMerge: mergedQueue.length
  };
}

function resolveSekolahIdForKelas(store, kelasId, fallbackSekolahId) {
  if (store) {
    for (let i = 0; i < store.length; i++) {
      const k = store.key(i);
      if (!k || !k.startsWith('siakad_offline_kelas_')) continue;
      const m = k.match(/^siakad_offline_kelas_(\d+)_/);
      if (!m) continue;
      const list = safeJsonParse(store.getItem(k), []);
      if (Array.isArray(list) && list.some((row) => Number(row?.id) === Number(kelasId))) {
        return Number(m[1]);
      }
    }
    const savedActive = Number(store.getItem('siakad_active_sekolah_id') || 0);
    if (savedActive > 0) return savedActive;
  }
  return Number(fallbackSekolahId) || 0;
}

const QURAN_ROW_SPECS = [
  {
    regex: /^siakad_offline_tahfiz_detail_(\d+)_([a-z0-9_]+?)_(\d*)_(\d*)$/,
    juzPath: 'nilai-tahfiz/juz',
    detailPath: 'nilai-tahfiz/detail',
    sambungPath: 'nilai-tahfiz/sambung-ayat',
    defaultMapel: 'Tahfiz',
    hasTahap: false,
    unified: true
  },
  {
    regex: /^siakad_offline_tasmi_detail_(\d+)_([a-z0-9_]+?)_(\d*)_(\d*)_tahap(\d+)$/,
    juzPath: 'nilai-tasmi/juz',
    detailPath: 'nilai-tasmi/detail',
    defaultMapel: 'Tasmi',
    hasTahap: true,
    unified: true
  },
  {
    regex: /^siakad_offline_nilai_tahfiz_v1_rows_(\d+)_([a-z0-9_]+?)_(\d*)_(\d*)$/,
    juzPath: 'nilai-tahfiz/juz',
    detailPath: 'nilai-tahfiz/detail',
    defaultMapel: 'Tahfiz',
    hasTahap: false,
    fields: [
      ['hafalan', 'skor_hafalan'],
      ['kelancaran', 'skor_kelancaran'],
      ['mad', 'skor_mad'],
      ['tajwid', 'skor_tajwid'],
      ['makharijulHuruf', 'skor_makharijul_huruf']
    ]
  },
  {
    regex: /^siakad_offline_tahfiz_v2_detail_(\d+)_([a-z0-9_]+?)_(\d*)_(\d*)$/,
    juzPath: 'nilai-tahfiz-v2/juz',
    detailPath: 'nilai-tahfiz-v2/detail',
    sambungPath: 'nilai-tahfiz-v2/sambung-ayat',
    defaultMapel: 'Tahfiz',
    hasTahap: false,
    fields: [
      ['kelancaran', 'skor_kelancaran'],
      ['tajwid', 'skor_tajwid'],
      ['makharijulHuruf', 'skor_makharijul_huruf']
    ]
  },
  {
    regex: /^siakad_offline_tasmi_v1_detail_(\d+)_([a-z0-9_]+?)_(\d*)_(\d*)_tahap(\d+)$/,
    juzPath: 'nilai-tasmi/juz',
    detailPath: 'nilai-tasmi/detail',
    defaultMapel: 'Tasmi',
    hasTahap: true,
    fields: [
      ['hafalan', 'skor_hafalan'],
      ['kelancaran', 'skor_kelancaran'],
      ['mad', 'skor_mad'],
      ['tajwid', 'skor_tajwid'],
      ['makharijulHuruf', 'skor_makharijul_huruf']
    ]
  },
  {
    regex: /^siakad_offline_tasmi_v2_detail_(\d+)_([a-z0-9_]+?)_(\d*)_(\d*)_tahap(\d+)$/,
    juzPath: 'nilai-tasmi-v2/juz',
    detailPath: 'nilai-tasmi-v2/detail',
    defaultMapel: 'Ujian Tasmi',
    hasTahap: true,
    fields: [
      ['kelancaran', 'skor_kelancaran'],
      ['tajwid', 'skor_tajwid'],
      ['makharijulHuruf', 'skor_makharijul_huruf']
    ]
  }
];

function extractQuranRequests(cleanApi, key, data) {
  for (const spec of QURAN_ROW_SPECS) {
    const m = key.match(spec.regex);
    if (!m || !data || typeof data !== 'object') continue;

    const siswaId = Number(m[1]);
    const jenisPenilaian = m[2] || 'semester';
    const taId = toOptNumber(m[3]);
    const semId = toOptNumber(m[4]);
    const tahap = spec.hasTahap ? Number(m[5] || data.tahap || 1) : undefined;
    const mataPelajaran = data.lastSavedSummary?.mata_pelajaran || spec.defaultMapel;

    const common = {
      siswa_id: siswaId,
      mata_pelajaran: mataPelajaran,
      jenis_penilaian: jenisPenilaian,
      ...(taId ? { tahun_ajaran_id: taId } : {}),
      ...(semId ? { semester_id: semId } : {}),
      ...(spec.hasTahap ? { tahap } : {})
    };

    const requests = [];
    if (Array.isArray(data.selectedJuz) && data.selectedJuz.length > 0) {
      const sortedJuz = [...data.selectedJuz].map(Number).filter((n) => n > 0).sort((a, b) => a - b);
      if (sortedJuz.length > 0) {
        requests.push({
          url: `${cleanApi}/api/guru/siswa/${siswaId}/${spec.juzPath}`,
          payload: { ...common, juz_yang_diujikan: sortedJuz.join(',') },
          options: { method: 'POST' }
        });
      }
    }

    if (spec.sambungPath && Array.isArray(data.sambungAyatList)) {
      const itemsToPersist = data.sambungAyatList
        .map((item) => {
          const val = toOptNumber(item?.nilai);
          if (val !== null && val >= 1 && val <= 100) {
            return { juz: Number(item.juz), nilai: Math.round(val), predikat: '', keterangan: item.keterangan || '' };
          }
          if (item?.predikat) {
            return { juz: Number(item.juz), nilai: null, predikat: String(item.predikat).trim().toUpperCase(), keterangan: item.keterangan || '' };
          }
          return null;
        })
        .filter(Boolean);

      if (itemsToPersist.length > 0) {
        requests.push({
          url: `${cleanApi}/api/guru/siswa/${siswaId}/${spec.sambungPath}`,
          payload: { ...common, items: itemsToPersist },
          options: { method: 'POST' }
        });
      }
    }

    for (const [idx, row] of (data.allRows || []).entries()) {
      if (!row || !row.namaMateri) continue;
      if (spec.unified || (row.skorsByKode && typeof row.skorsByKode === 'object')) {
        const entries = Object.entries(row.skorsByKode || {}).filter(([, val]) => isFilledValue(val));
        if (entries.length === 0) continue;
        const activeCols = Array.isArray(data.indikators) ? data.indikators : [];
        const idByKode = new Map(activeCols.map((ind) => [ind.kode, ind.id || ind.indikatorId || null]));
        requests.push({
          url: `${cleanApi}/api/guru/siswa/${siswaId}/${spec.detailPath}`,
          payload: {
            ...common,
            nama_materi: row.namaMateri,
            juz: Number(row.juz) || 0,
            urutan: Number(row.urutan) || idx + 1,
            skors: Object.entries(row.skorsByKode || {}).map(([kode, val]) => ({
              indikator_id: idByKode.get(kode) || null,
              kode_indikator: kode,
              skor: toOptNumber(val)
            }))
          },
          options: { method: 'POST' }
        });
        continue;
      }

      const hasAny = spec.fields.some(([jsKey]) => isFilledValue(row[jsKey]));
      if (!hasAny) continue;

      const scorePayload = {};
      for (const [jsKey, apiKey] of spec.fields) {
        scorePayload[apiKey] = toOptNumber(row[jsKey]);
      }

      requests.push({
        url: `${cleanApi}/api/guru/siswa/${siswaId}/${spec.detailPath}`,
        payload: {
          ...common,
          nama_materi: row.namaMateri,
          juz: Number(row.juz) || 0,
          urutan: Number(row.urutan) || idx + 1,
          ...scorePayload
        },
        options: { method: 'POST' }
      });
    }

    return requests;
  }
  return null;
}

function extractTahsinRequests(cleanApi, key, data) {
  const m = key.match(/^siakad_offline_tahsin_(?:(v1|v2)_)?detail_(\d+)_([a-z0-9_]+?)_(\d*)_(\d*)$/);
  if (!m || !data || typeof data !== 'object') return null;

  const isV2 = m[1] === 'v2';
  const siswaId = Number(m[2]);
  const jenisPenilaian = m[3] || 'semester';
  const taId = Number(m[4] || 0);
  const semId = Number(m[5] || 0);
  const selectedJilid = Number(data.selectedJilid || data.headerData?.jilid || 1);
  const detailPath = isV2 ? 'nilai-tahsin-v2/detail' : 'nilai-tahsin/detail';
  const jilidPath = isV2 ? 'nilai-tahsin-v2/jilid' : 'nilai-tahsin/jilid';

  const scoreMap = data.scoreMap && typeof data.scoreMap === 'object' ? data.scoreMap : {};
  const indikators = Array.isArray(data.allIndikators) ? data.allIndikators : [];
  const indikatorByKode = new Map(indikators.map((ind) => [ind.kode, ind]));

  const filledEntries = Object.entries(scoreMap).filter(([, val]) => toOptNumber(val) !== null);
  if (filledEntries.length === 0) return [];

  const requests = [
    {
      url: `${cleanApi}/api/guru/siswa/${siswaId}/${jilidPath}`,
      payload: {
        siswa_id: siswaId,
        tahun_ajaran_id: taId,
        semester_id: semId,
        jenis_penilaian: jenisPenilaian,
        mata_pelajaran: 'Tahsin',
        jilid: selectedJilid
      },
      options: { method: 'POST' }
    }
  ];

  for (const [kode, rawVal] of filledEntries) {
    const ind = indikatorByKode.get(kode) || {};
    requests.push({
      url: `${cleanApi}/api/guru/siswa/${siswaId}/${detailPath}`,
      payload: {
        siswa_id: siswaId,
        tahun_ajaran_id: taId,
        semester_id: semId,
        jenis_penilaian: jenisPenilaian,
        mata_pelajaran: 'Tahsin',
        jilid: Number(ind.jilid) || selectedJilid,
        kode,
        indikator: ind.indikator || kode,
        urutan: Number(ind.urutan) || 1,
        nilai: toOptNumber(rawVal)
      },
      options: { method: 'POST' }
    });
  }

  return requests;
}

function extractDiniyahRequests(cleanApi, store, key, data, fallbackSekolahId) {
  const m = key.match(/^siakad_offline_diniyah_data_(\d+)_(\d+)_(\d*)_(\d*)_(.+)$/);
  if (!m || !data || typeof data !== 'object' || !data.nilaiMap) return null;

  const kelasId = Number(m[1]);
  const mapelId = Number(m[2]);
  const taId = toOptNumber(m[3]);
  const semId = toOptNumber(m[4]);
  const rombel = m[5] || '';
  const sekolahId = Number(data.sekolahId) || resolveSekolahIdForKelas(store, kelasId, fallbackSekolahId);
  if (!sekolahId) return [];

  const requests = [];
  for (const [siswaKey, entry] of Object.entries(data.nilaiMap)) {
    const siswaId = Number(siswaKey);
    if (!siswaId || !entry || typeof entry !== 'object') continue;
    const hasUh = Array.isArray(entry.uh_scores) && entry.uh_scores.some((v) => Number(v) > 0);
    const hasPts = Number(entry.murni_pts) > 0;
    const hasRemidi = entry.remidi_pts !== null && entry.remidi_pts !== undefined;
    const hasPas = Number(entry.pas) > 0;
    if (!hasUh && !hasPts && !hasRemidi && !hasPas) continue;

    requests.push({
      url: `${cleanApi}/api/guru/nilai-diniyah`,
      payload: {
        siswa_id: siswaId,
        sekolah_id: sekolahId,
        kelas_id: kelasId,
        rombel,
        mapel_diniyah_id: mapelId,
        ...(taId ? { tahun_ajaran_id: taId } : {}),
        ...(semId ? { semester_id: semId } : {}),
        update_uh: hasUh,
        ...(hasUh ? { uh_scores: entry.uh_scores } : {}),
        update_murni_pts: hasPts,
        ...(hasPts ? { murni_pts: Number(entry.murni_pts) } : {}),
        update_remidi: hasRemidi,
        ...(hasRemidi ? { remidi_pts: Number(entry.remidi_pts) } : {}),
        update_pas: hasPas,
        ...(hasPas ? { pas: Number(entry.pas) } : {})
      },
      options: { method: 'POST' }
    });
  }
  return requests;
}

/**
 * Mengubah brankas cache offline (siakad_offline_*) menjadi daftar request POST
 * yang siap dimasukkan ke antrean syncManager untuk pemulihan darurat ke server.
 */
export function buildQueueRequestsFromOfflineCache(storage, { apiUrl, fallbackSekolahId = 0 } = {}) {
  const store = getStorage(storage);
  if (!store) return [];

  const cleanApi = String(apiUrl || 'http://localhost:8080').replace(/\/+$/, '');
  const requests = [];

  for (let i = 0; i < store.length; i++) {
    const key = store.key(i);
    if (!key || !key.startsWith('siakad_offline_')) continue;
    const data = safeJsonParse(store.getItem(key), null);
    if (!data) continue;

    const quranReqs = extractQuranRequests(cleanApi, key, data);
    if (quranReqs) {
      requests.push(...quranReqs);
      continue;
    }

    const tahsinReqs = extractTahsinRequests(cleanApi, key, data);
    if (tahsinReqs) {
      requests.push(...tahsinReqs);
      continue;
    }

    const diniyahReqs = extractDiniyahRequests(cleanApi, store, key, data, fallbackSekolahId);
    if (diniyahReqs) {
      requests.push(...diniyahReqs);
    }
  }

  return requests;
}

/**
 * Mengunduh objek sebagai file JSON di browser.
 */
export function triggerJsonDownload(filename, payloadObj) {
  if (typeof window === 'undefined' || typeof document === 'undefined') return false;
  const blob = new Blob([JSON.stringify(payloadObj, null, 2)], {
    type: 'application/json;charset=utf-8'
  });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement('a');
  anchor.href = url;
  anchor.download = filename;
  anchor.style.display = 'none';
  document.body.appendChild(anchor);
  anchor.click();
  document.body.removeChild(anchor);
  setTimeout(() => URL.revokeObjectURL(url), 1000);
  return true;
}
