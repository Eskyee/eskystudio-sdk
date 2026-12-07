# eskystudio (Go)

Official Go client for the [Esky Studio](https://eskystudio.space) public API.
Dependency-free — standard library only.

## Install

```sh
go get github.com/Eskyee/eskystudio-sdk/sdk/go
```

## Usage

```go
package main

import (
	"context"
	"fmt"

	eskystudio "github.com/Eskyee/eskystudio-sdk/sdk/go"
)

func main() {
	ctx := context.Background()
	client := eskystudio.NewClient()

	health, _ := client.Health(ctx)
	fmt.Println(health.OK)

	overview, _ := client.Overview(ctx, eskystudio.OverviewParams{Fields: []string{"studio"}})
	fmt.Println(overview.Studio)

	company, _ := client.Company(ctx)
	fmt.Println(company.Name)
}
```

The API is versioned in the path: `/api/v1` is the current version and
`/api` is an alias. Point at another base with `eskystudio.NewClientWithBase`.

## Docs

- Developer portal: <https://eskystudio.space/developers>
- OpenAPI spec: <https://eskystudio.space/openapi.json>
- MCP server: <https://eskystudio.space/mcp>

## License

MIT © Esky Studio
