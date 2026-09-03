package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/gateway"
)

type StockInput struct {
	Symbol string `json:"symbol" description:"Stock ticker symbol (e.g. AAPL, GOOGL)"`
}

type PortfolioInput struct {
	Symbols []string `json:"symbols" description:"List of stock ticker symbols"`
}

func main() {
	registry := gateway.NewToolRegistry(slog.Default())

	// Register a tool that looks up a stock price.
	registry.Register(gateway.NewFuncTool[StockInput](
		"get_stock_price",
		"Get the current price of a stock by ticker symbol",
		func(ctx context.Context, input StockInput) (any, error) {
			// In production, call a real market data API here.
			return map[string]any{
				"symbol": input.Symbol,
				"price":  142.50,
				"ts":     time.Now().Format(time.RFC3339),
			}, nil
		},
	))

	// Register a tool that returns a portfolio summary.
	registry.Register(gateway.NewFuncTool[PortfolioInput](
		"portfolio_summary",
		"Get a summary of multiple stock positions",
		func(ctx context.Context, input PortfolioInput) (any, error) {
			positions := make([]map[string]any, len(input.Symbols))
			for i, sym := range input.Symbols {
				positions[i] = map[string]any{
					"symbol": sym,
					"price":  100.0 + float64(i)*10,
					"change": fmt.Sprintf("+%.1f%%", float64(i)*0.5),
				}
			}
			return map[string]any{"positions": positions}, nil
		},
	))

	server := gateway.NewMCPServer(registry)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		time.Sleep(100 * time.Millisecond)
		fmt.Fprintln(os.Stderr, "Custom tool MCP server ready")
	}()

	if err := server.ServeStdio(ctx); err != nil && err != context.Canceled {
		slog.Error("MCP server failed", "error", err)
		os.Exit(1)
	}
}
