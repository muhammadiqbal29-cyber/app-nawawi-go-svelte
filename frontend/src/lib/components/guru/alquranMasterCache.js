const MASTER_CACHE_TTL_MS = 5 * 60 * 1000;

const materiCache = new Map();
const indikatorCache = new Map();
const materiInflight = new Map();
const indikatorInflight = new Map();

function getFreshCached(map, key) {
  const entry = map.get(key);
  if (!entry) return null;
  if (Date.now() - entry.ts > MASTER_CACHE_TTL_MS) {
    map.delete(key);
    return null;
  }
  return entry.data;
}

async function fetchWithInflight(cacheMap, inflightMap, key, fetcher, shouldCache) {
  const cached = getFreshCached(cacheMap, key);
  if (cached !== null) {
    return { data: cached, fromCache: true };
  }

  let promise = inflightMap.get(key);
  if (!promise) {
    promise = (async () => {
      const result = await fetcher();
      if (shouldCache(result)) {
        cacheMap.set(key, { data: result, ts: Date.now() });
      }
      return result;
    })().finally(() => {
      inflightMap.delete(key);
    });
    inflightMap.set(key, promise);
  }

  const data = await promise;
  return { data, fromCache: false };
}

/**
 * Fetch static school+year Tahfiz materi & active indicator config with short-lived
 * in-memory caching and inflight dedup across sequential student grading screens.
 */
export async function fetchTahfizMasterConfig({
  apiUrl,
  sekolahId,
  tahunAjaranId,
  semesterId = 0,
  isKelulusanMateri = false
}) {
  const taScope = tahunAjaranId || 'active';
  const semScope = semesterId || 'active';
  const periodQsParts = [];
  if (tahunAjaranId) periodQsParts.push(`tahun_ajaran_id=${tahunAjaranId}`);
  if (semesterId) periodQsParts.push(`semester_id=${semesterId}`);
  const periodQs = periodQsParts.length > 0 ? `&${periodQsParts.join('&')}` : '';
  const materiUrl = isKelulusanMateri
    ? `${apiUrl}/api/guru/sekolah/${sekolahId}/materi-tahfiz?jenis_penilaian=kelulusan${periodQs}`
    : `${apiUrl}/api/guru/sekolah/${sekolahId}/materi-tahfiz${periodQsParts.length > 0 ? `?${periodQsParts.join('&')}` : ''}`;
  const indUrl = `${apiUrl}/api/guru/sekolah/${sekolahId}/tahfiz/indikator?aktif=true${periodQs}`;

  const materiKey = `${apiUrl}|${sekolahId}|${taScope}|${semScope}|${isKelulusanMateri ? 'kelulusan' : 'semester'}`;
  const indKey = `${apiUrl}|${sekolahId}|${taScope}|${semScope}`;

  const [materiResult, indResult] = await Promise.all([
    fetchWithInflight(
      materiCache,
      materiInflight,
      materiKey,
      async () => {
        const res = await fetch(materiUrl, { credentials: 'include' });
        if (!res.ok) {
          const body = await res.json().catch(() => ({}));
          throw new Error(body.message || 'Gagal memuat daftar materi.');
        }
        return res.json();
      },
      (data) => Array.isArray(data) && data.length > 0
    ),
    fetchWithInflight(
      indikatorCache,
      indikatorInflight,
      indKey,
      async () => {
        const res = await fetch(indUrl, { credentials: 'include' });
        if (!res.ok) return null;
        return res.json().catch(() => ({}));
      },
      (data) => Boolean(data && data.is_configured !== false && Array.isArray(data.indikator))
    )
  ]);

  return {
    materiData: materiResult.data,
    materiFromCache: materiResult.fromCache,
    indData: indResult.data,
    indFromCache: indResult.fromCache
  };
}

export function peekTahfizMasterConfig({
  apiUrl,
  sekolahId,
  tahunAjaranId,
  semesterId = 0,
  isKelulusanMateri = false
}) {
  const taScope = tahunAjaranId || 'active';
  const semScope = semesterId || 'active';
  const materiKey = `${apiUrl}|${sekolahId}|${taScope}|${semScope}|${isKelulusanMateri ? 'kelulusan' : 'semester'}`;
  const indKey = `${apiUrl}|${sekolahId}|${taScope}|${semScope}`;
  return {
    materiData: getFreshCached(materiCache, materiKey),
    indData: getFreshCached(indikatorCache, indKey)
  };
}

export function primeTahfizMasterConfig({
  apiUrl,
  sekolahId,
  tahunAjaranId,
  semesterId = 0,
  isKelulusanMateri = false,
  materiData = null,
  indData = null
}) {
  const taScope = tahunAjaranId || 'active';
  const semScope = semesterId || 'active';
  const now = Date.now();
  if (Array.isArray(materiData) && materiData.length > 0) {
    const materiKey = `${apiUrl}|${sekolahId}|${taScope}|${semScope}|${isKelulusanMateri ? 'kelulusan' : 'semester'}`;
    materiCache.set(materiKey, { data: materiData, ts: now });
  }
  if (indData && indData.is_configured !== false && Array.isArray(indData.indikator)) {
    const indKey = `${apiUrl}|${sekolahId}|${taScope}|${semScope}`;
    indikatorCache.set(indKey, { data: indData, ts: now });
  }
}

export function clearTahfizMasterConfigCache() {
  materiCache.clear();
  indikatorCache.clear();
}
