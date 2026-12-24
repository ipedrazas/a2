# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed
- **Go 1.27.5 is now the minimum version** for building a2 or installing it with
  `go install`. The Docker image and the GitHub Action build with Go 1.27.
- **Maturity score now weights Critical checks more heavily** (2× ordinary
  checks), so the score reflects risk rather than a flat pass ratio. Projects
  with no Critical checks see no change. JSON/TOON `score` and the pretty
  percentage all use the weighted value; the `X/Y checks passed` count stays raw.
- **Commands return errors instead of calling `os.Exit`.** `Execute()` now owns
  the exit code and error reporting (`check`, `run`, `explain`, and the
  profiles/targets `validate` commands), which makes them unit-testable and lets
  deferred cleanup run. User-visible behavior (exit codes, messages) is
  unchanged.
- **`a2 add` renamed to `a2 init`** (the universal scaffolding verb); `add`
  still works as a hidden alias. `a2 check` now prints a one-line nudge pointing
  at `a2 init` when no `.a2.yaml` is present, and the "no language detected"
  error suggests `a2 init`/`--lang`.
- **`a2 init` generates a richer config.** The template is now an active,
  inline-annotated baseline (files, coverage, execution, and checks blocks are
  live; language and external checks are commented examples) instead of a mostly
  commented-out stub.
- **`a2 list checks` shows descriptions by default** (pass `--compact` to hide
  them) and tags `[slow]` checks. Failed/warned checks in pretty output now show
  `→ why: <description> · run: a2 explain <id>`, and `a2 explain` prints each
  check's speed and a link to its docs page.
- **Parallel runner unified on a bounded worker pool.** Both the default and
  `--fail-fast` paths now cap concurrency at `GOMAXPROCS` (configurable via
  `execution.concurrency`), replacing the previous unbounded goroutine-per-check
  stampede that could oversubscribe CPU/memory and slow large runs.
- **Per-check `--timeout` now defaults to `3m`** (previously `0` = no timeout),
  so a single wedged tool can no longer hang the whole run. Pass `--timeout=0`
  to restore the old unbounded behavior.

### Fixed
- **Bun support in the Node and TypeScript checks.** Projects with bun's text
  lockfile (`bun.lock`) are now detected as bun instead of npm. `node:deps` and
  `typescript:deps` run `bun audit`, the `deps_freshness` checks read
  `bun outdated`, and tests run the package's `test` script rather than bun's
  own test runner.
- **Dependency audits that fail to run no longer pass.** `node:deps` and
  `typescript:deps` warn with the cause (e.g. a missing lockfile), even when
  Snyk, Dependabot, or Renovate is configured, and `typescript:deps` now warns
  on high/critical vulnerabilities in that case too. `node:deps` also counts
  pnpm vulnerabilities, which it previously reported as none. The
  `deps_freshness` checks no longer report "up to date" when the command failed.

### Added
- **`n8n` profile and docs.** `a2 check --profile=n8n ./workflows` runs only
  the `n8n:*` suite (the profile disables every other domain), so a directory
  of workflow exports audits cleanly without language/common/security noise.
  New `docs/N8N.md` walkthrough, an n8n section in `docs/CHECKS.md`, a
  commented `n8n:` block in `a2 init` output, and README coverage. `a2 init`'s
  generated config documents the n8n thresholds.
- **n8n traversal checks: injection paths, open webhooks, agent tooling.**
  `n8n:agent-injection-path` (critical) follows the connection graph from
  every untrusted-source trigger (webhook, inbound email, form, chat, RSS)
  to AI nodes — transitively — and fails when the reached agent holds
  write-capable tools, naming the full path and each tool
  (`Email Trigger (IMAP) → AI Agent — write-capable tools: Send Email
  (gmailTool — operation send)`); tool-less or unknown-capability cases
  warn. `n8n:webhook-auth` (critical) finds webhooks with
  authentication=none and fails when side-effectful nodes (sends, DB/CRM
  writes, mutating HTTP, payments) are reachable behind them, path named;
  read-only exposure warns. `n8n:agent-tools` inventories every agent's
  tools with read/write classification (warns on write-capable or
  unclassifiable tools). `n8n:pii-to-ai` flags PII-suggestive fields and
  full `{{ $json }}` passthroughs mapped into AI inputs. Classification
  tables extend via `n8n.untrusted_triggers_extra`,
  `n8n.side_effect_nodes_extra`, and `n8n.write_tools_extra`
  (`nodeType` or `nodeType:operation`).
