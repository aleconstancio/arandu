export interface Event {
  id: string;
  assunto: string;
  remetente: string;
  recebido_em: string;
  teor: string;
  confianca: number;
  processo_sugerido: string;
}

export interface Dossier {
  id: string;
  processo_id: string;
  modo_sincronizacao: string;
  origem: string;
  status_contexto: string;
  status_sync: string;
  recent_artifacts: Artifact[];
  device: DeviceInfo;
}

export interface Artifact {
  nome: string;
  categoria: string;
  status: string;
}

export interface DeviceInfo {
  nome: string;
  heartbeat: string;
  last_sync: string;
  health: string;
  failure?: string;
}

export interface EmailSource {
  id: string;
  address: string;
  provider: string;
  status: string;
  last_success: string;
  mode: string;
  ownership: string;
}

export interface IngestionMetrics {
  pendingTriage: number;
  eventsPerDay: number;
  parseFailures: number;
  avgLatency: string;
}

export interface IngestionAlert {
  id: string;
  severity: string;
  title: string;
  description: string;
  source: string;
  created_at: string;
}

export interface IngestionData {
  sources: EmailSource[];
  metrics: IngestionMetrics;
  alerts: IngestionAlert[];
}

export interface AuditLog {
  id: string;
  processo: string;
  action: string;
  detail: string;
  operator: string;
  timestamp: string;
  integrity: string;
  status: string;
}

export interface EventResponse {
  events: Event[];
}
