/**
 * Utility helpers for standardizing /guru/rapor/* student selection pages.
 */

export function defaultKelasLabel(kelas) {
  if (!kelas) return '';
  const tingkat = (kelas.tingkat || '').trim();
  const nama = (kelas.nama_kelas || '').trim();
  if (tingkat && nama) return `${tingkat} - ${nama}`;
  return nama || tingkat;
}

export function formatRombelLabel(rombel) {
  return !rombel || rombel === '__kosong__' ? 'Tanpa Rombel' : `Rombel ${rombel}`;
}

export function formatScoreNumber(val) {
  const num = Number(val);
  if (!Number.isFinite(num)) return '0';
  return String(Number(num.toFixed(2)));
}

export function buildRaporQueryParams(kelas, state, extra = {}) {
  const params = new URLSearchParams();
  if (kelas?.rombel) {
    params.set('rombel', kelas.rombel);
  } else if ('rombel' in (kelas || {}) || extra.includeEmptyRombel !== false) {
    params.set('rombel', kelas?.rombel || '__kosong__');
  }
  if (state?.activeSekolahId) params.set('sekolah_id', String(state.activeSekolahId));
  if (state?.activeTahunId) params.set('tahun_ajaran_id', String(state.activeTahunId));
  if (state?.activeSemesterId) params.set('semester_id', String(state.activeSemesterId));

  Object.entries(extra).forEach(([key, value]) => {
    if (key === 'includeEmptyRombel') return;
    if (value !== undefined && value !== null && value !== '') {
      params.set(key, String(value));
    }
  });
  return params;
}

function detectTahsinVersionFromFitur(rawFitur) {
  if (!rawFitur) return null;
  let list = [];
  if (Array.isArray(rawFitur)) {
    list = rawFitur;
  } else if (typeof rawFitur === 'string') {
    try {
      const parsed = JSON.parse(rawFitur);
      if (Array.isArray(parsed)) list = parsed;
    } catch {
      return null;
    }
  }
  if (
    list.includes('input_tahsin_v2') ||
    list.includes('input_tahfiz_v2') ||
    list.includes('input_tasmi_v2')
  ) {
    return true;
  }
  if (
    list.includes('input_tahsin') ||
    list.includes('input_tahfiz') ||
    list.includes('input_tasmi')
  ) {
    return false;
  }
  return null;
}

/**
 * Deteksi preferensi versi Tahsin sekolah (`true` = V2 1-100, `false` = V1 1-5, `null` = belum diketahui).
 * Memeriksa `state.aksesMap`, `sekolah.fitur` / `state.sekolahList`, serta cache offline `localStorage`
 * agar tetap bekerja saat halaman cetak `(blank)` dibuka di tab terpisah.
 */
export function resolveTahsinV2Preference({ sekolahId = '', state = null, sekolah = null } = {}) {
  const sid = sekolahId || state?.activeSekolahId || '';
  if (sid && state?.aksesMap?.[sid]) {
    const fromAkses = detectTahsinVersionFromFitur(state.aksesMap[sid]);
    if (fromAkses !== null) return fromAkses;
  }

  const matchedSekolah =
    sekolah || (sid ? (state?.sekolahList || []).find((s) => String(s.id) === String(sid)) : null);
  const fromSekolah = detectTahsinVersionFromFitur(matchedSekolah?.fitur);
  if (fromSekolah !== null) return fromSekolah;

  if (typeof window !== 'undefined' && sid) {
    try {
      const cachedAkses = JSON.parse(localStorage.getItem('siakad_offline_aksesMap') || '{}');
      const fromCachedAkses = detectTahsinVersionFromFitur(cachedAkses?.[sid]);
      if (fromCachedAkses !== null) return fromCachedAkses;

      const cachedSekolah = JSON.parse(localStorage.getItem('siakad_offline_sekolahList') || '[]');
      const lsSekolah = (cachedSekolah || []).find((s) => String(s.id) === String(sid));
      const fromCachedSekolah = detectTahsinVersionFromFitur(lsSekolah?.fitur);
      if (fromCachedSekolah !== null) return fromCachedSekolah;
    } catch {
      // Abaikan JSON localStorage yang rusak
    }
  }

  return null;
}

export function hasTahsinSingleData(body) {
  const details = body?.details || [];
  const hasDetailScore =
    Array.isArray(details) && details.some((d) => d?.nilai !== null && d?.nilai !== undefined);
  const header = body?.nilai;
  const hasHeaderData = Boolean(
    header &&
      (Number(header.jilid) > 0 ||
        Number(header.nilai_akhir) > 0 ||
        Boolean((header.catatan || '').trim()))
  );
  return hasDetailScore || hasHeaderData;
}

