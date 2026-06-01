import { createI18n, ptBR } from '@thoth/bindrunes';

export const i18n = createI18n({
  default: 'pt-BR',
  dicts: { 'pt-BR': ptBR },
  fallback: 'pt-BR',
});
