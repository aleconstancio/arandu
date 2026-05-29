<script lang="ts">
  import { toast } from 'svelte-sonner';
  import Button from './Button.svelte';

  let {
    submitLabel = 'Salvar',
    loading = false,
    disabled = false,
    onSubmit = undefined as ((e: SubmitEvent) => void | Promise<void>) | undefined,
    onSuccess = undefined as (() => void) | undefined,
    onError = undefined as ((err: Error) => void) | undefined,
    successMessage = 'Salvo com sucesso!',
    errorMessage = 'Erro ao salvar.',
    children,
  }: {
    submitLabel?: string;
    loading?: boolean;
    disabled?: boolean;
    onSubmit?: (e: SubmitEvent) => void | Promise<void>;
    onSuccess?: () => void;
    onError?: (err: Error) => void;
    successMessage?: string;
    errorMessage?: string;
    children?: import('svelte').Snippet;
  } = $props();

  let submitting = $state(false);
  let isSubmitting = $derived(submitting || loading);

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    if (!onSubmit || isSubmitting) return;
    submitting = true;
    try {
      await onSubmit(e);
      toast.success(successMessage);
      onSuccess?.();
    } catch (err) {
      const msg = err instanceof Error ? err.message : errorMessage;
      toast.error(msg);
      onError?.(err instanceof Error ? err : new Error(String(err)));
    } finally {
      submitting = false;
    }
  }
</script>

<form onsubmit={handleSubmit} novalidate class="space-y-4">
  {@render children?.()}
  {#if submitLabel}
    <Button type="submit" {disabled} loading={isSubmitting} class="mt-4">{submitLabel}</Button>
  {/if}
</form>
