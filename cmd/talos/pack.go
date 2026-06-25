package main

import (
	"github.com/aleconstancio/talos/extensions/packs/cli"
)

func runValidate(dir string) error {
	return cli.RunValidate(dir)
}

func runDump(dir string) error {
	return cli.RunDump(dir)
}

func runEval(dir string) error {
	return cli.RunEval(dir)
}

func runSchema() error {
	return cli.RunSchema()
}
