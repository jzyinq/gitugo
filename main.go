package main

import (
	"github.com/jzyinq/gitugo/gitugo"
	"github.com/urfave/cli/v2"
	"log"
	"os"
)

// version is set by the release workflow from the tag (-X main.version).
var version = "dev"

func main() {
	app := &cli.App{
		Name:     "gitugo",
		Usage:    "CLI tool for searching github organization or personal repositories using fzf",
		Version:  version,
		Flags:    []cli.Flag{gitugo.OrgFlag()},
		Before:   gitugo.ApplyOrgFlag,
		Commands: []*cli.Command{gitugo.RofiCommand, gitugo.ListCommand},
		Action:   gitugo.FindRepositoryAction,
	}
	err := app.Run(os.Args)
	if err != nil {
		log.Fatal(err)
	}
}
