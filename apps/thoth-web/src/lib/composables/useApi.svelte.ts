import { createAuth, createApiClient, createQuery, type CreateQueryOptions, type QueryResult } from '@thoth/bindrunes';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8000';

let cachedAuth: ReturnType<typeof createAuth> | null = null;

function getAuth() {
  if (!cachedAuth) {
    cachedAuth = createAuth();
  }
  return cachedAuth;
}

let cachedApi: ReturnType<typeof createApiClient> | null = null;

function getApi() {
  if (!cachedApi) {
    const auth = getAuth();
    cachedApi = createApiClient({
      baseUrl: API_URL,
      getToken: () => auth.token,
    });
  }
  return cachedApi;
}

export function useApi() {
  return {
    auth: getAuth(),
    api: getApi(),
  };
}

export function useAuthenticatedQuery<TData>(
  options: Omit<CreateQueryOptions<TData>, 'fetcher'> & {
    fetcher: (api: ReturnType<typeof createApiClient>) => Promise<TData>;
  }
): QueryResult<TData> {
  const { api } = useApi();
  const queryOptions: CreateQueryOptions<TData> = {
    ...options,
    fetcher: () => options.fetcher(api),
  };
  return createQuery<TData>(queryOptions);
}

export { API_URL };
