import { isPlaceholderNis } from '../rapor/raporUtils.js';

export { isPlaceholderNis };

/**
 * Helper normalisasi tanggal lahir & validasi form manajemen siswa.
 */

export function cleanIsoDate(val) {
  const raw = String(val || '').trim();
  if (!raw || raw.startsWith('0001-01-01')) return '';
  const datePart = raw.includes('T') ? raw.split('T')[0] : raw;
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(datePart);
  if (!match) return '';
  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  if (!isValidCalendarDate(year, month, day)) return '';
  return `${match[1]}-${match[2]}-${match[3]}`;
}

export function formatTanggalLahirDisplay(val) {
  const iso = cleanIsoDate(val);
  if (!iso) return '';
  const [y, m, d] = iso.split('-');
  return `${d}/${m}/${y}`;
}

export function isValidCalendarDate(year, month, day) {
  if (!Number.isInteger(year) || !Number.isInteger(month) || !Number.isInteger(day)) return false;
  if (year < 1900 || year > 2100 || month < 1 || month > 12 || day < 1 || day > 31) return false;
  const dt = new Date(Date.UTC(year, month - 1, day));
  return (
    dt.getUTCFullYear() === year &&
    dt.getUTCMonth() === month - 1 &&
    dt.getUTCDate() === day
  );
}

/**
 * Parse input tanggal lahir dari format DD/MM/YYYY, DD-MM-YYYY, atau YYYY-MM-DD.
 * Secara default tidak mengubah tahun 2 digit saat mengetik agar angka seperti "20" pada "2019"
 * tidak meloncat menjadi "2020" di tengah pengetikan.
 *
 * @param {any} rawVal
 * @param {{ allowTwoDigitYear?: boolean }} [options={}]
 * @returns {{ ok: boolean, iso: string, display: string, partial?: boolean, error?: string }}
 */
export function parseTanggalLahirInput(rawVal, { allowTwoDigitYear = false } = {}) {
  const raw = String(rawVal || '').trim();
  if (!raw) {
    return { ok: true, iso: '', display: '' };
  }

  const isoMatch = /^(\d{4})-(\d{1,2})-(\d{1,2})$/.exec(raw);
  if (isoMatch) {
    const year = Number(isoMatch[1]);
    const month = Number(isoMatch[2]);
    const day = Number(isoMatch[3]);
    if (!isValidCalendarDate(year, month, day)) {
      return { ok: false, iso: '', display: raw, error: 'Tanggal Lahir tidak valid secara kalender.' };
    }
    const mm = String(month).padStart(2, '0');
    const dd = String(day).padStart(2, '0');
    return {
      ok: true,
      iso: `${year}-${mm}-${dd}`,
      display: `${dd}/${mm}/${year}`
    };
  }

  const dmyMatch = /^(\d{1,2})[/-](\d{1,2})[/-](\d{2}|\d{4})$/.exec(raw);
  if (dmyMatch) {
    const day = Number(dmyMatch[1]);
    const month = Number(dmyMatch[2]);
    const yearToken = dmyMatch[3];
    if (yearToken.length === 2 && !allowTwoDigitYear) {
      return {
        ok: false,
        iso: '',
        display: raw,
        partial: true,
        error: 'Lengkapi tahun menjadi 4 digit (contoh: 19/08/2019).'
      };
    }
    const year =
      yearToken.length === 2
        ? (Number(yearToken) < 50 ? 2000 : 1900) + Number(yearToken)
        : Number(yearToken);

    if (!isValidCalendarDate(year, month, day)) {
      return { ok: false, iso: '', display: raw, error: 'Tanggal Lahir tidak valid secara kalender.' };
    }
    const mm = String(month).padStart(2, '0');
    const dd = String(day).padStart(2, '0');
    return {
      ok: true,
      iso: `${year}-${mm}-${dd}`,
      display: `${dd}/${mm}/${year}`
    };
  }

  return {
    ok: false,
    iso: '',
    display: raw,
    error: 'Format Tanggal Lahir harus DD/MM/YYYY (contoh: 19/08/2019).'
  };
}

/**
 * Validasi dan bangun payload JSON siswa yang bersih sebelum dikirim ke backend.
 *
 * @param {any} form
 * @param {string} displayTanggalLahir
 * @param {number | string} sekolahId
 * @returns {{ ok: true, payload: any, displayTanggalLahir: string } | { ok: false, error: string }}
 */
export function prepareSiswaPayload(form, displayTanggalLahir, sekolahId) {
  const rawNis = String(form?.nis || '').trim();
  const nis = isPlaceholderNis(rawNis) ? '' : rawNis;
  const namaLengkap = String(form?.nama_lengkap || '').trim();
  const nisn = String(form?.nisn || '').trim();
  const tempatLahir = String(form?.tempat_lahir || '').trim();
  const agama = String(form?.agama || '').trim();
  const alamat = String(form?.alamat || '').trim();
  const namaAyah = String(form?.nama_ayah || '').trim();
  const namaIbu = String(form?.nama_ibu || '').trim();
  let teleponOrtu = String(form?.telepon_ortu || '').trim();

  if (nis.length > 20) {
    return { ok: false, error: 'NIS (Sekolah) maksimal 20 karakter.' };
  }
  if (!namaLengkap) {
    return { ok: false, error: 'Nama Lengkap wajib diisi.' };
  }
  if (namaLengkap.length > 100) {
    return { ok: false, error: 'Nama Lengkap maksimal 100 karakter.' };
  }
  if (nisn) {
    if (!/^\d+$/.test(nisn)) {
      return { ok: false, error: 'NISN harus berupa angka saja.' };
    }
    if (nisn.length > 10) {
      return { ok: false, error: 'NISN maksimal 10 digit.' };
    }
  }
  if (tempatLahir.length > 50) {
    return { ok: false, error: 'Tempat Lahir maksimal 50 karakter.' };
  }
  if (agama.length > 20) {
    return { ok: false, error: 'Agama maksimal 20 karakter.' };
  }
  if (namaAyah.length > 100) {
    return { ok: false, error: 'Nama Ayah maksimal 100 karakter.' };
  }
  if (namaIbu.length > 100) {
    return { ok: false, error: 'Nama Ibu maksimal 100 karakter.' };
  }

  if (teleponOrtu.length > 15) {
    teleponOrtu = teleponOrtu.replace(/[\s()-]/g, '');
  }
  if (teleponOrtu.length > 15) {
    return { ok: false, error: 'No. HP Orang Tua / Wali maksimal 15 karakter.' };
  }

  const dateSource = String(displayTanggalLahir || '').trim() || cleanIsoDate(form?.tanggal_lahir);
  const parsedDate = parseTanggalLahirInput(dateSource, { allowTwoDigitYear: true });
  if (!parsedDate.ok) {
    return { ok: false, error: parsedDate.error || 'Format Tanggal Lahir tidak valid.' };
  }

  const jenisKelamin = form?.jenis_kelamin === 'P' ? 'P' : 'L';
  const status = form?.status || 'Aktif';

  return {
    ok: true,
    displayTanggalLahir: parsedDate.display,
    payload: {
      id: Number(form?.id || 0),
      nis,
      nisn,
      nama_lengkap: namaLengkap,
      jenis_kelamin: jenisKelamin,
      tempat_lahir: tempatLahir,
      tanggal_lahir: parsedDate.iso,
      agama,
      alamat,
      nama_ayah: namaAyah,
      nama_ibu: namaIbu,
      telepon_ortu: teleponOrtu,
      status,
      sekolah_id: Number(sekolahId),
      kelas_id: form?.kelas_id ?? null
    }
  };
}
