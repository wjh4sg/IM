# go-im

`go-im` is a local-first instant messaging demo written in Go. It is intentionally small and single-binary, but now includes a more complete engineering baseline for local development, CI validation, Docker packaging, and repeatable smoke checks.

## Project Positioning

- Demo IM only: single process, in-memory history, browser UI, WebSocket chat.
- Engineering goal: easy to run, easy to verify, easy to package, easy to hand to another developer.
- Non-goals for this iteration: persistence, authentication, reconnect logic, distributed deployment.

## Repository Use

- Primary remote target: `https://github.com/wjh4sg/IM`
- Default branch: `main`
- License: MIT
- This repository is intended to be a public demo-quality Go project with a stable engineering baseline, not a production messaging service.

## Quick Start

POSIX or CI style:

```bash
make run
```

Windows PowerShell 7:

```powershell
./scripts/run.ps1
```

Then open:

```text
http://127.0.0.1:8080
```

Open multiple tabs or browsers, choose different nicknames, join the same room, and chat in real time.

## Local Development Commands

Standard POSIX and CI entrypoints:

```bash
make fmt
make test
make test-race
make vet
make build
make run
make smoke
make docker-build
```

Notes:

- `make` is the standard POSIX and CI entrypoint.
- On Windows, prefer the PowerShell scripts below instead of assuming local `make.exe` fully matches the Ubuntu runner behavior.

Artifacts:

- POSIX build output: `bin/go-im`
- Info endpoint: `GET /infoz`
- Health endpoint: `GET /healthz`

## Windows PowerShell Workflow

Standard Windows entrypoints:

```powershell
./scripts/test.ps1
./scripts/build.ps1
./scripts/run.ps1
./scripts/smoke.ps1
```

Windows build output:

```text
bin\go-im.exe
```

## Docker Usage

Build the image:

```bash
docker build -t go-im:dev .
```

Run the container with an explicit listen address so the service is reachable outside the container:

```bash
docker run --rm -p 8080:8080 -e IM_ADDR=0.0.0.0:8080 go-im:dev
```

Then open:

```text
http://127.0.0.1:8080
```

## Configuration

The app is configured through environment variables. A sample file is provided in `.env.example`.

| Variable | Default | Description |
|---|---|---|
| `IM_ADDR` | `127.0.0.1:8080` | HTTP listen address |
| `IM_HISTORY_LIMIT` | `50` | In-memory history size per room |
| `IM_SHUTDOWN_TIMEOUT` | `5s` | Graceful shutdown timeout |

Example:

```powershell
$env:IM_ADDR = '127.0.0.1:18080'
$env:IM_HISTORY_LIMIT = '100'
./scripts/run.ps1
```

Runtime endpoints:

- `GET /healthz` returns `200 ok`
- `GET /infoz` returns build metadata as JSON

Build metadata fields:

```json
{
  "name": "go-im",
  "version": "dev",
  "commit": "unknown",
  "builtAt": "unknown"
}
```

## Verification And CI

Local verification is aligned with GitHub Actions:

```bash
go test ./...
go test -race ./...
go vet ./...
make build
make smoke
docker build -t go-im:dev .
```

GitHub CI is defined in `.github/workflows/ci.yml` and runs:

- formatting check with `gofmt`
- unit and integration tests
- race tests
- `go vet`
- build with injected version metadata
- smoke validation
- Docker image build

GitHub Actions trigger modes:

- automatic on `push`
- automatic on `pull_request`
- manual via `workflow_dispatch` from the Actions tab

Local CI simulation:

- Windows path: `./scripts/test.ps1`, `./scripts/build.ps1`, `./scripts/smoke.ps1`
- Ubuntu-like path: `act push -j ubuntu -P ubuntu-latest=catthehacker/ubuntu:act-latest --container-architecture linux/amd64`
- POSIX shell path: `bash ./scripts/smoke.sh`

## Known Boundaries

- Messages are stored in memory only and disappear when the server stops.
- The default local address is loopback-only to avoid accidental LAN exposure.
- The Windows smoke script verifies startup and endpoint responses, then stops the process; graceful signal handling is validated in Go tests and by the POSIX smoke path.
- This repository is engineered as a solid demo and collaboration baseline, not as a production IM service.
