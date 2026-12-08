package gitugo

import (
	"bytes"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// runs against live github api when GITHUB_TOKEN (or gh cli) is available
func TestGetRepositories(t *testing.T) {
	if os.Getenv("GITHUB_TOKEN") == "" {
		if out, err := exec.Command("gh", "auth", "token").Output(); err != nil || len(bytes.TrimSpace(out)) == 0 {
			t.Skip("no github token available (set GITHUB_TOKEN or login with gh)")
		}
	}

	var repositories Repositories
	GetRepositories(&repositories, printNull)

	count := 0
	repositories.Range(func(_, _ any) bool {
		count++
		return true
	})
	if count == 0 {
		t.Fatal("no repositories fetched")
	}
	t.Logf("fetched %d repositories for account %s", count, accountKeyValue())
}

func TestListReposUrl(t *testing.T) {
	t.Setenv("GITHUB_ORGANIZATION", "")
	personal := listReposUrl()
	if !strings.HasPrefix(personal, "https://api.github.com/user/repos?") {
		t.Errorf("unexpected personal url: %s", personal)
	}
	if !strings.Contains(personal, "affiliation=owner") {
		t.Errorf("personal url must restrict to owned repositories: %s", personal)
	}

	t.Setenv("GITHUB_ORGANIZATION", "my-org")
	org := listReposUrl()
	if !strings.HasPrefix(org, "https://api.github.com/orgs/my-org/repos?") {
		t.Errorf("unexpected organization url: %s", org)
	}
	if strings.Contains(org, "affiliation") {
		t.Errorf("organization url must not contain affiliation: %s", org)
	}
}

func TestGetLinksFromHeader(t *testing.T) {
	firstPage := "https://api.github.com/user/repos?affiliation=owner&per_page=100&sort=created&direction=desc"
	header := `<` + firstPage + `&page=2>; rel="next", <` + firstPage + `&page=3>; rel="last"`

	pages := getLinksFromHeader(header, firstPage)
	if len(pages) != 3 {
		t.Fatalf("expected 3 pages, got %d: %v", len(pages), pages)
	}
	for i, page := range pages {
		expected := firstPage + "&page=" + strconv.Itoa(i+1)
		if page != expected {
			t.Errorf("page %d: expected %s, got %s", i+1, expected, page)
		}
	}
}
