<script>
  import RaporStudentBrowser from '$lib/components/rapor/RaporStudentBrowser.svelte';
  import {
    createCatatanMasalHrefBuilder,
    createPrintMasalHrefBuilder,
    createTahfizSiswaHrefBuilder,
    createTahfizStatusLoader
  } from '$lib/components/rapor/raporBrowserUtils.js';
</script>

<RaporStudentBrowser
  headTitle="Rapor Ujian Tahfiz - SIAKAD"
  title="Rapor Ujian Tahfiz"
  subtitle="Pilih kelas lalu pilih siswa untuk melihat rapor ujian tahfiz."
  sessionKey="rapor_ujian_tahfiz_kelas"
  unscoredLabel="Belum Ujian"
  buildCatatanMasalHref={createCatatanMasalHrefBuilder('ujian-tahfiz')}
  buildPrintMasalHref={createPrintMasalHrefBuilder('ujian-tahfiz')}
  buildSiswaHref={createTahfizSiswaHrefBuilder('ujian-tahfiz')}
  loadStatusMap={createTahfizStatusLoader({ version: 'v1', jenisPenilaian: 'semester' })}
/>