export function hasTahsinMasalData(items) {
  return Array.isArray(items) && items.some((item) => hasTahsinSingleData(item));
}

async function fetchJsonCandidate(url) {
  const res = await fetch(url, { credentials: 'include' });
  if (!res.ok) {
    return { ok: false, res, data: null };
  }
  const data = await res.json();
  return { ok: true, res, data };
}

/**
 * Ambil data rapor Tahsin (satuan maupun masal) dengan prioritas versi aktif sekolah (`preferV2`)
 * dan fallback berbasis keterisian data nyata (bukan hanya status HTTP `!res.ok`, karena backend
 * mengembalikan `200 OK` dengan `nilai: null` saat versi terkait kosong).
 */
export async function fetchTahsinWithVersionFallback({
  apiUrl,
  pathV1,
  pathV2,
  queryString = '',
  preferV2 = null,
  hasDataFn = hasTahsinSingleData
}) {
  const qs = queryString ? `?${queryString}` : '';
  const candidates =
    preferV2 === false
      ? [
          { version: 'v1', url: `${apiUrl}${pathV1}${qs}` },
          { version: 'v2', url: `${apiUrl}${pathV2}${qs}` }
        ]
      : [
          { version: 'v2', url: `${apiUrl}${pathV2}${qs}` },
          { version: 'v1', url: `${apiUrl}${pathV1}${qs}` }
        ];

  const primary = await fetchJsonCandidate(candidates[0].url);
  if (primary.ok && hasDataFn(primary.data)) {
    return { ok: true, res: primary.res, data: primary.data, version: candidates[0].version };
  }

  const secondary = await fetchJsonCandidate(candidates[1].url);
  if (secondary.ok && hasDataFn(secondary.data)) {
    return { ok: true, res: secondary.res, data: secondary.data, version: candidates[1].version };
  }

  const fallback = primary.ok
    ? { candidate: candidates[0], payload: primary }
    : secondary.ok
      ? { candidate: candidates[1], payload: secondary }
      : null;

  if (fallback) {
    const sekolahObj = Array.isArray(fallback.payload.data)
      ? fallback.payload.data.find((item) => item?.sekolah)?.sekolah
      : fallback.payload.data?.sekolah;
    const detectedV2 = resolveTahsinV2Preference({ sekolah: sekolahObj });
    const resolvedVersion =
      detectedV2 === true ? 'v2' : detectedV2 === false ? 'v1' : fallback.candidate.version;
    return {
      ok: true,
      res: fallback.payload.res,
      data: fallback.payload.data,
      version: resolvedVersion
    };
  }

  return { ok: false, res: secondary.res || primary.res, data: null, version: candidates[0].version };
}

export async function fetchTahsinStatusMap(apiUrl, kelas, state) {
  const params = buildRaporQueryParams(kelas, state, {
    mata_pelajaran: 'Tahsin',
    jenis_penilaian: 'semester'
  });

  const preferV2 = resolveTahsinV2Preference({
    sekolahId: state?.activeSekolahId,
    state
  });
  const result = await fetchTahsinWithVersionFallback({
    apiUrl,
    pathV1: `/api/guru/kelas/${kelas.id}/tahsin-masal`,
    pathV2: `/api/guru/kelas/${kelas.id}/tahsin-v2-masal`,
    queryString: params.toString(),
    preferV2,
    hasDataFn: hasTahsinMasalData
  });
  if (!result.ok) return {};

  const items = result.data;
  const map = {};
  for (const item of items || []) {
    const header = item?.nilai;
    const siswaId = item?.siswa?.id ?? header?.siswa_id;
    const details = item?.details || [];
    if (!siswaId || !hasTahsinSingleData(item)) continue;

    const currentInd = (item.indikator_list || []).filter((ind) => ind.jilid === header.jilid);
    let avg = header.nilai_akhir ?? 0;
    if (currentInd.length > 0 && details.length > 0) {
      const detailMap = {};
      for (const d of details) {
        detailMap[d.kode] = d.nilai;
      }
      const totalPoin = currentInd.reduce((sum, ind) => {
        const val = detailMap[ind.kode];
        return sum + (val !== undefined && val !== null ? Number(val) : 0);
      }, 0);
      avg = totalPoin / currentInd.length;
    }

    map[siswaId] = {
      primary: header.jilid ? `Iqro ${header.jilid}` : 'Sudah Ujian',
      secondary: `Nilai: ${formatScoreNumber(avg)}`
    };
  }
  return map;
}