- **`n8n:secrets` and `n8n:duplication` checks.** `n8n:secrets` (critical)
  scans node parameters, Code node source, and pinned data for known key
  formats (sk-, ghp_, xoxb-, AKIA, AIza, JWTs, private key blocks) and for
  high-entropy literals in auth-named fields (warn candidates). Matched
  values are redacted at detection time — results carry workflow, node, and
  field path only, and a test asserts fixture secrets never appear in
  `-f json` output. `n8n:duplication` linearizes each workflow's main flow
  and reports order-preserving node-type sequences (≥5 nodes, configurable
  via `n8n.duplication_min_sequence`) copied across workflow files, with a
  parameter-shape similarity score per cluster — each cluster a sub-workflow
  candidate.
- **New `n8n` check domain: audit exported n8n workflows.** a2 now detects
  directories containing n8n workflow exports (JSON with a `nodes` array and
  `connections` object, in the target directory or one level down) as an
  `n8n` domain — alongside languages, or standalone. Nine checks ship in this
  first batch: `n8n:error-workflow` (critical: active workflows without an
  error workflow, fails below 50% coverage), `n8n:silent-failures`
  (continueOnFail/unwired error outputs), `n8n:retry-config` (external-call
  nodes without retries, untouched-default detection), `n8n:timeouts` (HTTP
  nodes without timeouts while a caller waits), `n8n:code-node-bulk`
  (oversized Code nodes, embedded HTTP calls), `n8n:pinned-data` (test data
  pinned on active workflows), `n8n:naming` (convention regex or
  default-name detection), `n8n:inline-auth` (literal auth headers instead
  of credential references), and `n8n:in-git` (exports not under version
  control). Configurable via a new `n8n:` section in `.a2.yaml`
  (`code_node_line_limit`, `naming_regex`, `error_workflow_fail_ratio`, ...)
  and a `checks.n8n.disabled` list. Unparseable exports degrade checks to an
  error status — never a silent pass — and check output never contains
  secret values, only their locations.
- **`pkg/n8n`: parsing layer for n8n workflow audits** (groundwork for the
  upcoming `n8n:*` check domain). Defensively parses exported n8n workflow
  JSON (unknown node types retained, structural surprises recorded as parse
  issues rather than dropped), loads a directory into a content-hashed
  bundle, builds a directed connection graph with transitive reachability
  across main and error outputs (including agent tool attachment via
  `ai_tool` connections), and ships data-driven classification tables for
  untrusted triggers, side-effectful nodes, AI/agent nodes, and read- vs
  write-capable agent tools. No user-facing checks yet.
- **Checks now surface the exact command a2 runs**, so a check result is
  reproducible by hand. `a2 explain <id>` prints a `Command:` line with the
  command template for tool-based checks (e.g. `govulncheck ./...`). `a2 run`
  and verbose `a2 check -v`/`-vv` print the *resolved* command including its
  working directory (e.g. `$ cd nodeagent && govulncheck ./...`), and JSON/TOON
  output gain a `command` field. This makes it obvious when a check disagrees
  with a manual run because it executes inside a `source_dir` (cwd) rather than
  via a tool flag like `-C`, or via `uv run`/`poetry run`.
- **`a2 check --quick` (alias `--fast`)** runs only fast, static/IO-light checks
  (format, lint, file-existence, regex/config scans), skipping builds, tests,
  coverage/race runs, and network/dependency scans. Built for the inner loop and
  pre-commit; the full suite still runs by default and in CI. Built-in checks are
  classified via a new `Speed` field on `CheckMeta`; external checks can opt in
  with `speed: slow` in `.a2.yaml`. The GitHub Action gains a `quick` input and
  a pre-commit hook running `a2 check --quick` is included.
