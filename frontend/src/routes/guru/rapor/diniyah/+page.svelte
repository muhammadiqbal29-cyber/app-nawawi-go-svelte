<script>
  import RaporStudentBrowser from '$lib/components/rapor/RaporStudentBrowser.svelte';
  import {
    createCatatanMasalHrefBuilder,
    createPrintMasalHrefBuilder,
    createSimpleSiswaHrefBuilder,
    fetchDiniyahStatusMap
  } from '$lib/components/rapor/raporBrowserUtils.js';
</script>

<RaporStudentBrowser
  headTitle="Rapor Diniyah - SIAKAD"
  title="Rapor Diniyah"
  subtitle="Pilih kelas lalu pilih siswa untuk melihat rapor diniyah."
  sessionKey="rapor_diniyah_kelas"
  unscoredLabel="Belum Dinilai"
  buildCatatanMasalHref={createCatatanMasalHrefBuilder('diniyah')}
  buildPrintMasalHref={createPrintMasalHrefBuilder('diniyah')}
  buildSiswaHref={createSimpleSiswaHrefBuilder('diniyah')}
  loadStatusMap={fetchDiniyahStatusMap}
/>
