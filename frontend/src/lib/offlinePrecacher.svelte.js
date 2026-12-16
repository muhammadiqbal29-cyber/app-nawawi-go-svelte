import { guruState } from './guruState.svelte.js';
import { SvelteMap, SvelteSet, SvelteURLSearchParams } from 'svelte/reactivity';
import { hasScoredSambungAyat } from './components/rapor/raporUtils.js';
import { getTahfizStudentStatus } from './components/guru/tahfizSyncHelpers.js';
import { safeSetOfflineCache } from './offlineCacheStorage.js';
import { syncManager } from './syncManager.svelte.js';
import {
  peekTahfizMasterConfig,
  primeTahfizMasterConfig
} from './components/guru/alquranMasterCache.js';
import {
  buildEmptySurahRow,
  mapDetailToSurahRow,
  normalizeIndicatorList,
  normalizeSambungAyatItems
} from './components/guru/alquranSheetUtils.js';

const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
const PRECACHE_COOLDOWN_MS = 6 * 60 * 60 * 1000;

export const precacheState = $state({
  isPrecaching: false,
  progress: 0,
  total: 0,
  label: ''
});

// Melacak kombinasi jenjang+periode yang sudah diunduh di sesi ini
const precachedSet = new SvelteSet();
let quotaExceededFlag = false;

function getPrecacheSessionStorageKey(sessionKey) {
  return `siakad_precache_done_${sessionKey}`;
}

function hasRecentPrecache(sessionKey) {
  if (precachedSet.has(sessionKey)) return true;
  if (typeof window === 'undefined' || !window.localStorage) return false;
  try {
    const raw = localStorage.getItem(getPrecacheSessionStorageKey(sessionKey));
    if (!raw) return false;
    const ts = Number(raw);
    if (!Number.isFinite(ts)) return false;
    if (Date.now() - ts < PRECACHE_COOLDOWN_MS) {
      precachedSet.add(sessionKey);
      return true;
    }
  } catch {
    return false;
  }
  return false;
}

function markPrecacheComplete(sessionKey) {
  precachedSet.add(sessionKey);
  if (typeof window === 'undefined' || !window.localStorage) return;
  try {
    localStorage.setItem(getPrecacheSessionStorageKey(sessionKey), String(Date.now()));
  } catch {
    // Abaikan jika localStorage tidak tersedia
  }
}

export function clearPrecacheMemory() {
  precachedSet.clear();
  if (typeof window === 'undefined' || !window.localStorage) return;
  try {
    for (let i = window.localStorage.length - 1; i >= 0; i--) {
      const k = window.localStorage.key(i);
      if (k && k.startsWith('siakad_precache_done_')) {
        window.localStorage.removeItem(k);
      }
    }
  } catch {
    // Abaikan jika sessionStorage tidak tersedia
  }
}

function safeParseJson(raw, fallback = null) {
  if (!raw || typeof raw !== 'string') return fallback;
  try {
    return JSON.parse(raw);
  } catch {
    return fallback;
  }
}

function safeSetLocalStorage(key, value) {
  if (typeof window === 'undefined' || quotaExceededFlag) return false;
  const saved = safeSetOfflineCache(key, value);
  if (!saved) quotaExceededFlag = true;
  return saved;
}

async function fetchWithRetry(url, options = {}, retries = 1) {
  if (typeof navigator !== 'undefined' && navigator.onLine === false) {
    return { ok: false, offline: true, status: 0, data: null };
  }

  for (let i = 0; i <= retries; i++) {
    const controller = typeof AbortController !== 'undefined' ? new AbortController() : null;
    const timeoutId = controller ? setTimeout(() => controller.abort(), 15000) : null;
    try {
      const res = await fetch(url, {
        ...options,
        credentials: 'include',
        signal: controller ? controller.signal : undefined
      });
      if (timeoutId) clearTimeout(timeoutId);

      if (res.ok) {
        try {
          const json = await res.json();
          return { ok: true, status: res.status, data: json };
        } catch {
          return { ok: false, status: res.status, data: null };
        }
      }
      if (res.status === 401 || res.status === 403 || res.status === 404) {
        return { ok: false, status: res.status, data: null };
      }
      if (res.status === 429) {
        await new Promise((resolve) => setTimeout(resolve, 3000));
        return { ok: false, status: 429, data: null };
      }
    } catch {
      if (timeoutId) clearTimeout(timeoutId);
      if (typeof navigator !== 'undefined' && navigator.onLine === false) {
        return { ok: false, offline: true, status: 0, data: null };
      }
    }
    if (i < retries) {
      await new Promise((resolve) => setTimeout(resolve, 400 * (i + 1)));
    }
  }
  return { ok: false, status: 0, data: null };
}