export async function fetchDiniyahStatusMap(apiUrl, kelas, state) {
  const params = buildRaporQueryParams(kelas, state);
  const res = await fetch(`${apiUrl}/api/guru/kelas/${kelas.id}/rapor-diniyah-masal?${params.toString()}`, {
    credentials: 'include'
  });
  if (!res.ok) return {};

  const items = await res.json();
  const map = {};
  for (const item of items || []) {
    const siswaId = item?.siswa?.id;
    const allMapels = item?.mapel_nilai || [];
    const scored = allMapels.filter(
      (mn) => mn?.nilai && mn.nilai.nilai_rapor !== undefined && mn.nilai.nilai_rapor !== null
    );
    if (!siswaId || scored.length === 0) continue;

    const total = scored.reduce((sum, mn) => sum + Number(mn.nilai.nilai_rapor || 0), 0);
    const avg = total / scored.length;
    map[siswaId] = {
      primary: allMapels.length > 0 ? `${scored.length}/${allMapels.length} Mapel` : `${scored.length} Mapel`,
      secondary: `Rata-rata: ${formatScoreNumber(avg)}`
    };
  }
  return map;
}

export async function fetchKeseharianStatusMap(apiUrl, kelas, state) {
  const params = buildRaporQueryParams(kelas, state);
  const res = await fetch(`${apiUrl}/api/guru/kelas/${kelas.id}/keseharian-masal?${params.toString()}`, {
    credentials: 'include'
  });
  if (!res.ok) return {};

  const items = await res.json();
  const map = {};
  for (const item of items || []) {
    const siswaId = item?.siswa?.id;
    const indikators = item?.indikators || [];
    const rekaps = item?.rekaps || [];
    const pelanggaran = item?.pelanggaran || [];
    const iqob = item?.iqob || [];
    if (!siswaId || (rekaps.length === 0 && pelanggaran.length === 0 && iqob.length === 0)) continue;

    let avg = 100;
    if (rekaps.length > 0 && indikators.length > 0) {
      const sum = indikators.reduce((acc, ind) => {
        const rekap = rekaps.find((r) => r.indikator_id === ind.id);
        return acc + Number(rekap ? (rekap.poin_akhir ?? rekap.nilai_akhir ?? 100) : 100);
      }, 0);
      avg = sum / indikators.length;
    } else if (rekaps.length > 0) {
      const sum = rekaps.reduce((acc, r) => acc + Number(r.poin_akhir ?? r.nilai_akhir ?? 100), 0);
      avg = sum / rekaps.length;
    }

    const primary =
      rekaps.length > 0
        ? indikators.length > 0
          ? `${Math.min(rekaps.length, indikators.length)}/${indikators.length} Indikator`
          : `${rekaps.length} Indikator`
        : `${pelanggaran.length} Pelanggaran`;

    map[siswaId] = {
      primary,
      secondary: `Rata-rata: ${formatScoreNumber(avg)}`
    };
  }
  return map;
}

export function createTahfizStatusLoader({ version = 'v1', jenisPenilaian = 'semester' } = {}) {
  const endpoint = version === 'v2' ? 'tahfiz-v2-masal' : 'tahfiz-masal';

  return async function loadTahfizStatusMap(apiUrl, kelas, state) {
    const params = buildRaporQueryParams(kelas, state, {
      jenis_penilaian: jenisPenilaian,
      mata_pelajaran: 'Tahfiz'
    });
    const res = await fetch(`${apiUrl}/api/guru/kelas/${kelas.id}/${endpoint}?${params.toString()}`, {
      credentials: 'include'
    });
    if (!res.ok) return {};

    const items = await res.json();
    const map = {};
    for (const item of items || []) {
      const header = item?.nilai;
      const details = item?.details || [];
      const siswaId = item?.siswa?.id ?? header?.siswa_id;
      if (!siswaId || !header) continue;

      const hasNilai =
        details.length > 0 || Number(header.nilai_akhir) > 0 || Boolean(header.juz_yang_diujikan);
      if (!hasNilai) continue;

      const totalPoin = details.reduce((sum, d) => sum + Number(d.total_poin || 0), 0);
      let avg = 0;
      if (header.nilai_akhir !== undefined && header.nilai_akhir !== null) {
        avg = Math.round(Number(header.nilai_akhir));
      } else if (details.length > 0) {
        if (version === 'v2') {
          avg = Math.round(totalPoin / 3 / details.length);
        } else if (jenisPenilaian === 'kelulusan') {
          avg = Math.round((totalPoin * 4) / details.length);
        } else {
          avg = Math.round(totalPoin / (details.length * 5));
        }
      }

      let primary = 'Sudah Ujian';
      if (header.juz_yang_diujikan && String(header.juz_yang_diujikan).trim()) {
        primary = `Juz ${String(header.juz_yang_diujikan).trim()}`;
      } else {
        const juzSet = [...new Set(details.map((d) => d.juz).filter(Boolean))].sort((a, b) => a - b);
        if (juzSet.length > 0) {
          primary = `Juz ${juzSet.join(', ')}`;
        } else if (details.length > 0) {
          primary = `${details.length} Materi`;
        }
      }

      map[siswaId] = {
        primary,
        secondary: `Nilai: ${formatScoreNumber(avg)}`
      };
    }
    return map;
  };
}

