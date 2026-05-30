import { createApiClient, createAuth } from '@thoth/ui';

export function useTriageData() {
  const auth = createAuth();
  const api = createApiClient({
    baseUrl: import.meta.env.VITE_API_URL || 'http://localhost:8000',
    getToken: () => auth.token,
  });

  let _events = $state<any[]>([]);
  let _dossiers = $state<any[]>([]);
  let _auditLogs = $state<any[]>([]);
  let _loading = $state(true);

  async function load() {
    _loading = true;
    try {
      const [eventData, dossierData, auditData] = await Promise.all([
        api.get<{ events: any[] }>('/api/events').catch(() => ({ events: [] })),
        api.get<{ dossiers: any[] }>('/api/dossiers').catch(() => ({ dossiers: [] })),
        api.get<{ logs: any[] }>('/api/audit/logs').catch(() => ({ logs: [] })),
      ]);
      _events = eventData.events;
      _dossiers = dossierData.dossiers;
      _auditLogs = auditData.logs;
    } catch (err) {
      console.error('Failed to load triage data:', err);
    } finally {
      _loading = false;
    }
  }

  return {
    get events() { return _events; },
    get dossiers() { return _dossiers; },
    get auditLogs() { return _auditLogs; },
    get loading() { return _loading; },
    load,
  };
}
