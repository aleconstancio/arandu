import { createApiClient, createAuth } from '@thoth/ui';

export function useSocialEvents() {
  const auth = createAuth();
  const api = createApiClient({
    baseUrl: import.meta.env.VITE_API_URL || 'http://localhost:8000',
    getToken: () => auth.token,
  });

  let _events = $state<any[]>([]);
  let _loading = $state(true);
  let _selectedId = $state<string>('');

  async function load() {
    _loading = true;
    try {
      const data = await api.get<{ events: any[] }>('/api/events');
      _events = data.events;
      if (data.events.length > 0) {
        _selectedId = data.events[0].id;
      }
    } catch (err) {
      console.error('Failed to fetch events:', err);
    } finally {
      _loading = false;
    }
  }

  async function promote(eventId: string, cnj: string): Promise<void> {
    await api.post('/api/events/promote', { event_id: eventId, cnj });
    _events = _events.filter(e => e.id !== eventId);
    if (_events.length > 0) {
      _selectedId = _events[0].id;
    } else {
      _selectedId = '';
    }
  }

  return {
    get events() { return _events; },
    get loading() { return _loading; },
    get selectedId() { return _selectedId; },
    set selectedId(v: string) { _selectedId = v; },
    load,
    promote,
  };
}
