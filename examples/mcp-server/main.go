package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/gateway"
)

type WeatherInput struct {
	City string `json:"city" description:"City name to get weather for"`
}

type ForecastInput struct {
	City  string `json:"city" description:"City name"`
	Days  int    `json:"days,omitempty" description:"Number of forecast days (1-7)"`
}

func main() {
	registry := gateway.NewToolRegistry(slog.Default())

	registry.Register(gateway.NewFuncTool[WeatherInput](
		"get_weather",
		"Get current weather for a city",
		func(ctx context.Context, input WeatherInput) (any, error) {
			return map[string]any{
				"city":        input.City,
				"temperature": 22,
				"condition":   "sunny",
				"humidity":    45,
			}, nil
		},
	))

	registry.Register(gateway.NewFuncTool[ForecastInput](
		"get_forecast",
		"Get multi-day weather forecast for a city",
		func(ctx context.Context, input ForecastInput) (any, error) {
			if input.Days <= 0 {
				input.Days = 3
			}
			if input.Days > 7 {
				input.Days = 7
			}
			days := make([]map[string]any, input.Days)
			for i := range days {
				days[i] = map[string]any{
					"day":         fmt.Sprintf("Day %d", i+1),
					"temperature": 20 + i,
					"condition":   "partly cloudy",
				}
			}
			return map[string]any{"city": input.City, "forecast": days}, nil
		},
	))

	server := gateway.NewMCPServer(registry)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		time.Sleep(100 * time.Millisecond)
		fmt.Fprintln(os.Stderr, "MCP server ready")
	}()

	if err := server.ServeStdio(ctx); err != nil && err != context.Canceled {
		slog.Error("MCP server failed", "error", err)
		os.Exit(1)
	}
}
