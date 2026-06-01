<script lang="ts">
  let {
    currentPage = 1,
    totalPages = 1,
    siblingCount = 2,
    onPageChange = undefined as ((page: number) => void) | undefined,
  }: {
    currentPage?: number;
    totalPages?: number;
    siblingCount?: number;
    onPageChange?: (page: number) => void;
  } = $props();

  let pages = $derived.by(() => {
    const range: (number | string)[] = [];
    const start = Math.max(1, currentPage - siblingCount);
    const end = Math.min(totalPages, currentPage + siblingCount);
    if (start > 1) { range.push(1); if (start > 2) range.push('...'); }
    for (let i = start; i <= end; i++) range.push(i);
    if (end < totalPages) { if (end < totalPages - 1) range.push('...'); range.push(totalPages); }
    return range;
  });
</script>

<nav class="flex items-center gap-1" aria-label="Pagination">
  <button disabled={currentPage <= 1} onclick={() => onPageChange?.(currentPage - 1)} aria-label="Previous page"
    class="inline-flex items-center justify-center h-8 w-8 rounded-[--radius] text-sm font-medium transition-colors cursor-pointer
           disabled:opacity-30 disabled:cursor-not-allowed hover:bg-muted"
    style="color: var(--muted-foreground)">
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
  </button>

  {#each pages as p, i}
    {#if p === '...'}
      <span class="h-8 w-8 flex items-center justify-center text-xs" style="color: var(--muted-foreground)">...</span>
    {:else}
      <button onclick={() => onPageChange?.(p as number)}
        class="inline-flex items-center justify-center h-8 w-8 rounded-[--radius] text-sm font-medium transition-colors cursor-pointer"
        style="background: {currentPage === p ? 'var(--primary)' : 'transparent'}; color: {currentPage === p ? 'var(--primary-foreground)' : 'var(--muted-foreground)'};"
        aria-current={currentPage === p ? 'page' : undefined}>
        {p}
      </button>
    {/if}
  {/each}

  <button disabled={currentPage >= totalPages} onclick={() => onPageChange?.(currentPage + 1)} aria-label="Next page"
    class="inline-flex items-center justify-center h-8 w-8 rounded-[--radius] text-sm font-medium transition-colors cursor-pointer
           disabled:opacity-30 disabled:cursor-not-allowed hover:bg-muted"
    style="color: var(--muted-foreground)">
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="9 18 15 12 9 6"/></svg>
  </button>
</nav>
