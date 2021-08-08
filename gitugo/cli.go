package gitugo

import (
	"fmt"
	"github.com/eiannone/keyboard"
	"github.com/urfave/cli/v2"
	"io"
)

var FindRepositoryAction = func(c *cli.Context) error {
	var repositories Repositories

	filtered := WithFilter("fzf -m", func(in io.WriteCloser) {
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
		OpenUrl(fmt.Sprintf("https://github.com/%s", repository.FullName))
		break
	case 't':
		OpenUrl(fmt.Sprintf("https://travis-ci.com/github/%s", repository.FullName))
		break
	case 'c':
		RunCmd(fmt.Sprintf("git clone --progress %s", repository.SshUrl))
		break
	}
}

var RofiCommand = &cli.Command{
	Name:  "rofi",
	Usage: "Rofi compatible list",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "action",
			Value: "g",
			Usage: "choose action of rofi mode (g,t)",
		},
	},
	Action: func(context *cli.Context) error {
		selectedRepo := context.Args().Get(0)
		var repositories Repositories
		if selectedRepo != "" {
			GetRepositoriesFromCache(getCacheFilePath(), &repositories, printNull)
			repo, _ := repositories.Load(selectedRepo)
			gitugoActions(rune(context.String("action")[0]), repo.(Repository))
			return nil
		}
		fmt.Printf("\x00prompt\x1fgitugo\n")
		GetRepositoriesFromCache(getCacheFilePath(), &repositories, printRofi)

		return nil
	},
}
