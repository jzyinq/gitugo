package main

import (
	"github.com/urfave/cli/v2"
	"gitugo/gitugo"
	"log"
	"os"
)

func main() {
	app := &cli.App{
		Name:     "gitugo",
		Usage:    "CLI tool for searching github organization or personal repositories using fzf",
		Version:  "0.3.0",
		Commands: []*cli.Command{gitugo.RofiCommand, gitugo.ListCommand},
		Action:   gitugo.FindRepositoryAction,
	}
	err := app.Run(os.Args)
	if err != nil {
		log.Fatal(err)
	}
}
