package gitugo

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/kirsle/configdir"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

const perPage = 100

var (
	linkPattern    = regexp.MustCompile(`<([^>]*)>;\s*rel="([^"]*)"`)
	pageNumPattern = regexp.MustCompile(`[&?]page=([0-9]+)`)

	accountKeyOnce sync.Once
	accountKey     string

	// set by SetOrganization (the --org flag), takes precedence over env
	orgOverride    string
	orgOverrideSet bool
)

type Repositories struct{ sync.Map }

func (r *Repositories) UnmarshalJSON(data []byte) error {
	var tmpMap map[string]Repository
	if err := json.Unmarshal(data, &tmpMap); err != nil {
		return err
	}
	for key, value := range tmpMap {
		r.Store(key, value)
	}
	return nil
}

func (r *Repositories) MarshalJSON() ([]byte, error) {
	tmpMap := make(map[string]Repository)
	r.Range(func(k, v any) bool {
		tmpMap[k.(string)] = v.(Repository)
		return true
	})
	return json.MarshalIndent(tmpMap, "", " ")
}

type Repository struct {
	Name      string `json:"name"`
	FullName  string `json:"full_name"`
	SshUrl    string `json:"ssh_url"`
	Url       string `json:"url"`
	CreatedAt string `json:"created_at"`
}

// apiRepository mirrors a single entry of the github api repository list endpoints
type apiRepository struct {
	Name      string `json:"name"`
	FullName  string `json:"full_name"`
	SshUrl    string `json:"ssh_url"`
	HtmlUrl   string `json:"html_url"`
	CreatedAt string `json:"created_at"`
}

func (a apiRepository) toRepository() Repository {
	return Repository{
		Name:      a.Name,
		FullName:  a.FullName,
		SshUrl:    a.SshUrl,
		Url:       a.HtmlUrl,
		CreatedAt: a.CreatedAt,
	}
}

type printer func(repository Repository)

func printFzf(in io.WriteCloser) printer {
	return func(repo Repository) {
		fmt.Fprintln(in, repo.Name)
	}
}

func printRofi(repository Repository) {
	fmt.Printf("%s\000\n", repository.Name)
}

func printLine(repository Repository) {
	fmt.Println(repository.Name)
}

func printNull(repository Repository) {}

// githubToken returns the api token from GITHUB_TOKEN env variable,
// falling back to `gh auth token` when it is not set
func githubToken() string {
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		return token
	}
	out, err := exec.Command("gh", "auth", "token").Output()
	if err == nil {
		if token := strings.TrimSpace(string(out)); token != "" {
			return token
		}
	}
	fmt.Println("env GITHUB_TOKEN is not set and `gh auth token` fallback failed")
	os.Exit(1)
	return ""
}

// SetOrganization overrides GITHUB_ORGANIZATION, an empty value forces
// personal mode. It must run before the first cache path lookup, because
// accountKeyValue resolves the account only once.
func SetOrganization(org string) {
	orgOverride, orgOverrideSet = org, true
}

// organization returns the organization set by SetOrganization, or else
// the value of GITHUB_ORGANIZATION env variable; empty value means personal
// mode (repositories of the authenticated user)
func organization() string {
	if orgOverrideSet {
		return orgOverride
	}
	return os.Getenv("GITHUB_ORGANIZATION")
}

func requestHeaders() map[string]string {
	return map[string]string{
		"Authorization": "token " + githubToken(),
		"Accept":        "application/vnd.github.v3+json",
	}
}

// listReposUrl returns the first page of the repository list:
// organization repositories when GITHUB_ORGANIZATION is set,
// otherwise repositories of the authenticated user (personal mode).
// /user/repos also returns organization and collaborator repositories,
// affiliation=owner restricts it to repositories owned by the user.
func listReposUrl() string {
	query := fmt.Sprintf("per_page=%d&sort=created&direction=desc", perPage)
	if org := organization(); org != "" {
		return "https://api.github.com/orgs/" + url.PathEscape(org) + "/repos?" + query
	}
	return "https://api.github.com/user/repos?affiliation=owner&" + query
}

// accountKeyValue isolates the cache between accounts:
// organization name in organization mode, hash of the token in personal mode
func accountKeyValue() string {
	accountKeyOnce.Do(func() {
		if org := organization(); org != "" {
			accountKey = "org-" + sanitizeFileName(org)
			return
		}
		sum := sha256.Sum256([]byte(githubToken()))
		accountKey = "user-" + hex.EncodeToString(sum[:])[:12]
	})
	return accountKey
}

