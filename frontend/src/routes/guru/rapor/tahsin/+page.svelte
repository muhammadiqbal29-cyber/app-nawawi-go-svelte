<script>
  import RaporStudentBrowser from '$lib/components/rapor/RaporStudentBrowser.svelte';
  import {
    createCatatanMasalHrefBuilder,
    createPrintMasalHrefBuilder,
    createSimpleSiswaHrefBuilder,
    fetchTahsinStatusMap
  } from '$lib/components/rapor/raporBrowserUtils.js';
</script>

<RaporStudentBrowser
  headTitle="Rapor Ujian Tahsin - SIAKAD"
  title="Rapor Ujian Tahsin"
  subtitle="Pilih kelas lalu pilih siswa untuk melihat rapor ujian tahsin dan perkembangan tilawahnya."
  sessionKey="rapor_tahsin_kelas"
  unscoredLabel="Belum Ujian"
  buildCatatanMasalHref={createCatatanMasalHrefBuilder('tahsin')}
  buildPrintMasalHref={createPrintMasalHrefBuilder('tahsin')}
  buildSiswaHref={createSimpleSiswaHrefBuilder('tahsin')}
  loadStatusMap={fetchTahsinStatusMap}
/>
