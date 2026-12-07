<script>
  import { page } from '$app/stores';
  import RedirectRoute from '$lib/components/ui/RedirectRoute.svelte';
  import { SvelteURLSearchParams } from 'svelte/reactivity';

  let targetUrl = $derived.by(() => {
    const p = new SvelteURLSearchParams($page.url.searchParams);
    if (!p.get('jenis_penilaian')) p.set('jenis_penilaian', 'kelulusan');
    if (!p.get('back')) p.set('back', '/guru/rapor/kelulusan');
    return `/guru/rapor/ujian-tahfiz/kelas/${$page.params.kelas_id}/masal?${p.toString()}`;
  });
</script>

<RedirectRoute to={targetUrl} />
