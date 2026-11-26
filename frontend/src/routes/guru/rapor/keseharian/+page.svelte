<script>
  import RaporStudentBrowser from '$lib/components/rapor/RaporStudentBrowser.svelte';
  import {
    createCatatanMasalHrefBuilder,
    createPrintMasalHrefBuilder,
    fetchKeseharianStatusMap
  } from '$lib/components/rapor/raporBrowserUtils.js';

  function buildKeseharianSiswaHref(siswa, kelas, state) {
    return `/guru/rapor/keseharian/${siswa.id}?sekolah_id=${state.activeSekolahId}&tahun_ajaran_id=${state.activeTahunId}&semester_id=${state.activeSemesterId}&kelas=${encodeURIComponent(kelas?.nama_kelas || '')}&rombel=${encodeURIComponent(kelas?.rombel || '')}`;
  }
</script>

<RaporStudentBrowser
  headTitle="Rapor Keseharian - SIAKAD"
  title="Rapor Keseharian"
  subtitle="Pilih kelas lalu pilih siswa untuk melihat rapor keseharian."
  sessionKey="rapor_keseharian_kelas"
  unscoredLabel="Belum Dinilai"
  buildCatatanMasalHref={createCatatanMasalHrefBuilder('keseharian')}
  buildPrintMasalHref={createPrintMasalHrefBuilder('keseharian', {
    kelas: (kelas) => kelas?.nama_kelas || ''
  })}
  buildSiswaHref={buildKeseharianSiswaHref}
  loadStatusMap={fetchKeseharianStatusMap}
/>
