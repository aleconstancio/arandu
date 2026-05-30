package service

// AuthService
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type LoginResponse struct {
	Token  string     `json:"token"`
	User   UserInfo   `json:"user"`
	Tenant TenantInfo `json:"tenant"`
}
type UserInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}
type TenantInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// EventService
type Event struct {
	ID               string  `json:"id"`
	Assunto          string  `json:"assunto"`
	Remetente        string  `json:"remetente"`
	RecebidoEm       string  `json:"recebido_em"`
	Teor             string  `json:"teor"`
	Confianca        float64 `json:"confianca"`
	ProcessoSugerido string  `json:"processo_sugerido"`
}
type PromoteRequest struct {
	EventID string `json:"event_id"`
	CNJ     string `json:"cnj"`
}

// DossierService
type Dossier struct {
	ID                string     `json:"id"`
	ProcessoID        string     `json:"processo_id"`
	ModoSincronizacao string     `json:"modo_sincronizacao"`
	Origem            string     `json:"origem"`
	StatusContexto    string     `json:"status_contexto"`
	StatusSync        string     `json:"status_sync"`
	RecentArtifacts   []Artifact `json:"recent_artifacts"`
	Device            DeviceInfo `json:"device"`
}
type Artifact struct {
	Nome      string `json:"nome"`
	Categoria string `json:"categoria"`
	Status    string `json:"status"`
}
type DeviceInfo struct {
	Nome      string `json:"nome"`
	Heartbeat string `json:"heartbeat"`
	LastSync  string `json:"last_sync"`
	Health    string `json:"health"`
	Failure   string `json:"failure,omitempty"`
}

// IngestionService
type IngestionData struct {
	Sources []EmailSource    `json:"sources"`
	Metrics IngestionMetrics `json:"metrics"`
	Alerts  []IngestionAlert `json:"alerts"`
}
type EmailSource struct {
	ID          string `json:"id"`
	Address     string `json:"address"`
	Provider    string `json:"provider"`
	Status      string `json:"status"`
	LastSuccess string `json:"last_success"`
	Mode        string `json:"mode"`
	Ownership   string `json:"ownership"`
}
type IngestionMetrics struct {
	PendingTriage int    `json:"pendingTriage"`
	EventsPerDay  int    `json:"eventsPerDay"`
	ParseFailures int    `json:"parseFailures"`
	AvgLatency    string `json:"avgLatency"`
}
type IngestionAlert struct {
	ID          string `json:"id"`
	Severity    string `json:"severity"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Source      string `json:"source"`
	CreatedAt   string `json:"created_at"`
}

// AuditService
type AuditLog struct {
	ID        string `json:"id"`
	Processo  string `json:"processo"`
	Action    string `json:"action"`
	Detail    string `json:"detail"`
	Operator  string `json:"operator"`
	Timestamp string `json:"timestamp"`
	Integrity string `json:"integrity"`
	Status    string `json:"status"`
}
