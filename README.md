# Nova

Nova is an AI-powered developer terminal application. 
Version 0.1 focuses on simplifying Git and GitHub workflows directly from your command line.

## Architecture

Nova follows Clean Architecture and SOLID principles, ensuring it remains easy to extend and maintain as new features are added.

### Structure
- `cmd/`: Cobra CLI commands and application entry points.
- `internal/`: Private application code separated by domain.
  - `ai/`: AI model interactions.
  - `config/`: Configuration loading (YAML).
  - `executor/`: Executes planned actions.
  - `git/`: Local Git CLI interactions.
  - `github/`: GitHub CLI (gh) interactions.
  - `logger/`: Centralized logging.
  - `models/`: Domain models and shared structs.
  - `parser/`: Input parsing.
  - `planner/`: Goal breakdown and planning.
  - `ui/`: Terminal user interface handling.
  - `validator/`: Safety and correctness validation.
- `configs/`: Application configuration files.
- `docs/`: Project documentation.
- `tests/`: End-to-end and integration tests.

## Development

1. Ensure Go is installed.
2. Clone the repository.
3. Run `go mod tidy` to download dependencies.
4. Run `go run main.go` to start the application.
