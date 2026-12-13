# Reference

Linked from the root `CLAUDE.md`; read the section you need.

## Key Flags

| Flag | Description |
|------|-------------|
| `-config` | Workflow JSON file (default: workflow.json) |
| `-injectionConfig` | Dynamic field injection JSON |
| `-token` | RSA token substitution |
| `-codePage` | Host EBCDIC code page / charset (e.g. `cp037`, `cp278`/`finnish`); overrides workflow `CodePage`, passed to s3270 `-codepage` |
| `-model` | Device type to negotiate: `2`/`3`/`4`/`5` or `3278-4`/`3279-4`. Default `3279-2` (24x80). Overrides workflow `Model` |
| `-oversize` | Screen larger than the model defines, `<cols>x<rows>` (e.g. `132x50`). Overrides workflow `Oversize` |
| `-luName` | Logical unit to request at connect time. Overrides workflow `LUName` |
| `-tls` / `-tlsSkipVerify` | Connect over TLS (the `L:` host prefix); skip certificate validation. Override workflow `TLS` / `TLSSkipVerify` |
| `-concurrent` | Number of parallel workflows (default: 1) |
| `-runtime` | Max run duration in seconds |
| `-api` / `-api-port` | REST API mode |
| `-api-bind` | Interface for the API listener (default `localhost`; env `API_BIND`) |
| `-dashboard` / `-dashboardPort` | Web dashboard |
| `-dashboardBind` | Interface for the dashboard listener (default `localhost`, `all` for every interface; env `DASHBOARD_BIND`). The container image sets it to `0.0.0.0` |
| `-headless` | Drive the session with s3270 rather than opening an x3270 window. It does **not** silence the terminal UI — the header, live stats and run report still print, which is what CI logs capture. Without it a run needs an X display, so this is the flag for any headless box |
| `-verbose` | Verbose logging |
| `-workflowTimeout` | Per-workflow hard timeout (seconds) |
| `-gracePeriod` | Seconds to wait for in-flight workflows after runtime ends (default: 30; overrides workflow `GracePeriod`) |
| `-autoShutdown` | Seconds for the auto-shutdown countdown prompt when grace period elapses (default: 10; overrides workflow `AutoShutdownTimeout`) |

## REST API Endpoints

- `POST /api/execute` — Execute a workflow (the `-api` listener)
- `GET /dashboard` — Web dashboard
- `GET /dashboard/data` — Live metrics JSON
- `POST /start-process` / `POST /kill` — Process lifecycle
- `POST /test-connection` — Connectivity test
- `GET /healthz` — Liveness; reachable without a credential in every mode
- `/login`, `/logout`, `/setup`, `/account/password`, `/whoami`, `/auth/sso*` — Sign-in
- `/admin`, `/admin/{users,groups,tokens,runs,audit}` and `/admin/api/*` — Administration (admin role)

## CI/CD

GitHub Actions (`.github/workflows/go.yml`):
- Builds Windows + Linux binaries on every push to `main`
- Runs `go test`
- Auto-commits built binaries to `dist/`
- Deploys MkDocs docs to GitHub Pages

## x3270 Binaries (Makefile)

The embedded x3270 binaries are built separately:
```bash
make linux    # Build s3270/x3270if for Linux
make windows  # Cross-compile for Windows
make all      # Both platforms
```
Pre-built binaries are checked into `binaries/`.

## Docker

`Dockerfile` is the Linux image: linux/amd64 only (the embedded s3270 is an
x86-64 binary), glibc runtime for it to link against, non-root uid 10001, state
in `/data` via `XDG_CONFIG_HOME`, `CMD ["-dashboard"]` so it serves the console
unless given other flags. Published to `ghcr.io/3270io/3270connect` by CI.

```bash
docker build -f Dockerfile -t 3270connect .         # Linux
docker build -f Dockerfile.windows -t 3270connect . # Windows (on a Windows host)

docker compose up -d                                # the console alone
docker compose -f docker-compose.lab.yml up -d      # + a terminal and a 3270 host
```

`docker-compose.lab.yml` runs 3270Web's sample applications as a TN3270 host
(`3270Web sampleapp`), the browser terminal and this console together;
`lab/workflow-sampleapp.json` is aimed at it. The mirror of that file lives in
the 3270Web repository.

## Installer

`docs/install.sh` publishes to <https://3270connect.3270.io/install.sh>. Four
methods — binary, docker, compose, lab. `install_test.go` runs it against
`testdata/fake-docker.sh`, a Docker stand-in, and checks the generated stacks
and the re-run carry-forward (a second run must update the install that is
already here, against the data folder it already uses).

## Dependencies

Key Go modules:
- `github.com/gin-gonic/gin` — REST API
- `github.com/racingmars/go3270` — TN3270 protocol
- `github.com/charmbracelet/lipgloss` — Terminal styling
- `github.com/pterm/pterm` — Terminal UI
- `github.com/jchv/go-webview2` — Windows WebView2 UI
- `github.com/shirou/gopsutil` — System metrics
