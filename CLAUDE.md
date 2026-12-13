# 3270Connect

Automation toolkit for IBM mainframe 3270 terminal systems. Enables scripted workflows via JSON config, concurrent load testing, REST API mode, and a web dashboard.

**Version:** 2.0.0  
**Language:** Go 1.25

## Project Structure

```
go3270Connect.go          # Main entry point — CLI, API, dashboard, workflow runner
connect3270/emulator.go   # Core TN3270 protocol implementation (x3270/s3270 wrapper)
charmui.go                # Terminal UI rendering (lipgloss/pterm)
auth*.go                  # Authentication and authorization — see below
templates/dashboard.gohtml # Web dashboard markup (+ inline icon sprite)
templates/auth/            # Sign-in, setup and administration pages (layout + pages/)
templates/static/          # Embedded dashboard assets (css/, js/, vendor/, images/)
sampleapps/               # Embedded sample 3270 apps for testing
binaries/                 # Pre-compiled x3270 binaries (linux/ and windows/)
docs/                     # MkDocs source (published to 3270connect.3270.io)
dist/                     # Build output — committed to repo by CI
```

## Build & Run

```bash
# Build binaries (dist/3270Connect_linux and dist/3270Connect.exe)
./build.sh

# Run with a workflow
./dist/3270Connect_linux -config workflow.json

# Concurrent load test (10 workers, 60s)
./dist/3270Connect_linux -config workflow.json -concurrent 10 -runtime 60

# API server mode
./dist/3270Connect_linux -api -api-port 8080

# Run embedded sample app for testing
./dist/3270Connect_linux -runApp 1 -runApp-port 3270

# Accounts (only meaningful with AUTH_MODE=local or oidc)
./dist/3270Connect_linux user add root --admin
./dist/3270Connect_linux token add root "ci pipeline"

# Tests
go test -v ./...

# Unit tests only — skips the compatibility suite, which launches emulators
go test -short ./...

# The compatibility suite alone
go test -run TestCompat -v ./connect3270/
```

A workflow step's keys are `Type`, `Coordinates` and `Text`, and coordinates are 1-based; the format and its rules are in `internal/workflow/CLAUDE.md`.

## Authentication and Authorization

Off by default (`AUTH_MODE=none`): one operator, no sign-in, everything open —
and that must stay true, because it is what every existing install relies on.
`AUTH_MODE=local` adds accounts; `AUTH_MODE=oidc` adds an identity provider.
The variable names, roles, group model and token format are deliberately
identical to 3270Web's, and `internal/{authz,authsession,users,apitoken,audit,oidc,reqsec}`
are the same packages — keep them in step rather than letting them drift.

**The copying is one-way now.** This repository is MIT; 3270Web is
AGPL-3.0-or-later. Code may go from here into 3270Web, never the reverse
unless the copyright holder wrote it. Write shared changes here first, then
copy across. See "Shared packages" in `README.md`.

Things that are load-bearing and easy to break:

- **`AUTH_MODE=none` + no `API_TOKEN` leaves the REST API open.** Changing that
  breaks every existing deployment.

The file map and the rest of the load-bearing rules are in [agents/auth.md](agents/auth.md).

## Read X when working in Y

| Working on | Read |
|------------|------|
| `connect3270/`: the terminal session, the compatibility suite | `connect3270/CLAUDE.md` (loads there) |
| A workflow file, `internal/workflow`, a step or a key | `internal/workflow/CLAUDE.md` (loads there) |
| `auth*.go`, `templates/auth/`, the shared auth packages | [agents/auth.md](agents/auth.md) |
| Flags, REST endpoints, CI, x3270 binaries, Docker, the installer, dependencies | [agents/reference.md](agents/reference.md) |

`docs/` is the MkDocs site, so agent guidance lives in `agents/` rather than under it.
