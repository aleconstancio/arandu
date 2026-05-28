<script lang="ts">
  interface Props {
    value: string;
    placeholder?: string;
    type?: string;
    label?: string;
    id?: string;
    class?: string;
    error?: string;
    oninput?: (event: Event) => void;
    [key: string]: any;
  }

  let { 
    value = $bindable(), 
    placeholder = '', 
    type = 'text', 
    label = '', 
    id = '', 
    class: className = '', 
    error = '',
    oninput,
    ...rest 
  }: Props = $props();
</script>

<div class="input-container {className}">
  {#if label}
    <label for={id} class="input-label">{label}</label>
  {/if}
  <input 
    {id}
    {type} 
    {placeholder} 
    bind:value 
    class="glass-input {error ? 'has-error' : ''}" 
    {oninput}
    {...rest}
  />
  {#if error}
    <span class="error-message">{error}</span>
  {/if}
</div>

<style>
  .input-container {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    width: 100%;
  }

  .input-label {
    font-size: 0.875rem;
    font-weight: 500;
    color: var(--text-secondary);
    letter-spacing: 0.025em;
  }

  .glass-input {
    background: rgba(255, 255, 255, 0.03);
    border: 1px solid var(--glass-border);
    border-radius: var(--radius-md);
    padding: 0.75rem 1rem;
    color: var(--text-primary);
    font-family: var(--font-sans);
    font-size: 0.95rem;
    outline: none;
    transition: border-color var(--transition-fast), background-color var(--transition-fast), box-shadow var(--transition-fast);
  }

  .glass-input:focus {
    background: rgba(255, 255, 255, 0.05);
    border-color: var(--accent-violet);
    box-shadow: 0 0 12px var(--accent-violet-glow);
  }

  .glass-input.has-error {
    border-color: var(--state-danger);
  }

  .error-message {
    font-size: 0.75rem;
    color: var(--state-danger);
  }
</style>