export function createTasmiStatusLoader({ version = 'v1' } = {}) {
  const endpoint = version === 'v2' ? 'rekap-tasmi-v2' : 'rekap-tasmi';

  return async function loadTasmiStatusMap(apiUrl, kelas, state) {
    const params = buildRaporQueryParams(kelas, state, {
      kelas_id: String(kelas.id)
    });
    const res = await fetch(`${apiUrl}/api/guru/kelas/${kelas.id}/${endpoint}?${params.toString()}`, {
      credentials: 'include'
    });
    if (!res.ok) return {};

    const body = await res.json();
    const rekap = body?.rekap || [];
    const grouped = {};
    for (const r of rekap) {
      if (!r?.siswa_id) continue;
      if (!grouped[r.siswa_id]) {
        grouped[r.siswa_id] = { latest: r, count: 1 };
      } else {
        grouped[r.siswa_id].count += 1;
      }
    }

    const map = {};
    Object.entries(grouped).forEach(([siswaId, entry]) => {
      const latest = entry.latest;
      map[siswaId] = {
        primary: `Tahap ${latest.tahap || 1}${entry.count > 1 ? ` (${entry.count}x)` : ''}`,
        secondary: `Nilai: ${latest.nilai_akhir !== undefined && latest.nilai_akhir !== null ? formatScoreNumber(latest.nilai_akhir) : '-'}`
      };
    });
    return map;
  };
}

export function createCatatanMasalHrefBuilder(slug) {
  return (kelas, state) =>
    `/guru/rapor/${slug}/kelas/${kelas.id}/catatan-masal?rombel=${kelas.rombel || '__kosong__'}&sekolah_id=${state.activeSekolahId}&tahun_ajaran_id=${state.activeTahunId}&semester_id=${state.activeSemesterId}&kelas=${encodeURIComponent(defaultKelasLabel(kelas))}`;
}

export function createPrintMasalHrefBuilder(slug, extraParams = {}) {
  return (kelas, state) => {
    const params = new URLSearchParams();
    Object.entries(extraParams).forEach(([k, v]) => {
      const resolved = typeof v === 'function' ? v(kelas, state) : v;
      if (resolved !== undefined && resolved !== null) params.set(k, String(resolved));
    });
    params.set('rombel', kelas.rombel || '__kosong__');
    params.set('sekolah_id', String(state.activeSekolahId));
    params.set('tahun_ajaran_id', String(state.activeTahunId));
    params.set('semester_id', String(state.activeSemesterId));
    return `/guru/rapor/${slug}/kelas/${kelas.id}/masal?${params.toString()}`;
  };
}

export function createSimpleSiswaHrefBuilder(slug) {
  return (siswa, _kelas, state) =>
    `/guru/rapor/${slug}/${siswa.id}?sekolah_id=${state.activeSekolahId}&tahun_ajaran_id=${state.activeTahunId}&semester_id=${state.activeSemesterId}`;
}

export function createTahfizSiswaHrefBuilder(slug) {
  return (siswa, kelas, state) =>
    `/guru/rapor/${slug}/${siswa.id}?sekolah_id=${state.activeSekolahId}&tahun_ajaran_id=${state.activeTahunId}&semester_id=${state.activeSemesterId}&nama=${encodeURIComponent(siswa.nama_lengkap || '')}&nis=${encodeURIComponent(siswa.nis || '')}&nisn=${encodeURIComponent(siswa.nisn || '')}&kelas=${encodeURIComponent(kelas?.nama_kelas || '')}&rombel=${encodeURIComponent(kelas?.rombel || '')}`;
}

export function createTasmiSiswaHrefBuilder(slug) {
  return (siswa, kelas, state) =>
    `/guru/rapor/${slug}/${siswa.id}?sekolah_id=${state.activeSekolahId}&tahun_ajaran_id=${state.activeTahunId}&semester_id=${state.activeSemesterId}&nama=${encodeURIComponent(siswa.nama_lengkap || '')}&nis=${encodeURIComponent(siswa.nis || '')}&nisn=${encodeURIComponent(siswa.nisn || '')}&kelas=${encodeURIComponent(`${defaultKelasLabel(kelas)} - ${formatRombelLabel(kelas.rombel)}`)}&rombel=${encodeURIComponent(kelas?.rombel || '')}&selectedKelasId=${kelas.id}`;
}
