package telegram

import (
	"context"
	"fmt"
	"os"
	"strconv"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/aleconstancio/arandu/v2/engine/providers/socialiface"
)

type Config struct {
	BotToken string
	ChatID   int64
}

type Provider struct {
	bot    *tgbotapi.BotAPI
	chatID int64
}

// New creates a new Telegram provider from the given config.
// Returns an error if required fields are missing or the bot token is invalid.
func New(cfg Config) (*Provider, error) {
	if cfg.BotToken == "" {
		return nil, fmt.Errorf("telegram: bot token is required")
	}

	bot, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		return nil, fmt.Errorf("telegram: invalid bot token: %w", err)
	}

	p := &Provider{
		bot:    bot,
		chatID: cfg.ChatID,
	}
	socialiface.Register(p)
	return p, nil
}

// FromEnv creates a new Telegram provider from environment variables.
// Returns nil if TELEGRAM_BOT_TOKEN is not set.
func FromEnv() *Provider {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return nil
	}

	chatIDStr := os.Getenv("TELEGRAM_CHAT_ID")
	chatID, _ := strconv.ParseInt(chatIDStr, 10, 64)

	p, err := New(Config{
		BotToken: token,
		ChatID:   chatID,
	})
	if err != nil {
		return nil
	}
	return p
}

func (p *Provider) Name() string { return "telegram" }

func (p *Provider) Post(ctx context.Context, req socialiface.PostRequest) (*socialiface.PostResponse, error) {
	if p.chatID == 0 {
		return nil, fmt.Errorf("telegram: no chat ID configured")
	}

	msg := tgbotapi.NewMessage(p.chatID, req.Content)
	result, err := p.bot.Send(msg)
	if err != nil {
		return nil, fmt.Errorf("telegram send: %w", err)
	}

	return &socialiface.PostResponse{
		PostID:     fmt.Sprintf("%d", result.MessageID),
		ReleaseURL: fmt.Sprintf("https://t.me/c/%d/%d", p.chatID, result.MessageID),
	}, nil
}

func (p *Provider) Reply(ctx context.Context, parentID string, content string) (*socialiface.PostResponse, error) {
	msgID, err := strconv.Atoi(parentID)
	if err != nil {
		return nil, fmt.Errorf("telegram: invalid parent ID: %w", err)
	}

	msg := tgbotapi.NewMessage(p.chatID, content)
	msg.ReplyToMessageID = msgID

	result, err := p.bot.Send(msg)
	if err != nil {
		return nil, fmt.Errorf("telegram reply: %w", err)
	}

	return &socialiface.PostResponse{
		PostID:     fmt.Sprintf("%d", result.MessageID),
		ReleaseURL: fmt.Sprintf("https://t.me/c/%d/%d", p.chatID, result.MessageID),
	}, nil
}

func (p *Provider) SearchMentions(ctx context.Context, query string) ([]socialiface.Mention, error) {
	return nil, fmt.Errorf("telegram: mention search not supported")
}
