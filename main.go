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
		Usage:    "CLI tool for searching github organization repositories using fzf",
		Version:  "0.2.1",
		Commands: []*cli.Command{gitugo.RofiCommand},
		Action:   gitugo.FindRepositoryAction,
	}
	err := app.Run(os.Args)
	if err != nil {
		log.Fatal(err)
	}
}