- **`execution.concurrency`** config option to cap the parallel worker pool
  (default: `GOMAXPROCS`).
- **`ERROR` and `SKIP` check statuses.** Internal failures (tool crash, panic,
  timeout) are now reported as `ERROR` ("a2 couldn't evaluate this") instead of
  being conflated with a code `FAIL`, and fail-fast cancellations are reported
  as `SKIP`. Both are excluded from the maturity score and do not, on their own,
  fail the suite. Surfaced in pretty, JSON (`errored`/`skipped` summary fields),
  and TOON output.

### Removed
- **Web UI and server mode removed.** The `a2 server` command, the React UI
  (`ui/`), the HTTP API, job queue, GitHub webhook/cloning, and the
  `docs/SERVER.md` / `docker-compose.yml` files have been deleted. `a2` is now a
  terminal-first CLI only. The `gorilla/mux` and `google/uuid` dependencies are
  gone. **Migration:** run checks with the `a2` CLI directly (e.g. in CI via the
  GitHub Action or pre-commit hook) instead of hosting the server.

### Added
- **Naming consistency check** (`common:naming`) - Detects mixed file naming conventions:
  - Classifies source files as snake_case, camelCase, PascalCase, kebab-case, or lowercase
  - Detects naming convention enforcement tools (ESLint, Pylint, RuboCop, Checkstyle, Clippy)
  - Pass when ≥90% of files follow the same convention or enforcement tool is configured
  - Warns when mixed conventions detected with details on which conventions are used
  - Skips test file suffixes/prefixes, non-code files, and common vendor directories

## [0.6.1] - 2026-02-24

### Changed
- **Security:filesystem check refactored** to reduce noise and focus on real threats:
  - Removed ENV VAR usage patterns (users consider config via env vars safe)
  - Now focuses on **write operations only** (previously flagged read operations too)
  - Added safe path detection: writes to `.`, `./`, `~/.config/`, and relative paths are allowed
  - System directory writes (`/etc`, `/var`, `/tmp`, `/usr`, `/bin`, `/home`, `/root`, `/sys`, `/proc`) flagged as high severity
  - Other write operations flagged as medium severity
  - Updated pass message: "No unsafe file writes or system directory access detected"

## [0.6.0] - 2026-01-24

### Added
- **Server command** (`a2 server`) - Run a2 as a web server with HTTP API and React UI:
  - Accepts GitHub URLs, clones repositories, runs checks, and returns results
  - Includes web UI built with React + TypeScript + TailwindCSS
  - Job queue with configurable worker pool (default: 5 concurrent jobs)
  - Automatic workspace cleanup after job completion
  - Background cleanup of old jobs and workspaces
  - Graceful shutdown on SIGINT/SIGTERM
  - Docker support with multi-stage build (Go + UI)
  - docker-compose configuration for easy deployment
  - API endpoints:
    - `POST /api/check` - Submit a GitHub URL for checking
    - `GET /api/check/{id}` - Get job status and results
    - `GET /health` - Health check endpoint
    - `GET /` - Serve React UI
- **Task commands** for server development:
  - `task server:ui:build` - Build React UI for production
  - `task server:build` - Build Docker image with UI
  - `task server:run` - Run a2 server in Docker
  - `task server:dev` - Run a2 server locally (requires Go)
  - `task server:dev:ui` - Run React UI dev server

## [0.5.3] - 2026-01-22

### Added
- **Verbose output flag** (`-v`, `-vv`) for `a2 check` command:
  - `-v` shows command output for failed and warning checks only
  - `-vv` shows command output for ALL checks (including passed)
  - Works with all output formats (pretty, JSON, TOON)
  - Useful for debugging why checks failed without needing `a2 run`
  - Example: `a2 check -v` or `a2 check -vv --format json`

## [0.5.1] - 2026-01-14

