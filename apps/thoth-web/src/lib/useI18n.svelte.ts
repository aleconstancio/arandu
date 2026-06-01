import { getContext, setContext } from 'svelte';
import { createI18n, ptBR } from '@thoth/bindrunes';
import type { I18nResult } from '@thoth/bindrunes';

const I18N_KEY = Symbol('i18n');

export function createAppI18n() {
  const i18n = createI18n({
    default: 'pt',
    dicts: { pt: ptBR },
  });
  setContext(I18N_KEY, i18n);
  return i18n;
}

export function useI18n(): I18nResult {
  return getContext<I18nResult>(I18N_KEY);
}
