# Production frontend

From the repository root, build the React app into an Nginx image and publish
port 9999 on the host loopback interface:

```sh
docker build -t wallet-frontend ./frontend
docker run -d --name wallet-frontend --restart unless-stopped \
  -p 127.0.0.1:9999:9999 wallet-frontend
```

Nginx serves only the built frontend. If Caddy and the Go service run on the
same host, use this Caddy site block (replace the hostname):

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

Open the Caddy hostname to use the app. Caddy forwards `/api` requests to Go
without stripping the prefix.
