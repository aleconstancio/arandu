package service

import (
	"context"
	"database/sql"
)

type EventService struct {
	db *sql.DB
}

func NewEventService(db *sql.DB) *EventService {
	return &EventService{db: db}
}

var mockEvents = []Event{
	{
		ID:        "EVT-2026-0041",
		Assunto:   "Despacho Inicial - Réplica à Contestação",
		Remetente: "serventia.civel@tjsp.jus.br",
		RecebidoEm: "2026-05-19T19:29:12Z",
		Teor: "Despacho / Ato Ordinatório:\nServentia Cível Central do TJSP.\n\nIntime-se a parte contrária para, querendo, apresentar réplica à contestação no prazo de 15 (quinze) dias úteis.\n\n...",
		Confianca:       92,
		ProcessoSugerido: "1029381-45.2026.8.26.0100",
	},
	{
		ID:        "EVT-2026-0038",
		Assunto:   "Intimação - Prazo para Manifestação",
		Remetente: "cartorio.civel@tjsp.jus.br",
		RecebidoEm: "2026-05-19T18:12:00Z",
		Teor:       "Ficam as partes intimadas para se manifestarem sobre os documentos juntados pela parte autora, no prazo de 5 (cinco) dias.",
		Confianca:       78,
		ProcessoSugerido: "2019482-12.2026.8.26.0000",
	},
	{
		ID:        "EVT-2026-0032",
		Assunto:   "Despacho Interlocutório",
		Remetente: "gabinete.juiz@tjsp.jus.br",
		RecebidoEm: "2026-05-19T15:40:00Z",
		Teor:       "Vistos etc.\n\nDefiro o pedido de tutela de urgência. Oficie-se.\n\nIntime-se.",
		Confianca:       45,
		ProcessoSugerido: "",
	},
}

func (s *EventService) List(ctx context.Context) ([]Event, error) {
	return mockEvents, nil
}

func (s *EventService) Promote(ctx context.Context, req PromoteRequest) error {
	return nil
}
