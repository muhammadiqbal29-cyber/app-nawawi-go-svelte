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
  sessionKey="rapor_ujian_tahfiz_v2_kelas"
  unscoredLabel="Belum Ujian"
  buildCatatanMasalHref={createCatatanMasalHrefBuilder('ujian-tahfiz-v2')}
  buildPrintMasalHref={createPrintMasalHrefBuilder('ujian-tahfiz-v2')}
  buildSiswaHref={createTahfizSiswaHrefBuilder('ujian-tahfiz-v2')}
  loadStatusMap={createTahfizStatusLoader({ version: 'v2', jenisPenilaian: 'semester' })}
/>
