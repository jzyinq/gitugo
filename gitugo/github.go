package gitugo

import (
	"encoding/json"
	"fmt"
	"github.com/kirsle/configdir"
	"io"
	"io/ioutil"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

type UserConfig struct {
	Organization string
	ApiToken     string
}

var listReposUrl = "https://api.github.com/orgs/" + GetEnv("GITHUB_ORGANIZATION") + "/repos?per_page=100&sort=created&direction=desc"
var requestHeaders = map[string]string{
	"Authorization": "token " + GetEnv("GITHUB_TOKEN"),
	"Accept":        "application/vnd.github.v3+json",
}
var configFile = "config.json"
var cacheFile = "repos.json"

type JsonData []map[string]interface{}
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
	r.Range(func(k, v interface{}) bool {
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
type printer func(repository Repository)

func printFzf(in io.WriteCloser) printer {
	return func(repo Repository) {
		fmt.Fprintln(in, repo.Name)
	}
}

func printRofi(repository Repository) {
	fmt.Printf("%s\000\n", repository.Name)
}

func printNull(repository Repository) {}

func getCacheFilePath() string {
	path := configdir.LocalCache("gitugo")
	err := configdir.MakePath(path)
	if err != nil {
		panic(err)
	}
	return path + "/repos.json"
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
	ioutil.WriteFile(getCacheFilePath(), jsonString, os.ModePerm)
}

func GetRepositoriesFromCache(cacheFilePath string, repositories *Repositories, printer printer) {
	// print those entries
	if _, err := os.Stat(cacheFilePath); err == nil {
		reposFile, err := ioutil.ReadFile(cacheFilePath)
		if err != nil {
			panic(err)
		}
		err = repositories.UnmarshalJSON(reposFile)
		if err != nil {
			panic(err)
		}
		repositories.Range(func(k, v interface{}) bool {
			printer(v.(Repository))
			return true
		})
	}
}

func GetAllRepositories(repositories *Repositories, printer printer) {
	pages := getRepositoryPages()
	waitGroup := sync.WaitGroup{}
	for _, page := range pages[1:] {
		waitGroup.Add(1)
		go func(page string) {
			var response = SendHttpRequest("GET", page, nil, requestHeaders, 200)
			pageResponse := JsonData{}
			json.Unmarshal(GetResponseBody(response), &pageResponse)
			for _, repo := range pageResponse {
				newRepository := Repository{
					Name:      repo["name"].(string),
					FullName:  repo["full_name"].(string),
					SshUrl:    repo["ssh_url"].(string),
					Url:       repo["html_url"].(string),
					CreatedAt: repo["created_at"].(string),
				}
				(*repositories).Store(repo["name"].(string), newRepository)
				printer(newRepository)
			}
			waitGroup.Done()
		}(page)
	}
	waitGroup.Wait()
}

func GetLatestRepositories(repositories *Repositories, printer printer) bool {
	var response = SendHttpRequest("GET", listReposUrl, nil, requestHeaders, 200)
	pageResponse := JsonData{}
	json.Unmarshal(GetResponseBody(response), &pageResponse)
	for _, repo := range pageResponse {
		_, loaded := (*repositories).Load(repo["name"].(string))
		if loaded {
			return true
		}
		newRepository := Repository{
			Name:      repo["name"].(string),
			FullName:  repo["full_name"].(string),
			SshUrl:    repo["ssh_url"].(string),
			Url:       repo["html_url"].(string),
			CreatedAt: repo["created_at"].(string),
		}
		(*repositories).Store(repo["name"].(string), newRepository)
		printer(newRepository)
	}
	return false
}

func getRepositoryPages() []string {
	response := SendHttpRequest("GET", listReposUrl, nil, requestHeaders, 200)
	jsonResponse := JsonData{}
	json.Unmarshal(GetResponseBody(response), &jsonResponse)
	pages := getLinksFromHeader(response.Header["Link"][0])
	return pages
}

func getLinksFromHeader(linkHeader string) []string {
	var pages = make(map[string]string, 2)
	splitLinkHeader := strings.Split(linkHeader, ",")
	for _, link := range splitLinkHeader {
		r, _ := regexp.Compile("<(?P<url>.*)>;\\s*rel=\"(?P<rel>.*)\"")
		groups := r.FindStringSubmatch(link)
		pages[groups[r.SubexpIndex("rel")]] = groups[r.SubexpIndex("url")]
	}

	p, _ := regexp.Compile("&page=([0-9]+)")
	pageCount, _ := strconv.Atoi(p.FindStringSubmatch(pages["last"])[1])
	linkWithoutPage := strings.Replace(pages["last"], p.FindStringSubmatch(pages["last"])[0], "", 1)
	var links []string
	for i := 1; i <= pageCount; i++ {
		links = append(links, linkWithoutPage+"&page="+strconv.FormatInt(int64(i), 10))
	}

	return links
}
