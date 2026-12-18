# Catwalk - AI Provider Database

## Build/Test Commands

- `go run .` - Build and run the main HTTP server on :8080
- `go run ./cmd/{provider-name}` - Build and run a CLI to update the `{provider-name}.json` file
- `go run ./cmd/format` - Reformat every file in `internal/providers/configs/` (run after updating a config, by hand or via a generator)
- `go test ./...` - Run all tests
- `bun install --cwd web` - Install catalog UI dependencies
- `bun run --cwd web dev` - Vite dev server on :5173, proxying the API to :8080
- `bun run --cwd web build` - Build the catalog UI into `internal/web/dist`
- `bun run --cwd web format` - Format Elm sources (not the vendored `src/ui`)
- `bun run --cwd web typecheck` - Typecheck Elm

## Code Style Guidelines

- Package comments: Start with "Package name provides/represents..."
- Imports: Standard library first, then third-party, then local packages
- Error handling: Use `fmt.Errorf("message: %w", err)` for wrapping
- Struct tags: Use json tags with omitempty for optional fields
- Constants: Group related constants with descriptive comments
- Types: Use custom types for IDs (e.g., `InferenceProvider`, `Type`)
- Naming: Use camelCase for unexported, PascalCase for exported
- Comments: Use `//nolint:directive` for linter exceptions
- HTTP: Always set timeouts, use context, defer close response bodies
- JSON: Generators use `json.MarshalIndent`; `pkg/jsonfmt` (via `go run ./cmd/format`) then collapses small objects and arrays onto single lines. The server serves `/v2/providers` and `/v3/providers` already formatted with `jsonfmt`. Validate unmarshaling
- File permissions: Use 0o600 for sensitive config files
- Always format code with `gofumpt`

## Model pricing

Model pricing lives in a nested `pricing` object and is in **dollars per
1M tokens**:

```json
"pricing": {
  "input": 10,
  "output": 50,
  "cache_create": 12.5,
  "cache_hit": 0.25
}
```

Provider pages usually quote per-million prices (e.g. "$3/M") — that is
exactly what goes in the config.

- `cache_create` = cache **creation** (write) price
- `cache_hit` = cache **read** price

Providers usually advertise a single discounted "cached" price (e.g.
"$0.044/M cached") — that is the cache **read** price, so it goes in
`cache_hit`. Omit `cache_create` (or leave it at 0) unless the provider
explicitly prices cache writes (Anthropic-style). Zero-valued cache fields
are omitted from the configs.

## Adding more provider commands

- Create the `./cmd/{provider-name}/main.go` file
- Try to use the provider API to figure out the available models. If there's no
  endpoint for listing the models, look for some sort of structured text format
  (usually in the docs). If none of that exist, refuse to create the command,
  and add it to the `MANUAL_UPDATES.md` file.
- Add it to `.github/workflows/update.yml`

## Updating providers manually

### Zai

For `zai`, we'll need to grab the model list and capabilities from `https://docs.z.ai/guides/overview/overview`.

That page does not contain the exact `context_window` and `default_max_tokens` though. We can grab the exact value from `./internal/providers/configs/openrouter.json`.