### Added
- **Run command** (`a2 run CHECK_ID`) to run a specific check with full output:
  - Shows complete stdout/stderr from the underlying tool (not truncated)
  - Useful for debugging why a check failed
  - Supports `--format json` for machine-readable output
  - Example: `a2 run go:race`, `a2 run common:secrets`
- **Explain command** (`a2 explain CHECK_ID`) to show detailed check information:
  - Displays: ID, Name, Description, Languages, Critical status, Suggestion
  - Example: `a2 explain go:race`
- **List checks with descriptions** (`a2 list checks --explain`):
  - Shows detailed descriptions inline with each check
  - Helps understand what each check does without running it
- **Validate commands** for user-defined profiles and targets:
  - `a2 profiles validate` - Validates all user profiles in ~/.config/a2/profiles/
  - `a2 targets validate` - Validates all user targets in ~/.config/a2/targets/
  - Checks for unknown check IDs with typo suggestions (using Levenshtein distance)
  - Warns about duplicate disabled checks
  - Warns when overriding built-in profiles/targets
- **Check descriptions**: Added detailed descriptions to all 80+ checks for use with `explain` command
- Added progress feedback to a2 check that shows "Running checks... (X/Y completed)" during execution.
  - Pretty format: Shows progress on stderr, e.g., "Running checks... (5/25 completed)"
  - JSON/TOON formats: No progress output (stdout remains clean for piping)
  - Progress updates as each check completes (works with both parallel and sequential modes)

### Changed
- **Check output now shows check ID**: Each result line now displays the check ID at the end
  - Example: `✓ PASS Go Build (1.9s) - go:build`
  - Helps users learn check IDs for use with `--skip`, `a2 run`, or `a2 explain`

## [0.5.0] - 2026-01-13

### Added
- **Doctor command** (`a2 doctor`) to check system for required external tools:
  - Detects OS, architecture, and available package managers
  - Shows installed vs missing tools for detected languages
  - Provides platform-specific install commands (brew, apt, go install, cargo, npm, pip)
  - Use `--all` to show tools for all languages
  - Supports `--format json` and `--format toon` for coding agents
- **List checks command** (`a2 list checks`) to display all available checks:
  - Shows all 84 checks grouped by language (Go, Python, Node.js, TypeScript, Java, Rust, Swift, Common)
  - Displays check IDs for use with `--skip` flag
  - Marks critical checks that cause failure
  - Alias: `a2 list c`

## [0.4.0] - 2026-01-12

### Added
- **Swift language support** with 8 checks:
  - `swift:project` - Detects Package.swift, extracts package info and dependencies
  - `swift:build` - Runs `swift build` to verify compilation
  - `swift:tests` - Runs `swift test` to execute tests
  - `swift:format` - Checks code formatting with swift-format or SwiftLint
  - `swift:lint` - Runs SwiftLint for linting and code quality
  - `swift:coverage` - Detects coverage tools (llvm-cov) and reports
  - `swift:deps` - Checks for dependency scanning configuration
  - `swift:logging` - Detects logging (OSLog, swift-log), warns on print()
- **TOON output format** (`--format toon`) for coding agents:
  - Token-Oriented Object Notation - minimal token usage for LLM consumption
  - Line-oriented format with indentation-based structure
  - Efficient encoding of arrays and tabular data
  - Spec: https://github.com/toon-format/spec
- **Config generator command** (`a2 add`) for creating `.a2.yaml` configuration files:
  - Interactive mode (`-i` flag) with guided prompts for profile, target, languages, files, and coverage
  - Non-interactive mode with CLI flags for scripted/automated config generation
  - Auto-detects project languages and shows them for confirmation in interactive mode
  - Validates profile and target names against available options
  - Generates minimal YAML (only non-default values) with helpful comments
  - Supports `--force` flag to overwrite existing config files
  - Supports custom output path via `--output` flag

### Changed
- **No-language detection now exits with error**: When no supported language is detected, a2 now exits with an error message listing supported languages instead of silently falling back to Go checks. Use `--lang` to explicitly specify the language.

## [0.3.1] - 2026-01-09

