/** Sisa poin setelah semua catatan iqob, termasuk catatan Pemutihan, diterapkan. */
export function calculateSisaPoinPelanggaran(totalPelanggaran, totalIqob) {
  const pelanggaran = Number(totalPelanggaran) || 0;
  const iqob = Number(totalIqob) || 0;
  return Math.max(0, pelanggaran - iqob);
}
