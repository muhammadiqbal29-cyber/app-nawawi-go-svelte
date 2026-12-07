import { guruState } from './guruState.svelte.js';
import { SvelteMap, SvelteSet, SvelteURLSearchParams } from 'svelte/reactivity';
import { hasScoredSambungAyat } from './components/rapor/raporUtils.js';
import { getTahfizStudentStatus } from './components/guru/tahfizSyncHelpers.js';
import {
  buildEmptySurahRow,
  mapDetailToSurahRow,
  normalizeIndicatorList,
  normalizeSambungAyatItems
} from './components/guru/alquranSheetUtils.js';

const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
const PRECACHE_COOLDOWN_MS = 10 * 60 * 1000;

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
  if (typeof window === 'undefined' || !window.sessionStorage) return false;
  try {
    const raw = window.sessionStorage.getItem(getPrecacheSessionStorageKey(sessionKey));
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
  if (typeof window === 'undefined' || !window.sessionStorage) return;
  try {
    window.sessionStorage.setItem(getPrecacheSessionStorageKey(sessionKey), String(Date.now()));
  } catch {
    // Abaikan jika sessionStorage tidak tersedia
  }
}

export function clearPrecacheMemory() {
  precachedSet.clear();
  if (typeof window === 'undefined' || !window.sessionStorage) return;
  try {
    for (let i = window.sessionStorage.length - 1; i >= 0; i--) {
      const k = window.sessionStorage.key(i);
      if (k && k.startsWith('siakad_precache_done_')) {
        window.sessionStorage.removeItem(k);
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

function purgeOldDetailCaches(keepTaId, keepSemId) {
  if (typeof window === 'undefined') return 0;
  let removed = 0;
  const studentPrefixes = [
    'siakad_offline_nilai_tahfiz_',
    'siakad_offline_tahfiz_v2_detail_',
    'siakad_offline_tasmi_v1_detail_',
    'siakad_offline_tasmi_v2_detail_',
    'siakad_offline_diniyah_kelas_'
  ];
  const currentPeriodSuffix = `_${keepTaId}_${keepSemId}`;
  for (let i = localStorage.length - 1; i >= 0; i--) {
    const key = localStorage.key(i);
    if (!key) continue;
    if (studentPrefixes.some((p) => key.startsWith(p))) {
      // Hapus key lama tanpa suffix periode aktif atau data detail berlebih saat ruang hampir penuh
      if (!key.includes(currentPeriodSuffix) || removed > 10) {
        localStorage.removeItem(key);
        removed++;
      }
    }
  }
  if (removed === 0) {
    for (let i = localStorage.length - 1; i >= 0; i--) {
      const key = localStorage.key(i);
      if (key && studentPrefixes.some((p) => key.startsWith(p))) {
        localStorage.removeItem(key);
        removed++;
      }
    }
  }
  return removed;
}

function safeSetLocalStorage(key, value, taId, semId) {
  if (typeof window === 'undefined' || quotaExceededFlag) return false;
  try {
    localStorage.setItem(key, value);
    return true;
  } catch (err) {
    if (err && (err.name === 'QuotaExceededError' || err.code === 22 || err.code === 1014)) {
      const freed = purgeOldDetailCaches(taId, semId);
      if (freed > 0) {
        try {
          localStorage.setItem(key, value);
          return true;
        } catch {
          quotaExceededFlag = true;
          return false;
        }
      }
      quotaExceededFlag = true;
      return false;
    }
    return false;
  }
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

export async function startPrecache() {
  if (precacheState.isPrecaching) return;
  if (!guruState.activeSekolahId || !guruState.activeTahunId || !guruState.activeSemesterId) return;
  if (typeof navigator !== 'undefined' && navigator.onLine === false) return;

  const sekolahId = guruState.activeSekolahId;
  const taId = guruState.activeTahunId;
  const semId = guruState.activeSemesterId;
  const akses = guruState.aksesMap[sekolahId] || [];

  if (akses.length === 0) return;

  const sessionKey = `${sekolahId}_${taId}_${semId}`;
  if (hasRecentPrecache(sessionKey)) {
    return;
  }

  quotaExceededFlag = false;
  precacheState.isPrecaching = true;
  precacheState.progress = 0;
  precacheState.total = 100;
  precacheState.label = 'Menyiapkan...';

  const tasks = [];
  let hadAuthError = false;
  let hadNetworkSuccess = false;

  async function safeFetch(url) {
    const res = await fetchWithRetry(url);
    if (res.status === 401) {
      hadAuthError = true;
    }
    if (res.ok) {
      hadNetworkSuccess = true;
    }
    return res;
  }

  try {
    async function loadMateriData() {
      const cacheKey = `siakad_offline_materi_tahfiz_${sekolahId}_${taId}`;
      const res = await safeFetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/materi-tahfiz?tahun_ajaran_id=${taId}`);
      if (res.ok && Array.isArray(res.data)) {
        safeSetLocalStorage(cacheKey, JSON.stringify(res.data), taId, semId);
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

    // 1. Diniyah Precaching
    if (akses.includes('input_diniyah')) {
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
                mata_pelajaran_id: String(mapel.id),
                tahun_ajaran_id: String(taId),
                semester_id: String(semId)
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
              await new Promise((r) => setTimeout(r, 120));
            }
          }
        }
      });
    }

    // 2. Keseharian Precaching (pakai rute indikator & rekap yang valid)
    if (akses.includes('rapor_keseharian')) {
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
            await new Promise((r) => setTimeout(r, 120));
          }
        }
      });
    }

    // 3. Tahfiz Precaching (1 request masal per rombel kelas - terpadu)
    if (akses.includes('input_tahfiz') || akses.includes('input_tahfiz_v2') || akses.includes('paket_alquran')) {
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

        const indRes = await safeFetch(`${apiUrl}/api/guru/sekolah/${sekolahId}/tahfiz/indikator?aktif=true&tahun_ajaran_id=${taId}`);
        const activeCols = normalizeIndicatorList(indRes.ok ? indRes.data?.indikator : []);
        const rawInds = indRes.ok && Array.isArray(indRes.data?.indikator) ? indRes.data.indikator : [];
        if (rawInds.length > 0) {
          safeSetLocalStorage(`siakad_offline_indikator_tahfiz_${sekolahId}_${taId}`, JSON.stringify(rawInds), taId, semId);
        }
        const aktifSambungAyat = Boolean(indRes.ok && indRes.data?.aktif_sambung_ayat);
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
          await new Promise((r) => setTimeout(r, 120));
        }
      });
    }

    // 4. Tasmi Precaching (ringkas: daftar kelas + status)
    if (akses.includes('input_tasmi') || akses.includes('input_tasmi_v2') || akses.includes('paket_alquran')) {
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
          await new Promise((r) => setTimeout(r, 120));
        }
      });
    }

    // 5. Tahsin Precaching
    if (akses.includes('input_tahsin') || akses.includes('input_tahsin_v2') || akses.includes('paket_alquran')) {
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