function resolvePrecacheScope(currentPath = '') {
  const path = String(currentPath || '');
  if (
    path.includes('/guru/input-nilai/tahfiz') ||
    path.includes('/guru/input-nilai/tasmi') ||
    path.includes('/guru/input-nilai/tahsin') ||
    path.includes('/guru/input-nilai/kelulusan') ||
    path.includes('/guru/rapor/ujian-tahfiz') ||
    path.includes('/guru/rapor/tasmi') ||
    path.includes('/guru/rapor/tahsin') ||
    path.includes('/guru/rapor/kelulusan')
  ) {
    return 'alquran';
  }
  if (path.includes('/guru/input-nilai/diniyah') || path.includes('/guru/rapor/diniyah')) {
    return 'diniyah';
  }
  if (path.includes('/guru/input-nilai/keseharian') || path.includes('/guru/rapor/keseharian')) {
    return 'keseharian';
  }
  return 'all';
}

async function waitWhileSyncActive(maxCycles = 12) {
  for (let i = 0; i < maxCycles; i++) {
    if (!syncManager.isSyncing && syncManager.queue.length === 0) return;
    await new Promise((r) => setTimeout(r, 250));
  }
}

export async function startPrecache(currentPath = '') {
  if (precacheState.isPrecaching) return;
  if (!guruState.activeSekolahId || !guruState.activeTahunId || !guruState.activeSemesterId) return;
  if (typeof navigator !== 'undefined' && navigator.onLine === false) return;

  const sekolahId = guruState.activeSekolahId;
  const taId = guruState.activeTahunId;
  const semId = guruState.activeSemesterId;
  const akses = guruState.aksesMap[sekolahId] || [];

  if (akses.length === 0) return;

  const resolvedPath =
    currentPath || (typeof window !== 'undefined' ? window.location.pathname : '');
  const scope = resolvePrecacheScope(resolvedPath);
  const fullKey = `${sekolahId}_${taId}_${semId}`;
  const sessionKey = scope === 'all' ? fullKey : `${fullKey}_${scope}`;
  if (hasRecentPrecache(fullKey) || hasRecentPrecache(sessionKey)) {
    return;
  }

  quotaExceededFlag = false;
  precacheState.isPrecaching = true;
  precacheState.progress = 0;
  precacheState.total = 100;
  precacheState.label = 'Menyiapkan...';

  // Jitter acak ringan agar >10 guru login bersamaan tidak menembak precache serentak di milidetik yang sama
  const jitterMs = 1200 + Math.floor(Math.random() * 2000);
  await new Promise((r) => setTimeout(r, jitterMs));
  if (
    guruState.activeSekolahId !== sekolahId ||
    (typeof navigator !== 'undefined' && navigator.onLine === false)
  ) {
    precacheState.isPrecaching = false;
    return;
  }

  const tasks = [];
  let hadAuthError = false;
  let hadNetworkSuccess = false;

  async function safeFetch(url) {
    await waitWhileSyncActive();
    const res = await fetchWithRetry(url);
    if (res.status === 401) {
      hadAuthError = true;
    }
    if (res.ok) {
      hadNetworkSuccess = true;
    }
    return res;
  }

  const includeAlquran = scope === 'all' || scope === 'alquran';
  const includeDiniyah = scope === 'all' || scope === 'diniyah';
  const includeKeseharian = scope === 'all' || scope === 'keseharian';

  try {
    async function loadMateriData() {
      const peeked = peekTahfizMasterConfig({
        apiUrl,
        sekolahId,
        tahunAjaranId: taId,
        semesterId: semId,
        isKelulusanMateri: false
      });
      if (Array.isArray(peeked.materiData) && peeked.materiData.length > 0) {
        return peeked.materiData;
      }
      const cacheKey = `siakad_offline_materi_tahfiz_${sekolahId}_${taId}_${semId || 'active'}`;
      const res = await safeFetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/materi-tahfiz?tahun_ajaran_id=${taId}${semId ? `&semester_id=${semId}` : ''}`);
      if (res.ok && Array.isArray(res.data)) {
        safeSetLocalStorage(cacheKey, JSON.stringify(res.data), taId, semId);
        primeTahfizMasterConfig({
          apiUrl,
          sekolahId,
          tahunAjaranId: taId,
          semesterId: semId,
          isKelulusanMateri: false,
          materiData: res.data
        });
        return res.data;
      }
      if (typeof window !== 'undefined') {
        const parsed = safeParseJson(localStorage.getItem(cacheKey), null);
        if (Array.isArray(parsed) && parsed.length > 0) {
          return parsed;
        }
      }
      return [];
    }

    // Prioritas 1: Tahsin, Tasmi', Tahfiz terlebih dahulu
    // 1a. Tahsin Precaching
    if (
      includeAlquran &&
      (akses.includes('input_tahsin') || akses.includes('input_tahsin_v2') || akses.includes('paket_alquran'))
    ) {
      tasks.push(async () => {
        precacheState.label = 'Mengunduh Kelas Tahsin...';
        const paramsKls = new SvelteURLSearchParams({
          jenis_penilaian: 'semester',
          tahun_ajaran_id: String(taId),
          semester_id: String(semId),
          mata_pelajaran: 'Tahsin'
        });
        const klsRes = await safeFetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/kelas?${paramsKls.toString()}`);
        const kelasList = klsRes.ok && Array.isArray(klsRes.data) ? klsRes.data : [];
        if (kelasList.length > 0) {
          safeSetLocalStorage(
            `siakad_offline_kelas_${sekolahId}_${taId}_${semId}_tahsin`,
            JSON.stringify(kelasList),
            taId,
            semId
          );
        }
        precacheState.progress += 5;
      });
    }

    // 1b. Tasmi Precaching (ringkas: daftar kelas + status)
    if (
      includeAlquran &&
      (akses.includes('input_tasmi') || akses.includes('input_tasmi_v2') || akses.includes('paket_alquran'))
    ) {
      tasks.push(async () => {
        precacheState.label = 'Mengunduh Kelas Tasmi...';
        const paramsKls = new SvelteURLSearchParams({
          jenis_penilaian: 'semester',
          tahun_ajaran_id: String(taId),
          semester_id: String(semId),
          mata_pelajaran: 'Ujian Tasmi'
        });
        const klsRes = await safeFetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/kelas?${paramsKls.toString()}`);
        const kelasList = klsRes.ok && Array.isArray(klsRes.data) ? klsRes.data : [];
        if (kelasList.length === 0) return;

        safeSetLocalStorage(
          `siakad_offline_kelas_${sekolahId}_${taId}_${semId}_tasmi`,
          JSON.stringify(kelasList),
          taId,
          semId
        );

        for (const kls of kelasList) {
          if (guruState.activeSekolahId !== sekolahId || hadAuthError) return;
          const rombelKey = kls.rombel || '__kosong__';
          const p = new SvelteURLSearchParams({
            mata_pelajaran: 'Ujian Tasmi',
            jenis_penilaian: 'semester',
            rombel: rombelKey,
            tahun_ajaran_id: String(taId),
            semester_id: String(semId)
          });
          const dataSiswaRes = await safeFetch(`${apiUrl}/api/guru/kelas/${kls.id}/nilai?${p.toString()}`);
          if (dataSiswaRes.ok && dataSiswaRes.data) {
            const siswaList = (dataSiswaRes.data.siswa || []).map((s) => ({
              id: s.siswa_id,
              nama: s.nama_lengkap || '-',
              nisn: s.nisn || '-'
            }));
            const nilaiMap = dataSiswaRes.data.nilai_map || {};
            const cacheKey = `siakad_offline_tasmi_kelas_${kls.id}_${rombelKey}_semester_${taId}_${semId}`;
            safeSetLocalStorage(cacheKey, JSON.stringify({ siswaList, nilaiMap }), taId, semId);
          }
          precacheState.progress += 4;
          await new Promise((r) => setTimeout(r, 150));
        }
      });
    }

    // 1c. Tahfiz Precaching (1 request masal per rombel kelas - terpadu)
    if (
      includeAlquran &&
      (akses.includes('input_tahfiz') || akses.includes('input_tahfiz_v2') || akses.includes('paket_alquran'))
    ) {
      tasks.push(async () => {
        precacheState.label = 'Mengunduh Kelas Tahfiz...';
        const paramsKls = new SvelteURLSearchParams({
          jenis_penilaian: 'semester',
          tahun_ajaran_id: String(taId),
          semester_id: String(semId),
          mata_pelajaran: 'Tahfiz'
        });
        const klsRes = await safeFetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/kelas?${paramsKls.toString()}`);
        const kelasList = klsRes.ok && Array.isArray(klsRes.data) ? klsRes.data : [];
        if (kelasList.length === 0) return;

        safeSetLocalStorage(
          `siakad_offline_kelas_${sekolahId}_${taId}_${semId}_tahfiz`,
          JSON.stringify(kelasList),
          taId,
          semId
        );

        const peeked = peekTahfizMasterConfig({
          apiUrl,
          sekolahId,
          tahunAjaranId: taId,
          semesterId: semId,
          isKelulusanMateri: false
        });
        let indData = peeked.indData;
        if (!indData) {
          const indRes = await safeFetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/tahfiz/indikator?aktif=true&tahun_ajaran_id=${taId}${semId ? `&semester_id=${semId}` : ''}`);
          if (indRes.ok && indRes.data) {
            indData = indRes.data;
            primeTahfizMasterConfig({
              apiUrl,
              sekolahId,
              tahunAjaranId: taId,
              semesterId: semId,
              isKelulusanMateri: false,
              indData
            });
          }
        }
        const activeCols = normalizeIndicatorList(indData?.indikator);
        const rawInds = Array.isArray(indData?.indikator) ? indData.indikator : [];
        if (rawInds.length > 0) {
          safeSetLocalStorage(`siakad_offline_indikator_tahfiz_${sekolahId}_${taId}_${semId || 'active'}`, JSON.stringify(rawInds), taId, semId);
        }
        const aktifSambungAyat = Boolean(indData?.aktif_sambung_ayat);
        const materiData = await loadMateriData();

        for (const kls of kelasList) {
          if (guruState.activeSekolahId !== sekolahId || hadAuthError) return;
          const rombelKey = kls.rombel || '__kosong__';
          const p = new SvelteURLSearchParams({
            mata_pelajaran: 'Tahfiz',
            jenis_penilaian: 'semester',
            rombel: rombelKey,
            tahun_ajaran_id: String(taId),
            semester_id: String(semId)
          });
          const masalRes = await safeFetch(`${apiUrl}/api/guru/kelas/${kls.id}/tahfiz-masal?${p.toString()}`);
          if (masalRes.ok && Array.isArray(masalRes.data)) {
            const siswaList = masalRes.data.map((item) => {
              const s = item.siswa || {};
              const statusNilai = getTahfizStudentStatus(item.details, item.sambung_ayat, item.nilai);
              return {
                id: s.id || s.siswa_id,
                nama: s.nama_lengkap || s.nama || '-',
                nisn: s.nisn || '-',
                statusNilai,
                sudahDinilai: statusNilai === 'graded',
                nilai: item.nilai || null
              };
            });
            safeSetLocalStorage(
              `siakad_offline_tahfiz_kelas_${kls.id}_${rombelKey}_semester_${taId}_${semId}`,
              JSON.stringify(siswaList),
              taId,
              semId
            );

            // Hanya cache row detail untuk siswa yang sudah memiliki progres/pilihan juz agar hemat ruang
            if (materiData.length > 0 && !quotaExceededFlag) {
              for (const item of masalRes.data) {
                const s = item.siswa || {};
                const sId = s.id || s.siswa_id;
                const hasData =
                  Boolean(item.nilai?.juz_yang_diujikan) ||
                  (Array.isArray(item.details) && item.details.length > 0) ||
                  hasScoredSambungAyat(item.sambung_ayat);
                if (!sId || !hasData) continue;

                const detailMap = new SvelteMap((item.details || []).map((d) => [d.nama_materi, d]));
                const allRows = materiData.map((m) => {
                  const baseRow = buildEmptySurahRow(m, activeCols);
                  return mapDetailToSurahRow(baseRow, detailMap.get(m.nama_materi), activeCols);
                });
                const selectedJuz = item.nilai?.juz_yang_diujikan
                  ? item.nilai.juz_yang_diujikan
                      .split(',')
                      .map((x) => parseInt(x.trim(), 10))
                      .filter((n) => !Number.isNaN(n))
                  : [];
                const rows = selectedJuz.length > 0 ? allRows.filter((r) => selectedJuz.includes(r.juz)) : [];
                const detailCacheKey = `siakad_offline_tahfiz_detail_${sId}_semester_${taId}_${semId}`;
                safeSetLocalStorage(
                  detailCacheKey,
                  JSON.stringify({
                    allRows,
                    rows,
                    selectedJuz,
                    indikators: rawInds,
                    aktifSambungAyat,
                    lastSavedSummary: item.nilai || null,
                    showJuzSelection: selectedJuz.length === 0,
                    sambungAyatList: normalizeSambungAyatItems(item.sambung_ayat || [])
                  }),
                  taId,
                  semId
                );
              }
            }
          }
          precacheState.progress += 5;
          await new Promise((r) => setTimeout(r, 150));
        }
      });
    }

    // Prioritas 2: Keseharian & Diniyah (dilewati otomatis saat guru sedang berada di rute Paket Al-Qur'an)
    if (includeKeseharian && akses.includes('rapor_keseharian')) {
      tasks.push(async () => {
        precacheState.label = 'Mengunduh Kelas Keseharian...';
        const klsRes = await safeFetch(
          `${apiUrl}/api/guru/sekolah/${sekolahId}/kelas?tahun_ajaran_id=${taId}&semester_id=${semId}`
        );
        const kelasList = klsRes.ok && Array.isArray(klsRes.data) ? klsRes.data : [];
        if (kelasList.length === 0) return;

        safeSetLocalStorage(`siakad_offline_kelas_${sekolahId}_${taId}_${semId}`, JSON.stringify(kelasList), taId, semId);
        const indRes = await safeFetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/keseharian/indikator`);
        const indikatorList = indRes.ok && Array.isArray(indRes.data?.data) ? indRes.data.data : [];
        if (indikatorList.length > 0) {
          safeSetLocalStorage(
            `siakad_offline_keseharian_indikator_${sekolahId}`,
            JSON.stringify(indikatorList),
            taId,
            semId
          );
          const firstIndikatorId = indikatorList[0].id;
          for (const kls of kelasList) {
            if (guruState.activeSekolahId !== sekolahId || hadAuthError) return;
            const rombelKey = kls.rombel || '__kosong__';
            const params = new SvelteURLSearchParams({
              sekolah_id: String(sekolahId),
              indikator_id: String(firstIndikatorId),
              tahun_ajaran_id: String(taId),
              semester_id: String(semId),
              rombel: rombelKey
            });
            const rekapRes = await safeFetch(
              `${apiUrl}/api/guru/kelas/${kls.id}/keseharian/rekap?${params.toString()}`
            );
            if (rekapRes.ok && rekapRes.data?.data) {
              const map = {};
              for (const r of rekapRes.data.data.rekap || []) {
                map[r.siswa_id] = {
                  id: r.id,
                  total_sesi: r.total_sesi,
                  hadir_sesi: r.hadir_sesi,
                  poin_murni: r.poin_murni,
                  poin_penyesuaian: r.poin_penyesuaian,
                  poin_akhir: r.poin_akhir,
                  saving: false
                };
              }
              safeSetLocalStorage(
                `siakad_offline_keseharian_rekap_${kls.id}_${firstIndikatorId}_${taId}_${semId}_${rombelKey}`,
                JSON.stringify({ siswaData: rekapRes.data.data.siswa || [], rekapData: map }),
                taId,
                semId
              );
            }
            precacheState.progress += 2;
            await new Promise((r) => setTimeout(r, 180));
          }
        }
      });
    }

    if (includeDiniyah && akses.includes('input_diniyah')) {
      tasks.push(async () => {
        precacheState.label = 'Mengunduh Kelas Diniyah...';
        const urlKls = `${apiUrl}/api/guru/sekolah/${sekolahId}/kelas?tahun_ajaran_id=${taId}&semester_id=${semId}`;
        const klsRes = await safeFetch(urlKls);
        const kelasList = klsRes.ok && Array.isArray(klsRes.data) ? klsRes.data : [];
        if (kelasList.length === 0) return;

        safeSetLocalStorage(`siakad_offline_kelas_${sekolahId}_${taId}_${semId}`, JSON.stringify(kelasList), taId, semId);

        for (const kls of kelasList) {
          if (guruState.activeSekolahId !== sekolahId || hadAuthError) return;
          const rombelKey = kls.rombel || '__kosong__';
          const mapelRes = await safeFetch(
            `${apiUrl}/api/guru/sekolah/${sekolahId}/mapel-diniyah?kelas_id=${kls.id}&rombel=${encodeURIComponent(rombelKey)}`
          );
          const mapelData = mapelRes.ok && Array.isArray(mapelRes.data) ? mapelRes.data : [];
          if (mapelData.length > 0) {
            safeSetLocalStorage(
              `siakad_offline_diniyah_mapel_kelas_${kls.id}_${rombelKey}`,
              JSON.stringify(mapelData),
              taId,
              semId
            );
            for (const mapel of mapelData) {
              if (guruState.activeSekolahId !== sekolahId || hadAuthError) return;
              const params = new SvelteURLSearchParams({
                rombel: rombelKey,
                tahun_ajaran_id: String(taId),
                semester_id: String(semId),
                mapel_diniyah_id: String(mapel.id)
              });
              const dataSiswaRes = await safeFetch(
                `${apiUrl}/api/guru/kelas/${kls.id}/nilai-diniyah?${params.toString()}`
              );
              if (dataSiswaRes.ok && dataSiswaRes.data) {
                safeSetLocalStorage(
                  `siakad_offline_diniyah_data_${kls.id}_${mapel.id}_${taId}_${semId}_${rombelKey}`,
                  JSON.stringify({
                    siswaList: dataSiswaRes.data.siswa || [],
                    nilaiMap: dataSiswaRes.data.nilai_map || {}
                  }),
                  taId,
                  semId
                );
              }
              precacheState.progress += 1;
              await new Promise((r) => setTimeout(r, 180));
            }
          }
        }
      });
    }

    if (tasks.length === 0) {
      precacheState.isPrecaching = false;
      return;
    }

    precacheState.total = Math.max(100, tasks.length * 40);

    for (const task of tasks) {
      if (guruState.activeSekolahId !== sekolahId || hadAuthError) break;
      try {
        await task();
      } catch (taskErr) {
        console.warn('[Precacher] Task dilewati karena error:', taskErr);
      }
    }

    if (hadAuthError) {
      precacheState.label = 'Sesi habis';
    } else if (!hadNetworkSuccess && typeof navigator !== 'undefined' && navigator.onLine === false) {
      precacheState.label = 'Mode Offline';
    } else if (guruState.activeSekolahId === sekolahId) {
      precacheState.label = 'Selesai!';
      precacheState.progress = precacheState.total;
      markPrecacheComplete(sessionKey);
    }
  } catch (err) {
    console.error('Error precaching data:', err);
    precacheState.label = 'Gagal Mengunduh';
  } finally {
    setTimeout(() => {
      precacheState.isPrecaching = false;
    }, 2500);
  }
}
