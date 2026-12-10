package gitugo

import (
	"testing"

	"github.com/urfave/cli/v2"
)

// resolvedOrganization runs a minimal app wired like main.go and returns
// the organization seen by the subcommand action
func resolvedOrganization(t *testing.T, args ...string) string {
	t.Helper()
	orgOverride, orgOverrideSet = "", false
	t.Cleanup(func() { orgOverride, orgOverrideSet = "", false })

	var got string
	app := &cli.App{
		Name:   "gitugo",
		Flags:  []cli.Flag{OrgFlag()},
		Before: ApplyOrgFlag,
		Commands: []*cli.Command{{
			Name:   "rofi",
			Flags:  []cli.Flag{OrgFlag()},
			Before: ApplyOrgFlag,
			Action: func(*cli.Context) error {
				got = organization()
				return nil
			},
		}},
	}
	if err := app.Run(append([]string{"gitugo"}, args...)); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestOrgFlag(t *testing.T) {
	t.Setenv("GITHUB_ORGANIZATION", "env-org")

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"env only", []string{"rofi"}, "env-org"},
		{"before subcommand", []string{"--org", "flag-org", "rofi"}, "flag-org"},
		{"after subcommand", []string{"rofi", "--org", "flag-org"}, "flag-org"},
		{"after subcommand wins", []string{"--org", "outer", "rofi", "--org", "inner"}, "inner"},
		{"empty forces personal mode", []string{"rofi", "--org", ""}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolvedOrganization(t, tc.args...); got != tc.want {
				t.Errorf("organization() = %q, want %q", got, tc.want)
			}
		})
	}
}
