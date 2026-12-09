package gitugo

import (
	"fmt"
	"github.com/eiannone/keyboard"
	"github.com/urfave/cli/v2"
	"io"
	"os"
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
	case 'c':
		RunCmd(fmt.Sprintf("git clone --progress %s", repository.SshUrl))
	}
}

var ListCommand = &cli.Command{
	Name:  "list",
	Usage: "Print repository names, one per line, for launchers like rofinq",
	Action: func(context *cli.Context) error {
		var repositories Repositories
		if _, err := os.Stat(getCacheFilePath()); err != nil {
			// no cache yet: fetch silently so a launcher's first run is not empty
			// (a rofinq `list` command dies after its 5s timeout, so keep the
			// steady-state path below cache-only)
			GetRepositories(&repositories, printNull)
			repositories.Range(func(_, v any) bool {
				printLine(v.(Repository))
				return true
			})
			return nil
		}
		GetRepositoriesFromCache(getCacheFilePath(), &repositories, printLine)
		return nil
	},
}

var RofiCommand = &cli.Command{
	Name:  "rofi",
	Usage: "Rofi compatible list",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "action",
			Value: "g",
			Usage: "choose action of rofi mode (g,c)",
		},
	},
	Action: func(context *cli.Context) error {
		selectedRepo := context.Args().Get(0)
		var repositories Repositories
		if selectedRepo != "" {
			action := context.String("action")
			if action != "g" && action != "c" {
				return fmt.Errorf("unknown action %q, expected one of: g, c", action)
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