### Added
- **Monorepo support** via `source_dir` configuration per language:
  - Configure subdirectories for each language (e.g., `rust.source_dir: src-tauri`)
  - Language detection checks configured subdirectories for indicator files
  - Language-specific checks run in the configured source directory
  - Enables multi-language projects like Tauri (React + Rust) to be properly analyzed
- **Configurable profiles and targets**: User-defined profiles and targets stored in `~/.config/a2/`:
  - `~/.config/a2/profiles/` - Custom application profiles (override or extend built-ins)
  - `~/.config/a2/targets/` - Custom maturity targets
  - New commands: `a2 profiles init` and `a2 targets init` to bootstrap directories
  - User definitions override built-in profiles/targets with the same name
  - Profiles/targets show source indicator (built-in/user) in list output
- **Info status**: New check status for informational checks that don't affect maturity score
  - Checks with Info status are executed and displayed but excluded from score calculation
  - Useful for optional recommendations (e.g., "license not found" without penalty)
  - Output shows Info results with cyan color and `i` symbol in terminal
  - JSON output includes `info` count in summary
- **Application profiles** (`--profile` flag) for different application types:
  - `cli` - Command-line tools (skips health, k8s, metrics, api_docs, etc.)
  - `api` - Web services/APIs (all operational checks enabled)
  - `library` - Reusable packages (skips deployment and runtime checks)
  - `desktop` - Desktop applications (skips server-related checks)
- **Maturity targets** (`--target` flag) for project stage:
  - `poc` - Proof of Concept (minimal checks for early development)
  - `production` - All checks enabled (default)
- **New commands**:
  - `a2 profiles` - List available application profiles
  - `a2 targets` - List available maturity targets
- **P1 common checks** for application maturity:
  - `common:contributing` - Detects CONTRIBUTING.md, PR templates, issue templates, CODEOWNERS
  - `common:e2e` - Detects E2E testing (Cypress, Playwright, WebdriverIO, Puppeteer, etc.)
  - `common:tracing` - Detects distributed tracing (OpenTelemetry, Jaeger, Datadog, etc.)
  - `common:migrations` - Detects database migrations (Prisma, Alembic, Flyway, golang-migrate, etc.)
  - `common:config_validation` - Detects config validation (Pydantic, Zod, Viper, validator, etc.)
  - `common:retry` - Detects retry/resilience libraries (tenacity, backoff, Resilience4j, etc.)
  - `common:editorconfig` - Detects editor configuration (.editorconfig, VS Code, JetBrains)
- **TypeScript language support** with 9 checks:
  - `typescript:project` - Detects tsconfig.json, extracts compiler options and TypeScript version
  - `typescript:build` - Runs build script or `tsc --noEmit` to verify compilation
  - `typescript:tests` - Runs tests with Jest, Vitest, or Mocha (auto-detects)
  - `typescript:format` - Checks code formatting with Prettier, Biome, or dprint
  - `typescript:lint` - Runs ESLint, Biome, or oxlint for linting
  - `typescript:type` - Type checking with `tsc --noEmit` (critical check)
  - `typescript:coverage` - Detects coverage tools (Jest, Vitest, c8, nyc)
  - `typescript:deps` - Checks for vulnerabilities using npm/yarn/pnpm audit
  - `typescript:logging` - Detects logging libraries (winston, pino, tslog), warns on console.log
- **Rust language support** with 8 checks:
  - `rust:project` - Detects Cargo.toml, extracts package info, detects workspaces
  - `rust:build` - Runs `cargo check` to verify compilation
  - `rust:tests` - Runs `cargo test` to execute tests
  - `rust:format` - Checks code formatting with `cargo fmt --check`
  - `rust:lint` - Runs Clippy for linting and code quality (`cargo clippy`)
  - `rust:coverage` - Detects coverage tools (tarpaulin, llvm-cov) and reports
  - `rust:deps` - Checks for vulnerabilities using `cargo audit` or cargo-deny
  - `rust:logging` - Detects logging crates (tracing, log, slog), warns on println!

