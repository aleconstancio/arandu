CREATE TABLE IF NOT EXISTS dossiers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    processo_id TEXT NOT NULL,
    modo_sincronizacao TEXT NOT NULL DEFAULT 'bidirectional',
    origem TEXT NOT NULL DEFAULT '',
    status_contexto TEXT NOT NULL DEFAULT 'insufficient',
    status_sync TEXT NOT NULL DEFAULT 'synced',
    organization_id UUID NOT NULL REFERENCES organizations(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_dossiers_organization ON dossiers(organization_id);
CREATE INDEX IF NOT EXISTS idx_dossiers_processo ON dossiers(processo_id);
