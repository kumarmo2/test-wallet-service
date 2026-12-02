# Production deployment

These steps are for the production Linux host. The Go API runs under your
existing account as a systemd user service. The frontend runs in Docker Compose
under a system-wide systemd unit. Caddy remains the public entry point.

## Build and prepare

Install Make, Go 1.22 or newer, a C compiler, and Docker Engine with the Compose
plugin. Your account must be able to use the same system Docker daemon as the
frontend unit.

From the checkout, run this as your normal account, **not** with `sudo`:

```sh
bash scripts/deploy.sh
```

The script creates missing directories, builds both artifacts, applies the
idempotent SQLite setup, and installs the Go binary in `~/.local/bin`. Existing
balances stay in `~/.local/state/wallet/wallet.sqlite3`. The script doesn't
install service units or restart anything.

## Install and start the units (first deployment)

Keep the installed frontend Compose file root-owned: the system-wide unit
uses that copy to start the container.

```sh
mkdir -p ~/.config/systemd/user
install -m 0644 deploy/wallet-backend.service ~/.config/systemd/user/
sudo loginctl enable-linger "$(id -un)"
systemctl --user daemon-reload
systemctl --user enable --now wallet-backend.service

sudo install -d -m 0755 /etc/wallet
sudo install -m 0644 deploy/compose.yaml /etc/wallet/compose.yaml
sudo install -m 0644 deploy/wallet-frontend.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now wallet-frontend.service
```

## Configure Caddy

With Caddy on the same host, route `/api` and `/api/*` to Go without stripping
the prefix. Send everything else to Nginx. Replace the example hostname:

```caddyfile
wallet.example.com {
	@wallet_api path /api /api/*
	handle @wallet_api {
		reverse_proxy 127.0.0.1:18080
	}
	handle {
		reverse_proxy 127.0.0.1:9999
	}
}
```

The app has no authentication; restrict access at Caddy if the demo should not
be public.

## Update a deployment

Run `bash scripts/deploy.sh` again. After it succeeds, restart both units:

```sh
systemctl --user restart wallet-backend.service
sudo systemctl restart wallet-frontend.service
```

If the unit files or runtime Compose file changed, reinstall the changed files
before restarting and reload the affected systemd manager if a unit changed.

To verify locally on the production host:

```sh
curl -fsS http://127.0.0.1:18080/api/accounts
curl -fsS http://127.0.0.1:9999/ >/dev/null
```

Then open the Caddy hostname to verify the app through HTTPS.

## Optional: run the frontend container manually

Use this only **instead of** the frontend systemd unit and Compose service;
both would bind the same host port. From the repository root:

```sh
docker build -t wallet-frontend ./frontend
docker run -d --name wallet-frontend --restart unless-stopped \
  -p 127.0.0.1:9999:9999 wallet-frontend
```
