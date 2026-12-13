# Authentication and authorization

Read with the root `CLAUDE.md`, which keeps the universal rules (`AUTH_MODE=none` stays open, and the one-way copying to 3270Web).

| File | Holds |
|------|-------|
| `auth.go` | `authState`, the request gate, principals, run ownership, the sweep |
| `authlogin.go` | Sign in, sign out, change password, `whoami` |
| `authsetup.go` | First-run setup and its one-time code |
| `authsso.go` | OIDC sign-in |
| `authtokens.go` | Bearer tokens, scopes, the gin middleware for `-api` |
| `authadmin.go` | The `/admin` pages and their JSON endpoints |
| `authcli.go` | `3270Connect user …` and `3270Connect token …` |
| `authlimit.go` | Failed-sign-in throttling |
| `authpages.go` | Page templates; one parsed set per page, and their CSP |

Things that are load-bearing and easy to break:

- **The gate wraps the whole mux** (`http.Serve(listener, auth.Gate(...))`), so
  a route registered later cannot forget to opt in. `/admin` is gated by
  prefix for the same reason. Do not move either to per-route middleware.
- **State lives under `os.UserConfigDir()/3270Connect`** — `/data` in the image,
  via `XDG_CONFIG_HOME`. `users.json`, `api-tokens.json`, `audit.log`.
- **CSRF uses `Sec-Fetch-Site` first**, then `Origin`/`Referer`, and allows a
  request carrying none of the three. That last part is not an oversight: curl,
  CI and the installer's checks call these endpoints and send no browser
  headers.
- A run's owner lives in memory (`runOwners`), keyed by pid, and unowned means
  admin-only rather than anybody's.

