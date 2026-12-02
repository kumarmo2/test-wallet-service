#!/usr/bin/env bash
set -euo pipefail

if (( EUID == 0 )); then
    printf 'Run this script as the account that will run the backend, not as root.\n' >&2
    exit 1
fi

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
bin_dir="$HOME/.local/bin"
db_dir="$HOME/.local/state/wallet"

for tool in make go docker; do
    if ! command -v "$tool" >/dev/null 2>&1; then
        printf 'Missing required command: %s\n' "$tool" >&2
        exit 1
    fi
done
docker compose version >/dev/null
docker info >/dev/null

mkdir -p -- "$bin_dir"
mkdir -p -m 700 -- "$db_dir"

staging_dir="$(mktemp -d "$bin_dir/.wallet-deploy.XXXXXX")"
trap 'rm -rf -- "$staging_dir"' EXIT

printf 'Building Go backend…\n'
make -C "$repo_root" build WALLET_BIN="$staging_dir/wallet"

printf 'Building frontend image…\n'
docker compose -f "$repo_root/deploy/compose.yaml" \
    -f "$repo_root/deploy/compose.build.yaml" build frontend

printf 'Applying SQLite setup…\n'
"$staging_dir/wallet" --db-dir "$db_dir" --db-migrate

# The staged and installed paths are on the same filesystem.
mv -fT -- "$staging_dir/wallet" "$bin_dir/wallet"
printf 'Installed %s and built wallet-frontend:local. No services were restarted.\n' "$bin_dir/wallet"
