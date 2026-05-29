<script lang="ts">
  type Variant = 'success' | 'warning' | 'danger' | 'info' | 'neutral';

  let {
    variant = 'info' as Variant,
    label = '',
    dot = false,
    animate = false,
  }: {
    variant?: Variant;
    label?: string;
    dot?: boolean;
    animate?: boolean;
  } = $props();

  const vars: Record<Variant, string> = {
    success: 'bg-[--success]/10 text-[--success] border-[--success]/30',
    warning: 'bg-[--warning]/10 text-[--warning] border-[--warning]/30',
    danger: 'bg-destructive/10 text-destructive border-destructive/30',
    info: 'bg-primary/10 text-primary border-primary/30',
    neutral: 'bg-muted text-muted-foreground border-border',
  };

  const dotVars: Record<Variant, string> = {
    success: 'bg-[--success]',
    warning: 'bg-[--warning]',
    danger: 'bg-destructive',
    info: 'bg-primary',
    neutral: 'bg-muted-foreground',
  };
</script>

<span class="inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[0.65rem] font-semibold uppercase tracking-[0.05em]
             transition-all duration-[--duration-snappy]
             {vars[variant]}"
>
  {#if dot}
    <span class="w-1.5 h-1.5 rounded-full {dotVars[variant]} {animate ? 'animate-pulse' : ''}" />
  {/if}
  {label}
</span>
