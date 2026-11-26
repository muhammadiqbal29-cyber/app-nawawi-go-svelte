<script>
  import { goto } from '$app/navigation';
  import { onMount } from 'svelte';
  onMount(() => {
    goto('/guru/kelola-presensi/unduh', { replaceState: true });
  });
</script>
