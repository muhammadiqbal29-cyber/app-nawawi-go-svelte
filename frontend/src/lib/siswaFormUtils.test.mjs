import test from 'node:test';
import assert from 'node:assert/strict';
import {
  cleanIsoDate,
  formatTanggalLahirDisplay,
  parseTanggalLahirInput,
  prepareSiswaPayload
} from './components/akademik/siswaFormUtils.js';

test('parseTanggalLahirInput never jumps 2-digit year while typing and parses valid dates on completion/blur', () => {
  // Sedang mengetik "19/08/20" untuk menuju "19/08/2019" — tidak boleh jadi 2020-08-19!
  const midTyping = parseTanggalLahirInput('19/08/20', { allowTwoDigitYear: false });
  assert.equal(midTyping.ok, false);
  assert.equal(midTyping.partial, true);

  // Setelah 4 digit selesai:
  const fullSlash = parseTanggalLahirInput('19/08/2019', { allowTwoDigitYear: false });
  assert.equal(fullSlash.ok, true);
  assert.equal(fullSlash.iso, '2019-08-19');
  assert.equal(fullSlash.display, '19/08/2019');

  // Pakai strip DD-MM-YYYY:
  const fullDash = parseTanggalLahirInput('19-08-2019', { allowTwoDigitYear: false });
  assert.equal(fullDash.ok, true);
  assert.equal(fullDash.iso, '2019-08-19');
  assert.equal(fullDash.display, '19/08/2019');

  // Pada blur/submit boleh melengkapi tahun 2 digit:
  const onBlurTwoDigit = parseTanggalLahirInput('19/08/19', { allowTwoDigitYear: true });
  assert.equal(onBlurTwoDigit.ok, true);
  assert.equal(onBlurTwoDigit.iso, '2019-08-19');

  // Tolak tanggal kalender yang mustahil
  assert.equal(parseTanggalLahirInput('31/02/2020', { allowTwoDigitYear: true }).ok, false);
});

test('cleanIsoDate and formatTanggalLahirDisplay handle sentinel and ISO timestamps cleanly', () => {
  assert.equal(cleanIsoDate('0001-01-01T00:00:00Z'), '');
  assert.equal(cleanIsoDate('2019-08-19T00:00:00+07:00'), '2019-08-19');
  assert.equal(formatTanggalLahirDisplay('2019-08-19T00:00:00+07:00'), '19/08/2019');
  assert.equal(formatTanggalLahirDisplay(null), '');
});

test('prepareSiswaPayload allows optional/placeholder NIS, validates required nama_lengkap, NISN digits, date format, and compacts formatted phone numbers', () => {
  const missingNama = prepareSiswaPayload({ nis: '20260001', nama_lengkap: '   ' }, '', 3);
  assert.equal(missingNama.ok, false);

  const blankNis = prepareSiswaPayload({ nis: '   ', nama_lengkap: 'Ali' }, '', 3);
  assert.equal(blankNis.ok, true);
  assert.equal(blankNis.payload.nis, '');

  const zeroNis = prepareSiswaPayload({ nis: '00000', nama_lengkap: 'Ali' }, '', 3);
  assert.equal(zeroNis.ok, true);
  assert.equal(zeroNis.payload.nis, '');

  const tmpNis = prepareSiswaPayload({ nis: 'TMP-A1B2C3D4', nama_lengkap: 'Ali' }, '', 3);
  assert.equal(tmpNis.ok, true);
  assert.equal(tmpNis.payload.nis, '');

  const badNisn = prepareSiswaPayload({ nis: '20260001', nama_lengkap: 'Ali', nisn: '1234-56' }, '', 3);
  assert.equal(badNisn.ok, false);

  const badDate = prepareSiswaPayload({ nis: '20260001', nama_lengkap: 'Ali' }, '19/08', 3);
  assert.equal(badDate.ok, false);

  const valid = prepareSiswaPayload(
    {
      id: 0,
      nis: ' 20260001 ',
      nisn: ' 3199824107 ',
      nama_lengkap: ' Abdurrahman Auf ',
      jenis_kelamin: 'L',
      tempat_lahir: ' Kediri ',
      telepon_ortu: '0812 3456 789012' // 16 chars raw -> 14 digits compacted
    },
    '19-08-2019',
    3
  );
  assert.equal(valid.ok, true);
  assert.equal(valid.payload.nis, '20260001');
  assert.equal(valid.payload.nisn, '3199824107');
  assert.equal(valid.payload.nama_lengkap, 'Abdurrahman Auf');
  assert.equal(valid.payload.tempat_lahir, 'Kediri');
  assert.equal(valid.payload.tanggal_lahir, '2019-08-19');
  assert.equal(valid.payload.telepon_ortu, '08123456789012');
  assert.equal(valid.payload.sekolah_id, 3);
});
