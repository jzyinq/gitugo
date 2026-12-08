# gitugo
CLI tool for speeding up searching your github repositories.

It fetches your repository list and stores it in a local cache file (one cache
file per account), then utilizes [fuzzy search finder](https://github.com/junegunn/fzf)
to speed up finding specific repository and perform any action on it.

# Usage

```shell
# personal mode - repositories owned by the authenticated user
gitugo

# organization mode - repositories of an organization
GITHUB_ORGANIZATION=my-org gitugo
```

After picking a repository from the list, `gitugo` asks for an action to perform:

- `g` - open the repository in a web browser
- `t` - open the repository on Travis CI
- `c` - clone the repository via ssh

There is also a `rofi` subcommand for launcher integration:

```shell
# print the cached repository names (for rofi's custom-list mode)
gitugo rofi

# act on a repository straight from the cache, without fzf
gitugo rofi --action g my-repo
```

# Configuration

- `GITHUB_TOKEN` - github api token (classic or fine-grained PAT with
  repository read access). If unset, gitugo falls back to `gh auth token`.
- `GITHUB_ORGANIZATION` - optional, switch from personal mode to organization
  mode (`/orgs/<org>/repos` endpoint instead of `/user/repos`). In personal
  mode only repositories owned by the user are listed (`affiliation=owner`),
  organization and collaborator repositories are not included.

# TODOs
- [ ] Proper config file
- [ ] GraphQL queries for more flexible search (not limited to single repository)
  - remember to optimize first pull (graphql queries cannot be goroutined - each request requires cursor id for next page)
