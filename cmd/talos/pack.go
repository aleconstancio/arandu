package main

import (
	"context"

	"github.com/aleconstancio/arandu/v2/extensions/packs/cli"
)

func runValidate(ctx context.Context, dir string) error {
	return cli.RunValidate(ctx, dir)
}

func runDump(ctx context.Context, dir string) error {
	return cli.RunDump(ctx, dir)
}

func runEval(ctx context.Context, dir string) error {
	return cli.RunEval(ctx, dir)
}

func runSchema() error {
	return cli.RunSchema()
}
