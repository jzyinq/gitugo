package gitugo

import (
	"fmt"
	"github.com/eiannone/keyboard"
	"github.com/urfave/cli/v2"
	"io"
)

var FindRepositoryAction = func(c *cli.Context) error {
	var repositories Repositories

	filtered := WithFilter("fzf", func(in io.WriteCloser) {
		GetRepositories(&repositories, printFzf(in))
	})

	repo, found := repositories.Load(filtered[0])
	if found {
		fmt.Printf("Actions:\n" +
			"open in (g)ithub\n" +
			"open in (t)ravis\n" +
			"(c)lone\n")

		char, _, err := keyboard.GetSingleKey()
		if err != nil {
			panic(err)
		}
		gitugoActions(char, repo.(Repository))
	}

	return nil
}

func gitugoActions(char rune, repository Repository) {
	switch char {
	case 'g':
		OpenUrl(repository.Url)
	case 't':
		OpenUrl(fmt.Sprintf("https://travis-ci.com/github/%s", repository.FullName))
	case 'c':
		RunCmd(fmt.Sprintf("git clone --progress %s", repository.SshUrl))
	}
}

var RofiCommand = &cli.Command{
	Name:  "rofi",
	Usage: "Rofi compatible list",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "action",
			Value: "g",
			Usage: "choose action of rofi mode (g,t,c)",
		},
	},
	Action: func(context *cli.Context) error {
		selectedRepo := context.Args().Get(0)
		var repositories Repositories
		if selectedRepo != "" {
			action := context.String("action")
			if action != "g" && action != "t" && action != "c" {
				return fmt.Errorf("unknown action %q, expected one of: g, t, c", action)
			}
			GetRepositoriesFromCache(getCacheFilePath(), &repositories, printNull)
			repo, found := repositories.Load(selectedRepo)
			if !found {
				return fmt.Errorf("repository %s not found in cache", selectedRepo)
			}
			gitugoActions(rune(action[0]), repo.(Repository))
			return nil
		}
		fmt.Printf("\x00prompt\x1fgitugo\n")
		GetRepositoriesFromCache(getCacheFilePath(), &repositories, printRofi)

		return nil
	},
}
