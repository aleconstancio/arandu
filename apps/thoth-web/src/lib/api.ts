import { createApiClient, createAuth } from '@thoth/bindrunes';

export const auth = createAuth();
export const api = createApiClient({
  baseUrl: import.meta.env.VITE_API_URL || 'http://localhost:8000',
  getToken: () => auth.token,
});
