# eskystudio (Python)

Official Python client for the [Esky Studio](https://eskystudio.space) public API.
Dependency-free — uses the standard library (`urllib`) only.

## Install

```sh
pip install eskystudio
```

## Usage

```python
from eskystudio import Client

api = Client()

api.overview()                    # high-level studio information
api.page("/about")                # markdown + HTML URLs for a page
api.search_blog("agent readiness")  # search blog posts
api.case_studies()                # list case studies
api.company()                     # structured company info
api.health()                      # health check
```

Errors raise `EskystudioError` (RFC 9457 problem details), carrying `.status`
and `.hint`:

```python
from eskystudio import Client, EskystudioError

try:
    Client().search_blog("")  # missing query
except EskystudioError as err:
    print(err.status, err.hint)
```

## Environment

Pass a custom base URL for staging or tests:

```python
Client(base_url="https://eskystudio.space/api")
```

## Docs

- Developer portal: <https://eskystudio.space/developers>
- OpenAPI spec: <https://eskystudio.space/openapi.json>
- MCP server: <https://eskystudio.space/mcp>

## License

MIT © Esky Studio
