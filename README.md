# Go Temporal Example

A simple Temporal workflow example in Go demonstrating basic workflow and activity patterns.

## Prerequisites

- Go 1.24.5+
- [Temporal CLI](https://docs.temporal.io/cli)

## Project Structure

```
├── cmd/
│   ├── client/         # Client to execute workflows
│   └── worker/         # Worker to process workflows
├── internal/
│   ├── activities/     # Activity definitions
│   └── workflows/      # Workflow definitions
└── Makefile           # Build and run commands
```

## Quick Start

1. **Start Temporal server**
   ```bash
   make temporal-start
   ```

2. **Run worker** (in another terminal)
   ```bash
   make worker-build-run
   ```

3. **Execute workflow** (in another terminal)
   ```bash
   make client-build-run
   ```

Or run everything at once:
```bash
make run-all
```

## Configuration

Create a `.env` file with:
```
TEMPORAL_HOST=localhost:7233
```

## Available Commands

- `make worker-build` - Build worker binary
- `make worker-run` - Run worker
- `make client-build` - Build client binary
- `make client-run` - Run client
- `make temporal-start` - Start Temporal dev server
- `make run-all` - Start all services concurrently

## What it does

The example implements a simple greeting workflow:
1. Client starts a workflow with a name parameter
2. Worker executes the workflow which calls an activity
3. Activity formats a greeting message
4. Result is returned to the client