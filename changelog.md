<!--The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).-->

## [Unreleased] - 2026-12-19

### Added

- Coexistence with system completions: each learned command has a mode, `fallback` (default: cod is used only when the system completion gives no matches) or `override`. SQLite schema v3 with migration from v1/v2.
- Detection of existing system completions (zsh via an interactive probe shell, bash via `complete -p`/`-F`) with a coverage line (system flags, cod flags, overlap).
- New learn prompt when a system completion exists: `1` never ask again (ignore rule), `2` learn as fallback, `3` use instead of the system completion.
- `cod ignore add|list|remove`: manages ignore rules in `config.toml` without touching comments or other text. The daemon reloads the config when it changes.
- Descriptions in the zsh completion menu (`api complete-words --descriptions`).
- `cod list` columns `Completions` and `Described`, and a summary line.
- `cod show` shows the mode.
- `cod example-config` suggests (commented out) rules for the directories in `PATH`.
- `cod tui`: full screen view of learned commands and ignore rules (own minimal terminal loop, no TUI framework).

### Changed

- `cod list` shows the short command name (`ag` instead of `/opt/homebrew/bin/ag --help`) and truncates descriptions to the terminal width.
- E2E test data lives in `/tmp`, so tests also run when the repo is on `/mnt/c` in WSL.

### Removed

- fish support.

## [Unreleased] - 2026-05-17

### Added

- `Description` field on `datastore.HelpPage`.
- `Description` field on `datastore.Completion`.
- SQLite schema version 2 with `Description` columns on `HelpPage` and `Completion`.
- Schema migration path from v1 to v2.
- `GetCompletionsByPrefix` for prefix-based completion queries.
- `cod show <selector...>` command with detailed view of commands and their completions.
- `cod list --format plain` as a compatibility mode preserving the previous tab-separated output.
- Datastore tests covering schema v2, migration, description fields, and prefix queries.
- E2E tests for plain format output and new rich list/show views.

### Changed

- `cod list` now defaults to a rich table view (ID, Command, Description, Completions).
- Parser updated to extract command descriptions and per-item descriptions from default and argparse-style help output.
- Parser tests updated to verify descriptions and deduplication behaviour.

### Fixed

- ID selector in `list` command never matched numeric arguments due to a double-escaped regex (`^\\d+$` → `^\d+$`) in `server.go`.