func sanitizeFileName(name string) string {
	var builder strings.Builder
	for _, r := range name {
		if r == '-' || r == '.' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
		} else {
			builder.WriteRune('_')
		}
	}
	return builder.String()
}

func getCacheFilePath() string {
	path := configdir.LocalCache("gitugo")
	if err := configdir.MakePath(path); err != nil {
		panic(err)
	}
	return filepath.Join(path, "repos-"+accountKeyValue()+".json")
}

func GetRepositories(repositories *Repositories, printer printer) {
	GetRepositoriesFromCache(getCacheFilePath(), repositories, printer)

	// check if there are some updates
	if !GetLatestRepositories(repositories, printer) {
		GetAllRepositories(repositories, printer)
	}

	// save founded repos to file
	jsonString, err := repositories.MarshalJSON()
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(getCacheFilePath(), jsonString, os.ModePerm); err != nil {
		fmt.Fprintf(os.Stderr, "cannot save cache file: %v\n", err)
	}
}

func GetRepositoriesFromCache(cacheFilePath string, repositories *Repositories, printer printer) {
	// print those entries
	reposFile, err := os.ReadFile(cacheFilePath)
	if err != nil {
		return
	}
	if err := repositories.UnmarshalJSON(reposFile); err != nil {
		// corrupted cache, ignore it and fetch from github again
		*repositories = Repositories{}
		return
	}
	repositories.Range(func(_, v any) bool {
		printer(v.(Repository))
		return true
	})
}

func GetAllRepositories(repositories *Repositories, printer printer) {
	pages := getRepositoryPages()
	waitGroup := sync.WaitGroup{}
	for _, page := range pages[1:] {
		waitGroup.Add(1)
		go func(page string) {
			defer waitGroup.Done()
			response := SendHttpRequest(http.MethodGet, page, nil, requestHeaders(), http.StatusOK)
			defer response.Body.Close()
			var pageResponse []apiRepository
			if err := json.Unmarshal(GetResponseBody(response), &pageResponse); err != nil {
				fmt.Fprintf(os.Stderr, "unexpected response from %s: %v\n", page, err)
				return
			}
			for _, repo := range pageResponse {
				newRepository := repo.toRepository()
				repositories.Store(repo.Name, newRepository)
				printer(newRepository)
			}
		}(page)
	}
	waitGroup.Wait()
}

func GetLatestRepositories(repositories *Repositories, printer printer) bool {
	response := SendHttpRequest(http.MethodGet, listReposUrl(), nil, requestHeaders(), http.StatusOK)
	defer response.Body.Close()
	var pageResponse []apiRepository
	if err := json.Unmarshal(GetResponseBody(response), &pageResponse); err != nil {
		fmt.Fprintf(os.Stderr, "unexpected response from %s: %v\n", listReposUrl(), err)
		return false
	}
	for _, repo := range pageResponse {
		if _, loaded := repositories.Load(repo.Name); loaded {
			return true
		}
		newRepository := repo.toRepository()
		repositories.Store(repo.Name, newRepository)
		printer(newRepository)
	}
	return false
}

func getRepositoryPages() []string {
	firstPage := listReposUrl()
	response := SendHttpRequest(http.MethodGet, firstPage, nil, requestHeaders(), http.StatusOK)
	defer response.Body.Close()
	linkHeaders := response.Header.Values("Link")
	if len(linkHeaders) == 0 {
		// single page of results, no pagination in response
		return []string{firstPage}
	}
	return getLinksFromHeader(linkHeaders[0], firstPage)
}

func getLinksFromHeader(linkHeader string, firstPage string) []string {
	pages := make(map[string]string, 2)
	for _, match := range linkPattern.FindAllStringSubmatch(linkHeader, -1) {
		pages[match[2]] = match[1]
	}
	last, found := pages["last"]
	if !found {
		return []string{firstPage}
	}
	pageNumberMatch := pageNumPattern.FindStringSubmatch(last)
	if pageNumberMatch == nil {
		return []string{firstPage}
	}
	pageCount, err := strconv.Atoi(pageNumberMatch[1])
	if err != nil {
		return []string{firstPage}
	}
	linkWithoutPage := strings.Replace(last, pageNumberMatch[0], "", 1)
	var links []string
	for i := 1; i <= pageCount; i++ {
		links = append(links, fmt.Sprintf("%s&page=%d", linkWithoutPage, i))
	}
	return links
}
