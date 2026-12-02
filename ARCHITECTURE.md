# Production architecture

```mermaid
flowchart TD
    Browser["Browser"]
    Caddy["Caddy · public HTTPS"]
    Nginx["Nginx container · 127.0.0.1:9999"]
    Go["Go wallet API · 127.0.0.1:18080"]
    SQLite[("SQLite · wallet.sqlite3")]

    Browser -->|Same-origin page and API requests| Caddy
    Caddy -->|Page and static assets| Nginx
    Caddy -->|/api and /api/* · prefix preserved| Go
    Go -->|Reads and writes| SQLite
```

1. The user opens the wallet's HTTPS URL. Caddy forwards the page and asset requests to Nginx, which serves the built React app. React runs in the browser, not in Nginx.
2. When the user creates an account, deposits, transfers, or checks a balance, React calls a relative `/api/…` URL on the same origin. Caddy routes that request directly to Go without stripping `/api`. Nginx is not in the API request path, and no CORS configuration is needed.
3. The Go service reads and writes `wallet.sqlite3` in the configured database directory on the host. The database is a persistent file, not a separate server or part of the frontend container. API responses return through Caddy to the browser.

See [production deployment](deployment.md) for the build script, systemd units, and Docker Compose setup.