### Changed
- **BREAKING**: Refactored profiles system into profiles and targets:
  - Old `--profile=poc` is now `--target=poc`
  - Old `--profile=production` is now `--target=production`
  - New `--profile` flag now selects application type (cli, api, library, desktop)
  - Both flags can be combined: `a2 check --profile=cli --target=poc`

## [0.2.0] - 2026-01-08

### Added
- **Skip flags**: `--skip` flag to exclude checks by ID (e.g., `--skip=license,k8s`)
- **Built-in profiles**: `--profile` flag for predefined check sets:
  - `poc` - Minimal checks for proof of concept / early development
  - `library` - Focus on code quality, skip deployment checks
  - `production` - All checks enabled (default behavior)
- **Profiles command**: `a2 profiles` lists available profiles
- **Maturity estimation**: Automatic assessment of project maturity level based on check results:
  - Production-Ready: All checks pass (100% score, 0 warnings, 0 failures)
  - Mature: Most checks pass (≥80% score, 0 failures)
  - Development: Core functionality works (≥60% score, ≤2 failures)
  - Proof of Concept: Early stage (<60% score or >2 failures)
- **Java language support** with 8 checks:
  - `java:project` - Detects Maven (pom.xml) or Gradle (build.gradle) projects
  - `java:build` - Compiles with Maven or Gradle (auto-detects wrapper scripts)
  - `java:tests` - Runs JUnit/TestNG tests
  - `java:format` - Detects Spotless, google-java-format, EditorConfig, IDE formatters
  - `java:lint` - Detects Checkstyle, SpotBugs, PMD, Error Prone, SonarQube
  - `java:coverage` - Checks JaCoCo coverage reports against threshold
  - `java:deps` - Detects OWASP Dependency-Check, Snyk, Dependabot, Renovate
  - `java:logging` - Detects SLF4J, Logback, Log4j2; warns on System.out.println
- `common:k8s` check - Detects Kubernetes manifests, Helm charts, Kustomize, Docker Compose, Skaffold, and Tilt configurations
- `common:precommit` check - Detects pre-commit hooks (pre-commit, Husky, Lefthook, Overcommit, commitlint, lint-staged)
- `common:changelog` check - Detects changelog files and release tooling (GoReleaser, semantic-release, release-please)
- `common:secrets` check - Detects secret scanning tools and scans for hardcoded secrets
- `common:api_docs` check - Detects API documentation (OpenAPI/Swagger specs, documentation generators)
- `common:integration` check - Detects integration tests (directories, test files, E2E frameworks, testcontainers)
- `common:metrics` check - Detects metrics instrumentation (Prometheus, OpenTelemetry, Datadog, etc.)
- `common:errors` check - Detects error tracking configuration (Sentry, Rollbar, Bugsnag, etc.)
- `common:shutdown` check - Detects graceful shutdown handling (signal handlers, K8s lifecycle hooks)
- `common:env` check - Validates environment variable handling (.env.example, dotenv libraries, .gitignore)
- `common:license` check - Verifies dependency license compliance (FOSSA, go-licenses, SPDX, CycloneDX)
- `common:sast` check - Verifies SAST tooling is configured (Semgrep, CodeQL, SonarQube, Snyk, etc.)
- `backlog.md` documenting proposed maturity checks for future implementation

### Changed
- Updated documentation in `docs/CHECKS.md` with new checks

### Tests
- Added comprehensive test suites for all Java checks (build, tests, format, lint, coverage, deps, logging)
- Added test suites for new common checks (api_docs, integration, metrics, errors, shutdown)

## [0.1.0] - 2026-01-01

### Added
- Initial release
- Go checks: module, build, tests, race, format, vet, coverage, deps, cyclomatic, logging
- Python checks: project, build, tests, format, lint, type, coverage, deps, complexity, logging
- Node.js checks: project, build, tests, format, lint, type, coverage, deps, logging
- Common checks: file_exists, dockerfile, ci, health, external
- Multi-language auto-detection
- Parallel and sequential execution modes
- Pretty terminal output and JSON output formats
- External check support via `.a2.yaml` configuration
