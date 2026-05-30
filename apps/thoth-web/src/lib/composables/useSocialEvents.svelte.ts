import { useApi } from './useApi.svelte';

export function useSocialEvents() {
  const { api } = useApi();

  let _events = $state<any[]>([]);
  let _loading = $state(true);

  async function load() {
    _loading = true;
    try {
      const data = await api.get<{ events: any[] }>('/api/events');
      _events = data.events;
    } catch (err) {
      console.error('Failed to fetch events:', err);
    } finally {
      _loading = false;
    }
  }

  async function promote(eventId: string, cnj: string): Promise<void> {
    await api.post('/api/events/promote', { event_id: eventId, cnj });
    _events = _events.filter(e => e.id !== eventId);
  }

  return {
    get events() { return _events; },
    get loading() { return _loading; },
    load,
    promote,
  };
}
