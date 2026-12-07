# eskystudio — CLI & SDKs

Official clients for the [Esky Studio](https://eskystudio.space) public API.
One small, dependency-free client per ecosystem, all wrapping the same
versioned REST API (`https://eskystudio.space/api/v1`).

| Ecosystem | Install | Source |
|-----------|---------|--------|
| **CLI (npm)** | `npx eskystudio` | [`cli/`](./cli) |
| **Python (PyPI)** | `pip install eskystudio` | [`sdk/python/`](./sdk/python) |
| **Go (modules)** | `go get github.com/Eskyee/eskystudio-sdk/sdk/go` | [`sdk/go/`](./sdk/go) |
| **Ruby (RubyGems)** | `gem install eskystudio` | [`sdk/ruby/`](./sdk/ruby) |

All clients expose the same operations:

- `overview` — high-level studio information
- `page <path>` — markdown + HTML URLs for a page
- `blog <query>` — search blog posts
- `case-studies` — cursor-paginated case studies
- `company` — structured company information
- `health` — health check

## Docs

- Developer portal: <https://eskystudio.space/developers>
- OpenAPI spec: <https://eskystudio.space/openapi.json>
- MCP server: <https://eskystudio.space/mcp>

## License

MIT © Esky Studio
