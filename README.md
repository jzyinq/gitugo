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
gitugo --org my-org
GITHUB_ORGANIZATION=my-org gitugo
```

After picking a repository from the list, `gitugo` asks for an action to perform:

- `g` - open the repository in a web browser
- `c` - clone the repository via ssh

There is also a `rofi` subcommand for launcher integration:

```shell
# print the cached repository names (for rofi's custom-list mode)
gitugo rofi

# act on a repository straight from the cache, without fzf
gitugo rofi --action g my-repo

# full rofi mode for an organization
rofi -modi gitugo:"gitugo rofi --org my-org --action g" -show gitugo
```

`--org` is accepted before or after the subcommand name. Launchers usually do
not load your shell rc files, so passing `--org` there is simpler than
exporting `GITHUB_ORGANIZATION`. Reading the cache in organization mode needs
no token; personal mode needs it even for cache reads (the cache file name is
derived from the token).

# Configuration

- `GITHUB_TOKEN` - github api token (classic or fine-grained PAT with
  repository read access). If unset, gitugo falls back to `gh auth token`.
- `--org <name>` flag or `GITHUB_ORGANIZATION` - optional, switch from
  personal mode to organization
  mode (`/orgs/<org>/repos` endpoint instead of `/user/repos`). The flag
  overrides the variable; `--org ""` forces personal mode. In personal
  mode only repositories owned by the user are listed (`affiliation=owner`),
  organization and collaborator repositories are not included.

# TODOs
- [ ] Proper config file
- [ ] GraphQL queries for more flexible search (not limited to single repository)
  - remember to optimize first pull (graphql queries cannot be goroutined - each request requires cursor id for next page)
