<script>
  import AlquranCatatanMasalPage from '$lib/components/rapor/AlquranCatatanMasalPage.svelte';
</script>

<AlquranCatatanMasalPage
  headTitle="Catatan Ujian Tahfiz"
  title="Catatan Ujian Tahfiz"
  backPath="/guru/rapor/ujian-tahfiz"
  masalEndpoint="tahfiz-masal"
  mode="tahfiz"
  version="v1"
  jenisRapor="tahfiz"
  emptyEntityError="Gagal memuat data rapor tahfiz"
/>
