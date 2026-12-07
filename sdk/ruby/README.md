# eskystudio (Ruby)

Official Ruby client for the [Esky Studio](https://eskystudio.space) public API.
Dependency-free — standard library only.

## Install

```sh
gem install eskystudio
```

## Usage

```ruby
require "eskystudio"

client = Eskystudio::Client.new
client.health                       # health check
client.overview(fields: ["studio"]) # high-level studio information
client.page("/about")               # markdown + HTML URLs for a page
client.search_blog("agent readiness") # search blog posts
client.case_studies                 # list case studies
client.company                      # structured company info
```

Errors raise `Eskystudio::Error` (RFC 9457 problem details), carrying `.status`
and `.hint`:

```ruby
begin
  Eskystudio::Client.new.search_blog("")
rescue Eskystudio::Error => e
  warn "#{e.status} #{e.hint}"
end
```

## Docs

- Developer portal: <https://eskystudio.space/developers>
- OpenAPI spec: <https://eskystudio.space/openapi.json>
- MCP server: <https://eskystudio.space/mcp>

## License

MIT © Esky Studio
