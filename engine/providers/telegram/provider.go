package telegram

import (
	"context"
	"fmt"
	"os"
	"strconv"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/aleconstancio/talos/engine/providers/socialiface"
)

type Provider struct {
	bot    *tgbotapi.BotAPI
	chatID int64
}

// New creates a new Telegram provider and registers it with the global registry.
// Returns nil if TELEGRAM_BOT_TOKEN is not set.
func New() *Provider {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return nil
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil
	}

	chatIDStr := os.Getenv("TELEGRAM_CHAT_ID")
	chatID, _ := strconv.ParseInt(chatIDStr, 10, 64)

	p := &Provider{
		bot:    bot,
		chatID: chatID,
	}
	socialiface.Register(p)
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
