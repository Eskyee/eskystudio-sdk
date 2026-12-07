# eskystudio CLI

Official command-line client for the [Esky Studio](https://eskystudio.space) public API.
Script studio data — overview, pages, blog search, case studies, company info and
health — from the terminal, without building an API integration.

## Install

```sh
npx eskystudio --help
# or
npm install -g eskystudio
```

## Usage

```sh
eskystudio overview              # Studio overview (services, work, contact)
eskystudio page /about           # Page reference (markdown + HTML URLs)
eskystudio blog "agent readiness" 5   # Search blog posts (default 5)
eskystudio work                  # List case studies
eskystudio company               # Structured company information
eskystudio health                # Health check
eskystudio openapi               # Print the OpenAPI spec URL
eskystudio --help | --version
```

All output is JSON on stdout; errors print to stderr with a non-zero exit code.

## Environment

- `ESKYSTUDIO_API` — override the API base (default `https://eskystudio.space/api`).

## Docs

- Developer portal: <https://eskystudio.space/developers>
- OpenAPI spec: <https://eskystudio.space/openapi.json>
- MCP server: <https://eskystudio.space/mcp>

## License

MIT © Esky Studio
