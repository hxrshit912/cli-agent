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

## Installation

To build and install Nova globally so it can be run from any directory:

1. Clone the repository and navigate into it:
   ```bash
   git clone https://github.com/your-username/nova.git
   cd nova
   ```
2. Build the executable:
   ```bash
   go build -o nova main.go
   ```
3. Move the executable to your system's `PATH` (requires `sudo` on Linux/macOS):
   ```bash
   sudo mv nova /usr/local/bin/
   ```
4. Verify the installation:
   ```bash
   which nova
   # Should output: /usr/local/bin/nova
   ```

## Usage

Nova supports two primary modes of interaction. The same AI execution engine powers both modes, ensuring a consistent experience.

### 1. Interactive Mode (REPL)
Launch Nova's chatbot interface to hold multi-turn conversations and execute multiple actions in a persistent session.
```bash
nova
```

### 2. One-Shot CLI Mode
Execute a single command or ask a single question directly from your terminal, without entering the REPL.
```bash
nova commit my changes
nova check git status
```
