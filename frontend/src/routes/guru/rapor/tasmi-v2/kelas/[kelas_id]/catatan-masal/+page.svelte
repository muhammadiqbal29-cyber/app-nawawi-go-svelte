<script>
  import AlquranCatatanMasalPage from '$lib/components/rapor/AlquranCatatanMasalPage.svelte';
</script>

<AlquranCatatanMasalPage
  headTitle="Catatan Ujian Tasmi'"
  title="Catatan Ujian Tasmi'"
  backPath="/guru/rapor/tasmi-v2"
  masalEndpoint="tasmi-v2-masal"
  mode="tasmi"
  version="v2"
  hasTahapSelector={true}
  emptyEntityError="Gagal memuat data rapor tasmi v2"
/>
