<script>
  import AlquranCatatanMasalPage from '$lib/components/rapor/AlquranCatatanMasalPage.svelte';
</script>

<AlquranCatatanMasalPage
  headTitle="Catatan Ujian Tahfiz"
  title="Catatan Ujian Tahfiz"
  backPath="/guru/rapor/ujian-tahfiz-v2"
  masalEndpoint="tahfiz-v2-masal"
  mode="tahfiz"
  version="v2"
  jenisRapor="tahfiz_v2"
  emptyEntityError="Gagal memuat data rapor tahfiz v2"
/>
