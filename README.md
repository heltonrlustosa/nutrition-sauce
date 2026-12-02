# Nutrition Sauce MCP Server

Nutrition Sauce is a read-only [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server that exposes the food catalog in `data/food.json` to compatible AI clients. It loads and validates the JSON catalog at startup, then serves search, food lookup, and category listing tools.

The server performs direct catalog lookup. It does not use retrieval-augmented generation (RAG), calculate nutrition values, convert units, or produce nutrition recommendations. Nutrient values and their source attribution are returned as stored in the dataset.

## Requirements

- Go 1.27.3 or newer (the minimum version declared by `go.mod`)
- A compatible MCP client for interactive use

## Build and run

From the repository root:

```bash
go mod download
go test ./...
go build -o nutrition-sauce-server ./cmd/nutrition-sauce
```

The default transport is STDIO, which is appropriate when an MCP client launches the server as a local process. Run it from the repository root so the default relative dataset path resolves:

```bash
./nutrition-sauce-server
```

The process waits for MCP messages on standard input and writes protocol messages to standard output. Do not use standard output for application logs when running over STDIO.

### Connect with Codex

Build the executable as shown above, then add a local STDIO server entry to `~/.codex/config.toml`. Replace the example paths with the absolute paths on your machine:

```toml
[mcp_servers.nutrition-sauce]
command = "/absolute/path/to/nutrition-sauce-server"
args = []
cwd = "/absolute/path/to/nutrition-sauce"
startup_timeout_sec = 30

[mcp_servers.nutrition-sauce.env]
NUTRITION_SAUCE_TRANSPORT = "stdio"
NUTRITION_SAUCE_DATASET_PATH = "/absolute/path/to/nutrition-sauce/data/food.json"
```

Save the configuration and restart Codex. Use `/mcp` in the composer to confirm the server is connected and its tools are available.

### Streamable HTTP

For local HTTP testing, start the server with:

```bash
NUTRITION_SAUCE_TRANSPORT=streamable-http \
NUTRITION_SAUCE_HTTP_ADDRESS=127.0.0.1:8080 \
NUTRITION_SAUCE_DATASET_PATH=data/food.json \
./nutrition-sauce-server
```

The MCP endpoint is `http://127.0.0.1:8080/mcp`. The implementation currently does not authenticate HTTP requests; keep the listener on loopback and do not expose it to a network.

## Configuration

Configuration is read from environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `NUTRITION_SAUCE_TRANSPORT` | `stdio` | `stdio` or `streamable-http` |
| `NUTRITION_SAUCE_HTTP_ADDRESS` | `127.0.0.1:8080` | Listen address used by Streamable HTTP |
| `NUTRITION_SAUCE_DATASET_PATH` | `data/food.json` | Path to the JSON catalog, relative to the process working directory unless absolute |

The server rejects unsupported transports, empty dataset paths, and invalid HTTP addresses or ports during configuration loading.

## MCP tools

### `search_foods`

Search by a case-insensitive substring of the canonical name, alternative names, or localized names. The optional category filter is an exact match.

Input:

| Field | Type | Required | Rules |
| --- | --- | --- | --- |
| `query` | string | No | Name text to search; omitted or empty returns all foods matching the category |
| `category` | string | No | Exact category value |
| `limit` | integer | No | 1–100 when supplied; defaults to 20 |
| `offset` | integer | No | Zero or greater; defaults to 0 |

Output has `items`, `total`, `limit`, and `offset`. Results are ordered by canonical name and then ID, so pages are stable for the same catalog.

### `get_food`

Input: `id` (required string). Output: an object with a `food` field containing the matching catalog record. An unknown ID returns a `food not found` tool error.

### `list_categories`

Takes no input. Returns the distinct categories in alphabetical order.

## Food and nutrient data

Each record in the top-level `foods` array includes its ID, source ID, canonical name, alternative names, category, source group, serving size, base amount, tags, allergen information, nutrients, source status, and localized names.

Each nutrient is keyed by a dataset nutrient identifier and contains a display `label`, `unit`, and source values named `taco`, `usda`, and `outros`. A source value is either a number or `null`:

- `null` means that source has no recorded value for the nutrient.
- `0` is a recorded numeric value and is distinct from `null`.

The server returns these source values without calculating per-serving amounts, filling missing values, reconciling sources, or converting units. `base_amount` and `serving_size` are metadata from the record; the server does not use them to scale nutrient values.

## Project structure

```text
.
├── cmd/
│   └── nutrition-sauce/
│       └── main.go                         Application entry point and dependency wiring
├── data/
│   └── food.json                            Source catalog
├── docs/
│   ├── adr/                                 Architecture decision records
│   └── assets/
│       └── diagrams/                        Mermaid architecture diagrams
├── internal/
│   ├── application/
│   │   └── food/
│   │       ├── catalog.go                   Catalog search and lookup use cases
│   │       └── catalog_test.go              Application tests
│   ├── config/
│   │   └── config.go                        Environment configuration and validation
│   ├── domain/
│   │   └── food/
│   │       ├── food.go                      Food and nutrient types
│   │       └── repository.go                Catalog repository interface
│   └── infrastructure/
│       ├── data/
│       │   └── json_repository.go           JSON loading, validation, and in-memory search
│       └── mcp/
│           ├── tools.go                     MCP tool definitions and handlers
│           └── transports.go                STDIO and Streamable HTTP transports
├── go.mod                                   Go module and dependencies
└── README.md                                Project documentation
```

The dependency direction follows Clean Architecture: the domain defines catalog types and the repository interface; the application layer implements catalog use cases; infrastructure provides JSON and MCP adapters; `cmd/nutrition-sauce` wires them together.

## Development

Run the Go test suite and build from the repository root:

```bash
go test ./...
go build ./...
```

Architecture decisions are documented in [`docs/adr/`](docs/adr/), and diagrams are stored in [`docs/assets/diagrams/`](docs/assets/diagrams/).

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).
