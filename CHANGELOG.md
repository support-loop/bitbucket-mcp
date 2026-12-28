# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### New Features

#### MCP Server

- **Bitbucket MCP server** — new read-only MCP server over streamable HTTP (`POST /api/v1/mcp`), replacing the template Telegram/Fiber scaffold. Requires `BITBUCKET__TOKEN` (read-scoped Bitbucket access token) at startup.
  ```sh
  cp .env.example .env   # set BITBUCKET__TOKEN
  go run . serve
  ```
- **`list_repositories` tool** — list repositories in a workspace with optional Bitbucket query (`q`), role (`owner`, `admin`, `contributor`, `member`), and sort filters; paginated with `pagelen` 1–100 (default 25) and `page` ≥ 1 (default 1).
- **`get_repository` tool** — fetch one repository by workspace and slug, including SSH/HTTPS clone URLs, main branch, language, and timestamps.
- **Bitbucket client library** — framework-free read-only client in `pkg/bitbucket` with Bearer auth and a typed error taxonomy (auth, not found, validation, rate limited with `Retry-After`, upstream).
- **Observability** — health probes (`/health/live`, `/health/ready`, `/health/startup`), OpenAPI docs at `/api/v1/docs`, and Prometheus tool-call metrics (`mcp_tool_calls_total`, `mcp_tool_duration_seconds`) at `/metrics`.

### Bug Fixes

- **`list_repositories` defaults applied** — omitted `pagelen`/`page` now send the advertised defaults (25 / 1) instead of omitting the parameters.
- **Empty upstream bodies rejected** — a successful response with an empty repository body or a missing `values` list envelope is now reported as an upstream error instead of a false success.
- **HTTP-date `Retry-After`** — the rate-limit delay is parsed when Bitbucket sends an HTTP date instead of seconds; past dates mean "retry now".
- **`Retry-After` overflow clamped** — oversized seconds values no longer overflow the duration conversion.
