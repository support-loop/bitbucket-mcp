<a id="readme-top"></a>

<!-- PROJECT SHIELDS -->
[![Contributors][contributors-shield]][contributors-url]
[![Forks][forks-shield]][forks-url]
[![Stargazers][stars-shield]][stars-url]
[![Issues][issues-shield]][issues-url]
[![Apache License][license-shield]][license-url]
[![Go][go-shield]][go-url]

<!-- PROJECT LOGO -->
<br />
<div align="center">
  <a href="https://github.com/support-loop/bitbucket-mcp">
    <img src="https://raw.githubusercontent.com/golang-samples/gopher-vector/master/gopher.png" alt="Logo" width="120" height="120">
  </a>

<h3 align="center">bitbucket-mcp</h3>

  <p align="center">
    Read-only Bitbucket MCP server over streamable HTTP for the Support Loop agent.
    <br />
    <a href="https://github.com/support-loop/bitbucket-mcp"><strong>Explore the docs »</strong></a>
    <br />
    <br />
    <a href="https://github.com/support-loop/bitbucket-mcp/issues">Report Bug</a>
    ·
    <a href="https://github.com/support-loop/bitbucket-mcp/issues">Request Feature</a>
  </p>
</div>



<!-- TABLE OF CONTENTS -->
- [About The Project](#about-the-project)
  - [Built With](#built-with)
  - [Features](#features)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [Installation](#installation)
- [Usage](#usage)
- [Configuration](#configuration)
- [Roadmap](#roadmap)
- [Contributing](#contributing)
- [License](#license)
- [Contact](#contact)
- [Acknowledgments](#acknowledgments)



<!-- ABOUT THE PROJECT -->
## About The Project

`bitbucket-mcp` exposes Bitbucket Cloud repository reads as Model Context Protocol (MCP) tools over streamable HTTP. It is built for the Support Loop agent, which needs repository metadata (visibility, language, main branch, clone URLs) without write access or a local clone.

The server is read-only: it never clones, pushes, or mutates Bitbucket resources. Repository tools are annotated read-only, idempotent, and non-destructive, and every tool call is recorded in Prometheus metrics.

Use this server when an agent should answer questions about Bitbucket repositories — list them, filter them, and fetch one repository's detail including its clone URLs.

<p align="right">(<a href="#readme-top">back to top</a>)</p>


### Built With

* [![Go][go-shield]][go-url]
* [![Fiber][fiber-shield]][fiber-url]
* [![Fx][fx-shield]][fx-url]
* [![CLI][cli-shield]][cli-url]
* [![Swagger][swagger-shield]][swagger-url]
* [![MCP][mcp-shield]][mcp-url]

<p align="right">(<a href="#readme-top">back to top</a>)</p>


### Features

* **MCP endpoint over HTTP** — stateless, JSON-only streamable HTTP at `POST /api/v1/mcp` (official Go MCP SDK).
* **`list_repositories` tool** — list repositories in a workspace (required `workspace`) with optional `q` (Bitbucket filter expression, e.g. `name~"retail"`), `role` (`owner`, `admin`, `contributor`, `member`), and `sort` (e.g. `-updated_on`, `name`) filters. Paginated: `pagelen` 1–100 (**default 25**), `page` ≥ 1 (**default 1**). Returns summaries with `full_name`, `slug`, `name`, `is_private`, `language`, `main_branch`, `updated_on`, `html_url`, plus `page`, `pagelen`, `size`, and `has_more`.
* **`get_repository` tool** — fetch one repository by `workspace` + `repo_slug`, including the summary fields above plus `created_on`, `scm`, and SSH/HTTPS `clone_urls`.
* **Typed error taxonomy** — upstream failures are mapped to model-facing messages: auth (401/403), not found (404), validation (other 4xx), rate limited (429, with the `Retry-After` delay when Bitbucket sends one), and upstream (5xx / network). Invalid input is rejected before any upstream call.
* **Bitbucket client library** — framework-free client in `pkg/bitbucket` (GET-only) used by the tools; Bearer-token auth.
* **Observability** — Prometheus metrics at `/metrics`: `mcp_tool_calls_total{tool,outcome}` and `mcp_tool_duration_seconds{tool}`; health probes at `/health`, `/health/live`, `/health/ready`, `/health/startup`; OpenAPI docs at `/api/v1/docs`.

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- GETTING STARTED -->
## Getting Started

### Prerequisites

* Go 1.26.7+
  ```sh
  go version
  ```
* A Bitbucket Cloud access token with read scopes (repository or workspace access token; app passwords are not used).
* `golangci-lint` v2.14.0 or later (optional, for `make lint`)
  ```sh
  golangci-lint version
  ```
* `swag` CLI for docs generation
  ```sh
  go install github.com/swaggo/swag/cmd/swag@latest
  ```

### Installation

1. Clone the repo.
   ```sh
   git clone https://github.com/support-loop/bitbucket-mcp.git
   cd bitbucket-mcp
   ```
2. Download dependencies.
   ```sh
   make deps
   ```
3. Configure the server: copy `.env.example` to `.env` and set `BITBUCKET__TOKEN`.
   ```sh
   cp .env.example .env
   ```
4. Build the binary.
   ```sh
   make build
   ```

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- USAGE EXAMPLES -->
## Usage

Run the server (default command):

```sh
go run .
```

Or with live reload:

```sh
make air
```

CLI commands:

```sh
go run . --help                     # list commands
go run . serve                      # explicit serve (default)
go run . --version                  # print version
```

Default server address is `127.0.0.1:3000`. The MCP endpoint is `POST http://127.0.0.1:3000/api/v1/mcp` (stateless JSON streamable HTTP).

Connect an MCP client to the endpoint, then call the tools:

```json
// list_repositories
{"workspace": "support-loop", "role": "member", "pagelen": 25, "page": 1}

// get_repository
{"workspace": "support-loop", "repo_slug": "bitbucket-mcp"}
```

Helpful endpoints:

* Health probes: `http://127.0.0.1:3000/health/live` (plus `/health`, `/health/ready`, `/health/startup`).
* OpenAPI docs: `http://127.0.0.1:3000/api/v1/docs`.
* Prometheus metrics: `http://127.0.0.1:3000/metrics`.

Quality checks:

```sh
make fmt
make lint
make test
make coverage
```

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- CONFIGURATION -->
## Configuration

Configuration is loaded via `go-core-fx/config` with precedence (lowest to highest): optional YAML file (`CONFIG_PATH`) < `.env` < environment variables. Nested keys use `__` as separator (e.g. `http.openapi.enabled` → `HTTP__OPENAPI__ENABLED`). See [`.env.example`](.env.example) for the authoritative, fully documented list — the table below mirrors it.

| Variable | Default | Description |
| --- | --- | --- |
| `CONFIG_PATH` | *(unset)* | Optional YAML config file loaded before `.env` and env vars; a missing file is ignored. |
| `DEBUG` | `false` | Enables debug-level logging (read by the logger directly, not part of the config struct). |
| `HTTP__ADDRESS` | `127.0.0.1:3000` | Address the Fiber HTTP server binds to. |
| `HTTP__PROXY_HEADER` | `X-Forwarded-For` | Header Fiber trusts for the client IP behind a proxy. |
| `HTTP__PROXIES` | `[]` | Trusted proxies (JSON array of strings). |
| `HTTP__OPENAPI__ENABLED` | `true` | Serves OpenAPI docs under `/api/v1/docs`. |
| `HTTP__OPENAPI__PUBLIC_HOST` | *(empty)* | Host advertised in the OpenAPI document behind a proxy. |
| `HTTP__OPENAPI__PUBLIC_PATH` | *(empty)* | Base path advertised in the OpenAPI document behind a proxy. |
| `BITBUCKET__TOKEN` | *(required)* | Read-scoped Bitbucket access token sent as Bearer on every request; the server fails to start without it. |
| `BITBUCKET__BASE_URL` | `https://api.bitbucket.org/2.0/` when empty | Bitbucket Cloud API base URL (override for tests only). |
| `HTTP_CLIENT__PROXY_URL` | *(empty: direct)* | Proxy for outbound requests to Bitbucket. |
| `HTTP_CLIENT__BYPASS` | *(empty)* | Hosts/patterns excluded from the proxy. |
| `HTTP_CLIENT__TIMEOUT` | `30s` | Bounds every upstream call; prevents hanging on a stalled connection. |
| `HTTP_CLIENT__MAX_IDLE_CONNS` | `0` (stdlib default) | Max idle connections in the transport pool. |
| `HTTP_CLIENT__MAX_IDLE_CONNS_PER_HOST` | `0` (stdlib default) | Max idle connections per host. |
| `HTTP_CLIENT__IDLE_CONN_TIMEOUT` | `0s` (stdlib default) | How long an idle connection is kept. |
| `HTTP_CLIENT__TLS__ROOT_CA_FILE` | *(empty: system roots)* | File with a custom root CA for upstream TLS verification. |
| `HTTP_CLIENT__TLS__ROOT_CA_PEM` | *(empty: system roots)* | Inline PEM-encoded custom root CA. |
| `HTTP_CLIENT__TLS__ROOT_CA_REPLACE_SYSTEM` | `false` | When true, only the custom root CA is trusted. |

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- ROADMAP -->
## Roadmap

- [x] Read-only MCP server over streamable HTTP
- [x] Repository tools (`list_repositories`, `get_repository`)
- [ ] Pull request tools (advertised in the MCP implementation description, not yet registered)
- [ ] Authentication on the MCP endpoint (currently unauthenticated)

See the [open issues](https://github.com/support-loop/bitbucket-mcp/issues) for a full list of proposed features (and known issues).

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- CONTRIBUTING -->
## Contributing

Contributions are what make the open source community such an amazing place to learn, inspire, and create. Any contributions you make are **greatly appreciated**.

If you have a suggestion that would make this better, please fork the repo and create a pull request. You can also open an issue with the tag "enhancement".
Don't forget to give the project a star! Thanks again!

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- LICENSE -->
## License

Distributed under the Apache 2.0 License. See `LICENSE` for more information.

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- CONTACT -->
## Contact

Maintainer: [@capcom6](https://github.com/capcom6)

Project Link: [https://github.com/support-loop/bitbucket-mcp](https://github.com/support-loop/bitbucket-mcp)

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- ACKNOWLEDGMENTS -->
## Acknowledgments

* [Best README Template](https://github.com/othneildrew/Best-README-Template)
* [Go Fiber](https://github.com/gofiber/fiber)
* [Uber Fx](https://github.com/uber-go/fx)
* [Model Context Protocol Go SDK](https://github.com/modelcontextprotocol/go-sdk)
* [Shields.io](https://shields.io)

<p align="right">(<a href="#readme-top">back to top</a>)</p>



<!-- MARKDOWN LINKS & IMAGES -->
[contributors-shield]: https://img.shields.io/github/contributors/support-loop/bitbucket-mcp.svg?style=for-the-badge
[contributors-url]: https://github.com/support-loop/bitbucket-mcp/graphs/contributors
[forks-shield]: https://img.shields.io/github/forks/support-loop/bitbucket-mcp.svg?style=for-the-badge
[forks-url]: https://github.com/support-loop/bitbucket-mcp/network/members
[stars-shield]: https://img.shields.io/github/stars/support-loop/bitbucket-mcp.svg?style=for-the-badge
[stars-url]: https://github.com/support-loop/bitbucket-mcp/stargazers
[issues-shield]: https://img.shields.io/github/issues/support-loop/bitbucket-mcp.svg?style=for-the-badge
[issues-url]: https://github.com/support-loop/bitbucket-mcp/issues
[license-shield]: https://img.shields.io/github/license/support-loop/bitbucket-mcp.svg?style=for-the-badge
[license-url]: https://github.com/support-loop/bitbucket-mcp/blob/master/LICENSE
[go-shield]: https://img.shields.io/badge/go-1.26.7%2B-00ADD8?style=for-the-badge&logo=go
[go-url]: https://go.dev/
[fiber-shield]: https://img.shields.io/badge/Fiber-v3-00b894?style=for-the-badge
[fiber-url]: https://github.com/gofiber/fiber
[fx-shield]: https://img.shields.io/badge/Uber%20Fx-DI-6f42c1?style=for-the-badge
[fx-url]: https://github.com/uber-go/fx
[cli-shield]: https://img.shields.io/badge/urfave%2Fcli-v3-00b4d8?style=for-the-badge
[cli-url]: https://github.com/urfave/cli
[swagger-shield]: https://img.shields.io/badge/OpenAPI-Swagger-85EA2D?style=for-the-badge
[swagger-url]: https://github.com/swaggo/swag
[mcp-shield]: https://img.shields.io/badge/MCP-Go%20SDK-6f42c1?style=for-the-badge
[mcp-url]: https://github.com/modelcontextprotocol/go-sdk
