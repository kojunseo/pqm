# Repository Guidelines

## Project Structure & Module Organization
- `main.go` boots the Bubble Tea TUI, requires a TTY, and wires `parquet.ReadParquetFile` into the UI state machine.
- `parquet/reader.go` loads Parquet files into header-ordered `[]map[string]interface{}` data.
- `ui/` contains the TUI: `model.go` state, `table.go` column slicing/rendering, `filter.go` and `sort.go` data transforms, `detail.go` row drill-down, `load.go` file prompt, `update.go` message handling, and `view.go` rendering helpers.
- `gen_sample.go` / `gen_sample.py` generate small sample files; `*.parquet` fixtures in repo are safe for local runs.

## Build, Test, and Development Commands
- `go run . sample.parquet` to launch the viewer for a file; `go run .` prompts for a filename.
- `go build -o parquet-opener` produces a binary suitable for local installs.
- `go fmt ./...` (tabs, gofmt style) and `go vet ./...` before sending changes.
- `go test ./...` (add tests first) or `go test ./... -run TestName -cover` for targeted/coverage checks.
- `python gen_sample.py` or `go run gen_sample.go` to regenerate demo data when adjusting schemas.

## Coding Style & Naming Conventions
- Use `gofmt` output as the source of truth; avoid manual alignment. Follow Go naming: exported identifiers in PascalCase, package-private in lowerCamelCase, and keep file names lowercase with underscores only when mirroring Go defaults.
- Keep UI mutations inside `update.go`/`model.go`; prefer pure helpers (e.g., column slicing, sorting) for testability. Wrap errors with context (`fmt.Errorf("failed to …: %w", err)`).
- When adding new key bindings or views, mirror existing message/command patterns and keep render logic in `view.go` or small helpers.

## Testing Guidelines
- Add table-driven tests in `*_test.go` beside the code. Use the bundled Parquet fixtures or ones generated via `gen_sample.*` to cover header parsing and row reshaping.
- For UI, unit-test pure helpers like `sliceVisibleHeaders`, filtering, and sorting functions; keep terminal-specific code thin.
- Run `go test ./...` before pushing; include a short note on datasets used for manual verification.

## Commit & Pull Request Guidelines
- Git history is minimal (`checkpoint`), so use concise, imperative summaries; conventional commit prefixes (`feat:`, `fix:`, `chore:`) are encouraged for clarity.
- PRs should state the user flow affected (load, filter, sort, detail), datasets used for testing, and risks. Attach terminal recordings or screenshots when UI changes are visible.
- Link any related issues, list commands run (`go fmt`, `go vet`, `go test`), and note if new sample data or binaries were added.
