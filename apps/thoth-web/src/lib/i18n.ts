import { createI18n, ptBR } from '@thoth/bindrunes';

export const i18n = createI18n({
  default: 'pt',
  dicts: { pt: ptBR },
});

export const t = i18n.t;
