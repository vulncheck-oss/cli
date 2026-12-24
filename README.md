<p align="center">
    <img src="/logo-cli.png" align="center" alt="VulnCheck Logo" width="150" />
</p>

# The VulnCheck CLI
`vulncheck` is access to the VulnCheck API on the command line. It brings index browsing, backup management, and vulnerability scanning to the terminal.

<p align="center">
    <img src="/vulncheck-scan.gif" />
</p>

[![Release](https://img.shields.io/github/v/release/vulncheck-oss/cli)](https://github.com/vulncheck-oss/cli/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/vulncheck-oss/cli.svg)](https://pkg.go.dev/github.com/vulncheck-oss/cli)
[![Lint](https://github.com/vulncheck-oss/cli/actions/workflows/lint.yml/badge.svg)](https://github.com/vulncheck-oss/cli/actions/workflows/lint.yml)
[![Tests](https://github.com/vulncheck-oss/cli/actions/workflows/test.yml/badge.svg)](https://github.com/vulncheck-oss/cli/actions/workflows/test.yml)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://github.com/vulncheck-oss/cli/pulls)

## Installation 

### Provided install scripts

You can easily install vulncheck using an install script. Choose the script and method that matches your operating system:

### macOS and Linux

Open a terminal and run:

```bash
curl -sSL https://raw.githubusercontent.com/vulncheck-oss/cli/main/install.sh | bash
```

This will prompt you to choose between system-wide installation (requires sudo) or local user installation.

> [!NOTE]
> The install script also supports non-interactive installation options:
> - `--sudo` for system-wide installation without prompts
> - `--non-sudo` for local user installation without prompts
> - `--help` or `-h` to see all available options
> ```bash
> curl -sSL https://raw.githubusercontent.com/vulncheck-oss/cli/main/install.sh | bash -s -- --help
> ```

### Windows

Open PowerShell and run:

```
iex ((New-Object System.Net.WebClient).DownloadString('https://raw.githubusercontent.com/vulncheck-oss/cli/main/install.ps1'))
```

To enable tab completion, dot-source the bundled script from your PowerShell profile:

```powershell
Add-Content -Path $PROFILE -Value ". '$env:LOCALAPPDATA\Programs\vulncheck\share\powershell\vulncheck.ps1'"
```

`vulncheck` binaries are also available for MacOS, Linux, and Windows. You can download precompiled binaries from our [releases page](https://github.com/vulncheck-oss/cli/releases/latest)

### Verify the installation

Once installed, confirm the binary prints the desired version:

```bash
vulncheck version
```

You should see the version, build date, and changelog URL. If you get "command not found", reopen your shell so the new `PATH` is picked up, then try again.

## Configuration
* Run `vulncheck auth login` to authenticate with your VulnCheck account.
* Alternatively `vulncheck` will respect the `VULNCHECK_API_TOKEN` environment
  variable — the same name used by the VulnCheck SDKs and MCP server. The
  legacy `VC_TOKEN` also still works, and **takes precedence when both are
  set**.
* `vulncheck auth` by itself will show other options like checking your status and logging out.

Either environment variable wins over the saved config file. Because of that,
`auth login` and `auth logout` refuse while one is set — otherwise they would
report success having changed nothing that takes effect. Run `vulncheck auth
status` to see which source, and which variable, the active token came from.

### Language

The CLI speaks the same languages as [docs.vulncheck.com](https://docs.vulncheck.com):
English, Deutsch, Español, Français, Italiano, 日本語, 한국어, Português (Brasil) and
繁體中文. It follows your system language: `LC_ALL`, `LC_MESSAGES` or `LANG` (and the GNU
`LANGUAGE` list) on macOS and Linux, the Windows display language on Windows. Anything else,
including Simplified Chinese and the `C` / `POSIX` locale, gets English.

Set `VULNCHECK_LANG` to choose explicitly. It takes precedence over the system language:

```sh
VULNCHECK_LANG=ja-jp vulncheck --help   # also accepts ja, ja_JP.UTF-8, pt-BR, zh-Hant, ...
VULNCHECK_LANG=en-us vulncheck scan .   # English, whatever the system language
```

To try a language for a whole shell session, export it, then unset it to go back to the
system language (or set `en-us` to force English):

```sh
export VULNCHECK_LANG=ja
vulncheck --help
vulncheck offline ipintel 5d            # an error, with its hint and usage, in Japanese
unset VULNCHECK_LANG
```

What is translated: help text (headings such as `Usage:` and `Flags:`, command and flag
descriptions, and the built-in `help` and `completion` commands), status and progress
output, interactive prompts, table headers, and error messages and hints.

What stays English, so that what you type and what scripts parse never changes: command
and flag names, placeholders such as `[flags]`, accepted values such as `3d` or
`including`, environment variable names, JSON keys, error `code`s, exit codes and API
values. A few messages also stay English: flag-parsing errors from the command-line
parser (`unknown flag: --foo`), low-level errors wrapped from the network, cache and
database layers, and the per-item errors inside batch `--json` results.

## Agentic / scripted usage

The CLI is designed to be safe to drive from scripts and AI agents. This section is the contract — the surfaces below are intended to remain stable across releases (additions are not breaking changes; renames / removals are).

### Global flags

| Flag                | Effect |
|---------------------|--------|
| `--json`            | Emit JSON on stdout; route info/progress lines to stderr; errors emitted as a structured envelope. |
| `--quiet`           | Suppress informational output. Errors and payloads still render. |
| `--no-color`        | Disable ANSI styling. Also honours the `NO_COLOR` env var. |
| `--no-interactive` | Refuse to block on TUI prompts; commands that need a prompt return an error instead. Implied by `--json`, non-TTY stdin/stdout, and any of the `CI` / `BUILD_NUMBER` / `RUN_ID` env vars. |

### Environment variables

| Variable                                   | Effect |
|--------------------------------------------|--------|
| `VULNCHECK_API_TOKEN`                      | API token, and the recommended name — shared with the VulnCheck SDKs and MCP server. Takes precedence over `~/.config/vulncheck/vulncheck.yaml`; while set, `auth login` and `auth logout` refuse rather than writing a file that would be ignored. |
| `VC_TOKEN`                                 | Legacy alias, still fully supported and **taking precedence over `VULNCHECK_API_TOKEN` when both are set**, so no existing setup changes credential. Clear both to fall back to the config file. `auth status` reports which is in use. |
| `NO_COLOR`                                 | Any non-empty value disables ANSI styling. |
| `VULNCHECK_LANG`                           | Language of help text and messages (`en-us`, `de-de`, `es-es`, `fr-fr`, `it-it`, `ja-jp`, `ko-kr`, `pt-br`, `zh-tw`; also `ja`, `ja_JP.UTF-8`, ...). Defaults to the system language. Only human-readable text changes: JSON keys, error `code`s and exit codes are the same in every language, but the error `message` and `hint` and the `short` descriptions in `vulncheck commands` follow the language, so pin `VULNCHECK_LANG=en-us` if a script matches on that text. |
| `CI` / `BUILD_NUMBER` / `RUN_ID`           | Any of these set implies non-interactive mode (no prompts). |

### Exit codes

| Code | Meaning |
|------|---------|
| 0    | Success. |
| 1    | Generic / internal error. |
| 2    | Validation failure (bad args, missing required flag, malformed request). |
| 3    | Auth failure (no token, or the server rejected the token). |
| 4    | Resource not found (HTTP 404, no such index). |
| 5    | Rate limited (HTTP 429). |
| 6    | Network failure (DNS, connection refused, timeout). |
| 130  | Cancelled by SIGINT (POSIX `128 + 2`). |

### Error envelope

In `--json` mode, errors are emitted to **stdout** as:

```json
{
  "schema_version": 1,
  "error": {
    "code": "auth_required",
    "message": "...",
    "http_status": 401,
    "hint": "..."
  }
}
```

`code` is one of: `internal`, `validation`, `auth_required`, `auth_invalid`, `not_found`, `rate_limited`, `network`, `bad_request`, `cancelled`. `http_status` is omitted for non-HTTP errors. `hint` is optional remediation context, present only when the message alone isn't actionable (e.g. naming the variable that supplied a rejected token). Rendered on stderr as `hint: ...` outside `--json` mode; the `hint:` label, like `message` and `hint` themselves, follows the [language](#language).

### Probe commands

Use these to inspect the CLI itself before dispatching work:

```bash
vulncheck version --json
# {"schema_version": 1, "version": "...", "build_date": "...", "changelog_url": "..."}

vulncheck auth status --json
# {"schema_version": 1, "authenticated": true, "token_source": "env",
#  "token_env_var": "VC_TOKEN", "user": "...", "email": "..."}
# Exit 0 even when authenticated=false — agents dispatch on the bool.
# token_env_var names which variable supplied the token when token_source is
# "env"; omitted otherwise. Set when authenticated=false too, so a rejected
# token can be traced to the variable holding it.
# token_shadowed: true is added when an environment token is overriding a
# *different* token saved in vulncheck.yaml — the usual cause of "I logged
# in but nothing changed". Omitted otherwise, so the CI shape (env token
# only, no config file) never reports shadowing.

vulncheck commands
# {"schema_version": 1, "root": {"name":"vulncheck", "subcommands":[...]}, ...}
# Machine-readable dump of the whole command tree — every subcommand,
# every flag (with type + default + usage), aliases, deprecation. Use
# this instead of parsing --help. Auth is not required.
```

### Pagination

```bash
vulncheck token list --json --limit 10 --page 2
vulncheck token list --json --all       # auto-paginate, single combined array
vulncheck index list <index> --json --all
```

### Batch input

`purl`, `cpe`, `tag`, `pdns` accept multiple inputs via positional args, stdin (when piped), or `--from-file <path>`. Blank lines and `#`-prefixed comments in the file are ignored. Batch mode requires `--json`.

```bash
# Stdin
cat purls.txt | vulncheck purl --json

# File
vulncheck cpe --from-file ./cpes.txt --json
```

The batch envelope is a stable array, one row per input, in input order:

```json
[
  {"input": "pkg:npm/lodash@4.0.0", "data": { ... }},
  {"input": "pkg:bad/string", "error": "no result returned for this purl"}
]
```

### Cancellation

`SIGINT` / `SIGTERM` cancel in-flight HTTP requests cleanly via context propagation. Long-running ops (`scan`, `offline sync`, `backup download`) honour cancellation; partial files are removed on the way out where applicable.

### JSON output discipline

When `--json` is set:
- stdout carries **only** the JSON payload (or the error envelope above).
- stderr carries every info line, progress bar, spinner, prompt, and warning.
- TUI elements (bubbletea, huh prompts) are automatically suppressed.

This means `vulncheck <cmd> --json | jq` always works — no `tail`/`sed` cleanup needed.


## Available commands

Every command below accepts the [global flags](#global-flags) (`--json`, `--quiet`, `--no-color`, `--no-interactive`, `--help`/`-h`). Per-command flag tables list only what is specific to that command.

- [`auth`](#auth) — log in / out, check status
- [`token`](#token) — API token management
- [`indices`](#indices) — list or browse the catalogue of indices
- [`index`](#index) — query one index
- [`advisory`](#advisory) — query v4 advisories in CVE Record Format 5.2
- [`nvd`](#nvd) — query the NVD API 2.0 compatible endpoints
- [`backup`](#backup) — download or fetch a signed URL for an index or advisory-feed backup
- [`cpe`](#cpe) — look up CVEs for a CPE (single or batch)
- [`purl`](#purl) — look up CVEs for a PURL (single or batch)
- [`tag`](#tag) — look up IP-intelligence tag membership
- [`pdns`](#pdns) — look up passive-DNS list membership
- [`rule`](#rule) — look up initial-access-intelligence rules
- [`scan`](#scan) — scan a directory (SBOM + vulnerability lookup)
- [`offline`](#offline) — sync indices locally and query them without hitting the API
- [`version`](#version) — print the CLI version
- [`upgrade`](#upgrade) — update the CLI in place


### auth

```
vulncheck auth login
vulncheck auth logout
vulncheck auth status [--json]
```

`login` walks you through a browser or paste-token flow — refuses when `--no-interactive`. `status --json` calls `/me` to actually verify the token; the payload always has `.authenticated: bool` and exits `0` regardless (see [Probe commands](#probe-commands)).


### token

```
vulncheck token list [--limit N] [--page N] [--all]
vulncheck token create <label>
vulncheck token remove <id>
vulncheck token browse
```

`list --json --all` auto-paginates and returns one combined JSON array.

`create --json` returns `{schema_version, id, label, token_on_stderr: true}` and prints the actual secret on a single line to **stderr**. That way a pipeline like `vulncheck token create ci-runner --json > token.json` never captures the secret in the JSON file. Pass `--allow-token-on-stdout` if you want the token embedded in the JSON payload instead (`{... "token": "vc_..."}`) — you're taking responsibility for the redirection.

`browse` is interactive; it refuses with exit `2` under `--no-interactive`.


### indices

```
vulncheck indices list [<search>] [--view basic|full]
vulncheck indices browse [<search>]
```

Lists (or interactively browses) the catalogue of available indices, each with its name and title. `list` accepts a search term, matched against the name and title. `list --view full` adds each index's description: what one record is, where the data comes from and what is in it. Under `--json` both return the API's entries as they came.

`--view` is the API's `view` parameter on every catalogue listing (`indices list`, `backup list`, `advisory feeds`, `backup advisory list`): `basic`, the default, or `full`. The value is passed through and the API validates it.


### index

```
vulncheck index list <index> [--full] [--all] [query flags]
vulncheck index browse <index> [query flags]
```

`list --all` walks `next_cursor` end-to-end and emits one combined array. `browse` runs an interactive viewport; under `--json` (or `--no-interactive`) it falls back to `list` output. Query flags come from the index's schema (`--cve`, `--alias`, `--limit`, `--cursor`, etc.); see the [API docs](https://docs.vulncheck.com/api/indice) for the full set.


### advisory

```
vulncheck advisory feeds [search] [--view basic|full]  # GET /v4/advisory/list
vulncheck advisory list [--full] [--all] [query flags] # GET /v4/advisory
vulncheck advisory browse [--full] [query flags]
```

Every record is CVE Record Format 5.2, and there is one record per feed per CVE.

`feeds` lists each feed's name and title, with its backup availability when your token can read `/v4/backup`; the search term matches the name or title, and `--view full` adds each feed's description. A feed only v4 serves has no title or description yet.

At least one filter is required; see `advisory list --help` for the set (`--feed`, `--cve`, `--vendor`, `--purl`, `--updated-after`, …) and `advisory feeds` for `--feed` values. `--limit` caps at 100 and `--page × --limit` at 10,000 — page past that with `--start-cursor` and `--cursor`, or `--all` to walk it in one call (which buffers every record, so prefer cursors on the largest feeds). `browse` runs an interactive viewport.


### nvd

```
vulncheck nvd cves       [--full] [query flags]   # GET /rest/json/cves/2.0
vulncheck nvd cvehistory [--full] [query flags]   # GET /rest/json/cvehistory/2.0
vulncheck nvd cpes       [--full] [query flags]   # GET /rest/json/cpes/2.0
vulncheck nvd cpematch   [--full] [query flags]   # GET /rest/json/cpematch/2.0
vulncheck nvd source     [--full] [query flags]   # GET /rest/json/source/2.0
```

These mirror the NVD API 2.0: each flag is an NVD query parameter in kebab-case (`--cve-id` is `cveId`, `--last-mod-start-date` is `lastModStartDate`), its value is sent unchanged, and the API validates it. They work with any VulnCheck API token, including community. Output is the endpoint's records (`vulnerabilities`, `cveChanges`, `products`, `matchStrings` or `sources`); `--full` returns the whole NVD response. Each command makes one request: to page, pass `--cursor ""` for the first page and then each response's `nextCursor`, or `--start-index` (the only paging on `source`).

```bash
vulncheck nvd cves --cve-id CVE-2021-44228 --json
vulncheck nvd cves --has-kev --results-per-page 100 --cursor "" --full --json
vulncheck nvd cvehistory --event-name "CVE Modified" --change-start-date 2026-09-01T00:00:00.000 --change-end-date 2026-10-01T00:00:00.000 --json
```

### backup

```
vulncheck backup list [--view basic|full]   # GET /v3/backup
vulncheck backup url <index>                # signed temporary URL only
vulncheck backup download <index>           # download the archive

vulncheck backup advisory list [--view basic|full]  # GET /v4/backup
vulncheck backup advisory url <feed>        # GET /v4/backup/{feed}
vulncheck backup advisory download <feed>
```

Both `list` commands show each backup's name and title; `--view full` adds its description.

`download` picks the bubbletea progress bar for TTYs and a plain SIGINT-safe streaming download (writing to `<name>.part` and renaming on success) for headless callers. `url --json` returns `{filename, sha256, date_added, url}`.

The `advisory` subcommands are a **different corpus, not a newer version** of the same archives, and most feed names are also index names — so the same argument usually addresses both. A v3 zip holds that feed's native records — for `sigmahq-sigma-rules` that includes the Sigma rule itself and its ATT&CK techniques — while the v4 zip holds CVE 5.2 records, one per CVE, dropping both those fields and every advisory with no CVE attached. A feed whose advisories are mostly not CVE-keyed can shrink to a fraction of its v3 record count. The v4 archive is a single `<feed>.jsonl` inside the zip, and its lists are parquet-shaped (`{"list":[{"element":…}]}`), so it is **not** a bulk copy of `advisory list --json`. The v4 object key carries no timestamp, so repeat downloads overwrite rather than accumulate — the command warns when it does. `url`/`download --json` carry `corpus` and `format` fields, because a bare `abbott.zip` on disk records nothing about which corpus produced it, and a `url` field so `jq -r .url` works against both.


### cpe

```
vulncheck cpe <cpe>
vulncheck cpe --from-file cpes.txt --json
echo cpe:2.3:… | vulncheck cpe --json
```

Batch mode (multiple positional args, `--from-file`, or piped stdin) requires `--json` and returns the [stable batch envelope](#batch-input).


### purl

```
vulncheck purl <purl>
vulncheck purl --from-file purls.txt --json
```

Same batch semantics as `cpe`. Batch requests are sent as a single `/v3/purls` POST rather than N GETs.


### tag

```
vulncheck tag <tag-name>
vulncheck tag --from-file tags.txt --json
```

Returns the newline-split list of matches for the given IP-intelligence tag. Batch input supported.


### pdns

```
vulncheck pdns <list-name>
vulncheck pdns --from-file lists.txt --json
```

Passive-DNS list membership. Batch input supported.


### rule

```
vulncheck rule <rule-name> [--table]
```

Look up an initial-access-intelligence rule. `--table` renders single-column table output; `--json` (global) supersedes.


### scan

```
vulncheck scan <path> [flags]
vulncheck scan --sbom-input-file <file> --json
```

Generates an SBOM for `<path>`, extracts PURLs, then either calls the vulncheck API (default) or queries local offline indices.

| Flag | Description |
|------|-------------|
| `-f`, `--file` | Save results to a file. |
| `-n`, `--file-name` | Custom output filename (default `output.json`). |
| `-o`, `--sbom-output-file` | Save the generated SBOM to a file. |
| `-i`, `--sbom-input-file` | Load an existing SBOM instead of generating one. |
| `-s`, `--sbom-only` | Generate the SBOM without running the vuln lookup. |
| `-c`, `--include-cpes` | Extract CPEs as well as PURLs (offline mode only, for now). |
| `--offline` | Use locally-synced indices instead of the API. |
| `--offline-meta` | Populate metadata (CVSS, KEV, description) from `vulncheck-nvd2` in offline mode. |
| `--warn-on-index` | Warn instead of failing when a required offline index isn't cached. |
| `--disable-ui` | Alias for `--no-interactive` (kept for backwards compatibility). |
| `--enrich` | Enrich the generated SBOM with metadata from `proxy.golang.org` / Maven Central / NPM / PyPI. Comma-separated scopes: `all`, `golang`, `java`, `javascript`, `python`; prefix with `-` to exclude (e.g. `all,-java`). Off by default; requires network — cannot be combined with `--offline` or `--sbom-input-file`. |

The progress TUI is auto-suppressed whenever the renderer can't safely draw it (`--json`, `--no-interactive`, non-TTY, CI).

Components VulnCheck research flags as malicious are listed after the findings, and under `malicious` (`purl`, `name`, `version`, `source`) in `--json` and `--file` output. A malicious package usually has no CVE, so it does not appear among the vulnerabilities.


### offline

```
vulncheck offline sync   [--add <name>|--remove <name>|--purge|--force|--choose] [--json]
vulncheck offline status [--json]
vulncheck offline purl   <purl> [--json]
vulncheck offline cpe    <cpe>  [--json] [--stats]
vulncheck offline ipintel <3d|10d|30d> [--country=...] [--asn=...] [--cidr=...] [--json]
```

Local queries against synced indices. `sync --json` returns `{schema_version, action, selected, elapsed_seconds}`; `status --json` returns the cached-index array. Under `--no-interactive` the sync command refuses without an explicit `--add` / `--remove` / `--purge` (no picker prompt).

Indices are stored in `data.db` (SQLite) in the indices directory. A sync verifies each downloaded backup against its published sha256 and imports it straight from the zip, without extracting it, so it needs free disk for the zip and the database but not the uncompressed data (35 GB for npm). It builds each table alongside the existing one and swaps it in only once it is complete, so a failed sync leaves the previous copy usable. When a CLI upgrade changes a table's layout, the next `offline sync` rebuilds that index even if the upstream backup has not changed; until then, scans against it still work but are slower.


### version

```
vulncheck version [--json]
vulncheck --version [--json]
```

`vulncheck --version` is identical to `vulncheck version`. `--json` returns `{schema_version, version, build_date, changelog_url}` — the canonical probe for agents.


### upgrade

```
vulncheck upgrade status
vulncheck upgrade latest [--force]
vulncheck upgrade --version X.X.X
```

- `upgrade status` — check whether a newer release is available.
- `upgrade latest` — install the newest release. `--force` reinstalls the current version.
- `upgrade --version X.X.X` — install a specific version.


> [!TIP]
> Looking to plug this into your Github Repository? Check out our own [Action](https://github.com/vulncheck-oss/action)
