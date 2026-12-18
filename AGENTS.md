# AGENTS.md

## Project overview

**gitugo** is a CLI tool for fast fuzzy-searching and acting on GitHub
repositories. It fetches the repository list (personal account or organization)
from the GitHub REST API, caches it locally, and pipes it through `fzf` (or
emits a rofi-compatible stream) to pick a repository and perform an action:
open in browser or clone via ssh.

Module: `github.com/jzyinq/gitugo`, Go >= 1.27 (`go.mod`).
Dependencies are intentionally minimal - check before adding new ones.

## Commands

```shell
go build -o dist/gitugo .   # or: make build
go vet ./...                # always run before considering work done
gofmt -l .                  # must print nothing
go test ./...               # or: make test
go test ./gitugo/ -run TestGetRepositories -v   # live-API test, see testing
```

CI also runs `golangci-lint` (config in `.golangci.yml`). Run all four
(build + vet + gofmt + test) as the completion checklist for any change, and
`make lint` when golangci-lint is installed.

Pushing a `vX.Y.Z` tag publishes a GitHub Release. The version stays `dev` in
the repo; the release workflow sets it from the tag, so never bump it by hand.

## Code structure

```
main.go             # cli.App wiring (urfave/cli v2), `version` is set by the release build
Makefile            # build/install/test/help
gitugo/             # the actual package, everything is package-level functions
  cli.go            # --org flag (OrgFlag/ApplyOrgFlag), fzf action
                    #   (FindRepositoryAction) + `rofi` and `list`
                    #   subcommands, gitugoActions() maps keystrokes (g/c)
                    #   to actions; `list` prints plain repo names per line
                    #   for launchers (rofinq `list`/`stdin`), cache-only in
                    #   steady state due to rofinq's 5s list timeout
  github.go         # api + caching core: modes/env resolution, URL building,
                    #   pagination, Repositories sync.Map + (de)serialization,
                    #   printer callbacks (printFzf/printRofi/printNull)
  http.go           # SendHttpRequest / GetResponseBody - thin logging wrapper
                    #   over net/http that log.Fatal-s on any non-expected code
  fzf.go            # WithFilter: pipes repo names into a `$SHELL -c "fzf"`
  utils.go          # OpenUrl (browser opening chain, see design notes),
                    #   RunCmd (spawns git clone, only relays its stderr - known wart)
  github_test.go    # pagination and url-building unit tests + live-API fetch test
  cli_test.go       # --org flag position/precedence tests
```

Flow: `FindRepositoryAction` -> `WithFilter` -> `GetRepositories`
(cache -> incremental first-page check via `GetLatestRepositories` ->
full paginated fetch via `GetAllRepositories` -> save cache) -> user picks
-> `gitugoActions`.

## Design notes and invariants

### Two modes, resolved from flag/environment (no config file yet)

- `--org <name>` flag (app-level and on every subcommand, applied by the
  `ApplyOrgFlag` Before hook via `SetOrganization`) overrides
  `GITHUB_ORGANIZATION`; `--org ""` forces personal mode. Each command needs
  its own `OrgFlag()` instance; the subcommand's hook runs last and wins.
- `GITHUB_ORGANIZATION` set  -> org mode, `GET /orgs/<org>/repos`
- unset/empty                -> personal mode, `GET /user/repos?affiliation=owner`
  (only repositories owned by the token owner; org/collaborator repos excluded)
- `GITHUB_TOKEN` falls back to `gh auth token` when unset.

Mode/URL/cache-path decisions are computed lazily (once, via `sync.Once`),
never at package init - do not move them back to package-level vars; the old
design hard-exited at startup when env vars were missing.

### Cache

`~/.cache/gitugo/repos-<account-key>.json` where account-key is `org-<name>`
in org mode or `user-<sha256(token)[:12]>` in personal mode, so accounts never
share cache files. The cache file is a JSON object keyed by repo *name*.
Corrupted cache is tolerated (refetch), not a fatal error. A token rotation
in personal mode intentionally yields a fresh cache file.

### Incremental update strategy

Repos are listed sorted by `created` desc. If the first entry of the newest
page is already cached, the cache is assumed up-to-date and no full fetch
happens. A single page of results returns **no `Link` header** - that is
normal (small/personal accounts) and must not be treated as an error.
Pagination is expanded client-side from the `last` link; keep the first page
out of `GetAllRepositories` (it was already fetched).

### Opening URLs (`OpenUrl` in utils.go)

Deliberate two-step chain, do not reorder:
1. `pkg/browser` -> `xdg-open` (works when a desktop environment is detected).
2. XDG Desktop Portal `org.freedesktop.portal.OpenURI.OpenURI` via `gdbus`
   (fallback: `busctl`), with `DBUS_SESSION_BUS_ADDRESS` injected from
   `/run/user/$UID/bus` when unset.

The portal fallback exists because `xdg-open` exits 3 ("no method available")
from tty/tmux/ssh shells on Wayland sessions (e.g. Plasma on KWin Wayland)
even though a default browser is registered; the portal launches the browser
inside the graphical session regardless of caller environment. A
desktop-entry-spawning hack was tried and removed in favor of the portal -
prefer portal/xdg-open mechanisms over spawning browsers directly.

### Testing against the live API

`TestGetRepositories` hits api.github.com using `GITHUB_TOKEN` (or `gh`);
it skips when neither is available. It is the primary end-to-end check for
anything touching fetching, pagination, auth, or cache layout. Run it with
`GITHUB_ORGANIZATION=<some-org>` to exercise org mode, without it for personal
mode. Keep new fetch logic covered by this test; pure logic (like pagination
parsing) gets plain unit tests instead of live ones.

## Conventions

- This is a small stdlib-first codebase: prefer `net/http` + JSON structs over
  new dependencies (e.g. no go-github library on purpose).
- Package-level exported functions (e.g. `GetRepositories`, `OpenUrl`) are the
  style here; keep `main.go` thin.
- Error handling currently mixes `log.Fatal`/`panic` with printed messages;
  when touching code, prefer returning errors / graceful degradation where
  cheap, but don't mass-refactor unrelated error paths.
- The `rofi` subcommand is latency-sensitive (invoked from a launcher): avoid
  adding blocking work to the cache-only path (`GetRepositoriesFromCache`).
- Interactive verification: `./dist/gitugo rofi --action g <repo-name>` opens
  a real browser tab - useful smoke test for `OpenUrl` changes.

## Known warts (candidates, not commitments)

- `RunCmd` only relays the command's stderr and has a stale FIXME.
- No config file: a real one could replace env-var modes.
- Repo map keyed by bare name: same-named repos from different owners collide
  (acceptable given single-account scope; revisit for multi-account support).
