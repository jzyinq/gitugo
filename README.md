# gitugo

Fuzzy-find your GitHub repositories with [fzf](https://github.com/junegunn/fzf), then open or clone them.

gitugo fetches your repository list and keeps it in a local cache file (one per
account), so the list shows up right away and only new repositories are fetched.

Part of [inq.pm](https://inq.pm).

## Install

gitugo needs `fzf` to pick a repository and `git` to clone one.

Download a binary for Linux or macOS from the [releases page](https://github.com/jzyinq/gitugo/releases):

```shell
install -Dm755 gitugo-linux-amd64 ~/.local/bin/gitugo
```

Or install it with Go:

```shell
go install github.com/jzyinq/gitugo@latest
```

## Usage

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

For launchers, `list` prints the repository names one per line. It reads the
cache, and fetches from GitHub only when there is no cache yet:

```shell
gitugo list --org my-org
```

The `rofi` subcommand speaks rofi's own format and can also run an action:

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

## Configuration

- `GITHUB_TOKEN` - github api token (classic or fine-grained PAT with
  repository read access). If unset, gitugo falls back to `gh auth token`.
- `--org <name>` flag or `GITHUB_ORGANIZATION` - optional, switch from
  personal mode to organization mode (`/orgs/<org>/repos` endpoint instead of `/user/repos`). The flag
  overrides the variable; `--org ""` forces personal mode. In personal
  mode only repositories owned by the user are listed (`affiliation=owner`),
  organization and collaborator repositories are not included.

## Development

```shell
make build   # build to dist/gitugo
make test    # run the tests
make lint    # run golangci-lint
```

`TestGetRepositories` calls the GitHub API. It is skipped when there is neither a
`GITHUB_TOKEN` nor a logged-in `gh`.

## Releasing

Tag a commit on `master` and push the tag:

```shell
git tag v1.2.3 && git push origin v1.2.3
```

The release workflow builds the binaries, sets their version from the tag and
publishes a [GitHub Release](https://github.com/jzyinq/gitugo/releases) with
generated notes. The releases are the changelog.

## License

[MIT](LICENSE)
