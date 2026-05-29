import { toast } from 'svelte-sonner';

export interface AuthStorage {
  getToken(): string | null;
  setToken(token: string): void;
  clearToken(): void;
}

const DEFAULT_STORAGE: AuthStorage = {
  getToken: () => typeof window !== 'undefined' ? localStorage.getItem('thoth_token') : null,
  setToken: (token: string) => { if (typeof window !== 'undefined') localStorage.setItem('thoth_token', token); },
  clearToken: () => { if (typeof window !== 'undefined') localStorage.removeItem('thoth_token'); },
};

/**
 * Reactive auth composable for Svelte 5.
 *
 * Usage:
 * <script>
 *   import { createAuth } from '@thoth/ui';
 *   const auth = createAuth({ storage: { getToken, setToken, clearToken } });
 * </script>
 *
 * {#if auth.isAuthenticated}
 *   <ProtectedContent />
 * {:else}
 *   <Login onLogin={auth.login} />
 * {/if}
 */
export function createAuth(options?: { storage?: AuthStorage; storageKey?: string }) {
  const storage = options?.storage ?? DEFAULT_STORAGE;
  let token = $state<string | null>(storage.getToken());

  const isAuthenticated = $derived(!!token);

  function login(newToken: string) {
    token = newToken;
    storage.setToken(newToken);
  }

  function logout() {
    token = null;
    storage.clearToken();
    toast.info('Sessão encerrada.');
  }

  function setToken(newToken: string) {
    token = newToken;
    storage.setToken(newToken);
  }

  function refreshToken(newToken: string) {
    token = newToken;
    storage.setToken(newToken);
  }

  return {
    get token() { return token; },
    get isAuthenticated() { return isAuthenticated; },
    login,
    logout,
    setToken,
    refreshToken,
  };
}
