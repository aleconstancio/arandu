package seed

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/aleconstancio/thoth/infra/auth"
	"github.com/aleconstancio/thoth/infra/db"
	"github.com/aleconstancio/thoth/util/idgen"
)

type Config struct {
	AdminEmail    string
	AdminPassword string
}

func Run(ctx context.Context, database *sql.DB, cfg Config) error {
	repo := db.NewAuthRepository(database)

	organization, err := repo.GetOrganizationBySlug(ctx, "default")
	if err != nil {
		return err
	}
	if organization != nil {
		log.Println("seed: default organization already exists, skipping")
		return nil
	}

	organizationID := idgen.NewID()
	err = repo.CreateOrganization(ctx, organizationID, "Default", "default")
	if err != nil {
		return err
	}

	userID := idgen.NewID()
	hash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}
	err = repo.CreateUser(ctx, userID, cfg.AdminEmail, hash, "Admin")
	if err != nil {
		return err
	}

	err = repo.AddUserToOrganization(ctx, userID, organizationID, "admin")
	if err != nil {
		return err
	}

	log.Printf("seed: created default organization (%s) and admin user (%s)", organizationID, cfg.AdminEmail)

	if err := seedEvents(ctx, database, organizationID); err != nil {
		return err
	}
	if err := seedDossiers(ctx, database, organizationID); err != nil {
		return err
	}
	if err := seedIngestion(ctx, database, organizationID); err != nil {
		return err
	}
	if err := seedAuditLogs(ctx, database, organizationID); err != nil {
		return err
	}

	log.Println("seed: mock data inserted for events, dossiers, ingestion, and audit")
	return nil
}

func seedEvents(ctx context.Context, db *sql.DB, organizationID string) error {
	now := time.Now()
	events := []struct {
		id       string
		assunto  string
		remetente string
		teor     string
		confianca float64
		processo  string
		recebido  time.Time
	}{
		{
			id: idgen.NewID(), assunto: "Despacho Inicial - Réplica à Contestação",
			remetente: "serventia.civel@tjsp.jus.br",
			teor:      "Despacho / Ato Ordinatório:\nServentia Cível Central do TJSP.\n\nIntime-se a parte contrária para, querendo, apresentar réplica à contestação no prazo de 15 (quinze) dias úteis.",
			confianca: 92, processo: "1029381-45.2026.8.26.0100",
			recebido: now.Add(-30 * time.Minute),
		},
		{
			id: idgen.NewID(), assunto: "Intimação - Prazo para Manifestação",
			remetente: "cartorio.civel@tjsp.jus.br",
			teor:      "Ficam as partes intimadas para se manifestarem sobre os documentos juntados pela parte autora, no prazo de 5 (cinco) dias.",
			confianca: 78, processo: "2019482-12.2026.8.26.0000",
			recebido: now.Add(-90 * time.Minute),
		},
		{
			id: idgen.NewID(), assunto: "Despacho Interlocutório",
			remetente: "gabinete.juiz@tjsp.jus.br",
			teor:      "Vistos etc.\n\nDefiro o pedido de tutela de urgência. Oficie-se.\n\nIntime-se.",
			confianca: 45, processo: "",
			recebido: now.Add(-4 * time.Hour),
		},
	}

	for _, e := range events {
		_, err := db.ExecContext(ctx,
			`INSERT INTO events (id, assunto, remetente, recebido_em, teor, confianca, processo_sugerido, status, organization_id)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending', $8)
			 ON CONFLICT DO NOTHING`,
			e.id, e.assunto, e.remetente, e.recebido, e.teor, e.confianca, e.processo, organizationID)
		if err != nil {
			return err
		}
	}
	return nil
}

func seedDossiers(ctx context.Context, db *sql.DB, organizationID string) error {
	now := time.Now()
	dossiers := []struct {
		id               string
		processoID       string
		modoSincronizacao string
		origem           string
		statusContexto   string
		statusSync       string
	}{
		{idgen.NewID(), "1029381-45.2026.8.26.0100", "offline", "obsidian", "completo", "synced"},
		{idgen.NewID(), "2019482-12.2026.8.26.0000", "cloud", "thoth-sync", "parcial", "synced"},
	}

	for _, d := range dossiers {
		_, err := db.ExecContext(ctx,
			`INSERT INTO dossiers (id, processo_id, modo_sincronizacao, origem, status_contexto, status_sync, organization_id, updated_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 ON CONFLICT DO NOTHING`,
			d.id, d.processoID, d.modoSincronizacao, d.origem, d.statusContexto, d.statusSync, organizationID, now)
		if err != nil {
			return err
		}
	}
	return nil
}

func seedIngestion(ctx context.Context, db *sql.DB, organizationID string) error {
	now := time.Now()

	sources := []struct {
		id      string
		address string
		provider string
		status  string
		mode    string
	}{
		{idgen.NewID(), "ale.adv@thoth.adv.br", "gmail", "connected", "push"},
		{idgen.NewID(), "contato@bancada.adv.br", "outlook", "error", "poll"},
	}

	for _, s := range sources {
		_, err := db.ExecContext(ctx,
			`INSERT INTO ingestion_sources (id, address, provider, status, last_success, mode, ownership, organization_id)
			 VALUES ($1, $2, $3, $4, $5, $6, 'individual', $7)
			 ON CONFLICT DO NOTHING`,
			s.id, s.address, s.provider, s.status, now.Add(-5*time.Minute), s.mode, organizationID)
		if err != nil {
			return err
		}
	}

	alerts := []struct {
		id          string
		severity    string
		title       string
		description string
		source      string
	}{
		{idgen.NewID(), "warning", "Outlook rate limit detected",
			"Microsoft Graph API returned 429 Too Many Requests. Retry in 60s.", "contato@bancada.adv.br"},
		{idgen.NewID(), "info", "New email source detected",
			"Unrecognized sender domain 'advocacia.xyz' — review allowlist.", "system"},
	}

	for _, a := range alerts {
		_, err := db.ExecContext(ctx,
			`INSERT INTO ingestion_alerts (id, severity, title, description, source, organization_id, created_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 ON CONFLICT DO NOTHING`,
			a.id, a.severity, a.title, a.description, a.source, organizationID, now.Add(-30*time.Minute))
		if err != nil {
			return err
		}
	}
	return nil
}

func seedAuditLogs(ctx context.Context, db *sql.DB, organizationID string) error {
	now := time.Now()
	logs := []struct {
		id        string
		processo  string
		action    string
		detail    string
		operator  string
		status    string
		createdAt time.Time
	}{
		{idgen.NewID(), "1029381-45.2026.8.26.0100", "context.promote",
			"Evento promovido a contexto do processo", "admin@thoth.local", "success", now.Add(-30 * time.Minute)},
		{idgen.NewID(), "2019482-12.2026.8.26.0000", "dossier.sync",
			"Sincronização manual acionada para dispositivo", "admin@thoth.local", "success", now.Add(-90 * time.Minute)},
		{idgen.NewID(), "", "ingestion.source.error",
			"Falha de conexão com Outlook: Microsoft Graph API 429", "system", "warning", now.Add(-2 * time.Hour)},
	}

	for _, l := range logs {
		_, err := db.ExecContext(ctx,
			`INSERT INTO audit_logs (id, processo, action, detail, operator, integrity, status, organization_id, created_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			 ON CONFLICT DO NOTHING`,
			l.id, l.processo, l.action, l.detail, l.operator, "sha256:seeded", l.status, organizationID, l.createdAt)
		if err != nil {
			return err
		}
	}
	return nil
}
