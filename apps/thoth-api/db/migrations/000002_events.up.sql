CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assunto TEXT NOT NULL,
    remetente TEXT NOT NULL,
    recebido_em TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    teor TEXT NOT NULL,
    confianca DOUBLE PRECISION NOT NULL DEFAULT 0,
    processo_sugerido TEXT,
    status TEXT NOT NULL DEFAULT 'pending',
    cnj TEXT,
    promoted_at TIMESTAMPTZ,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_events_tenant_status ON events(tenant_id, status);
