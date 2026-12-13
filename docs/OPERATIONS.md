# Operations

## Authentication

Set application credentials in the shell or `.env`:

```bash
HTTP_SERVER_BASIC_AUTH_USERNAME=admin
HTTP_SERVER_BASIC_AUTH_PASSWORD=replace-with-a-long-secret
HTTP_SERVER_AUDIT_LOG_ENABLED=true
HTTP_SERVER_RATE_LIMIT_REQUESTS=300
HTTP_SERVER_RATE_LIMIT_WINDOW_SECONDS=60
```

Do not commit `.env`. The `/api/health` health endpoint remains unauthenticated
for Docker health checks. Both username and password must be set together.
Basic authentication must only be used over HTTPS or an SSH tunnel. The rate
limit is per direct peer; behind Caddy, requests share the proxy's limit.
When authentication is enabled, browser requests with an `Origin` header
must use the same host as the application, including its port. Requests without
an `Origin` header are allowed for non-browser clients; this host check is not
a complete CSRF protection mechanism. Do not expose the service to untrusted
users without additional access controls.
Audit logs include request paths and IP addresses; protect and rotate them.

## HTTPS reverse proxy

For a public DNS name, configure Caddy:

```bash
BITMAGNET_DOMAIN=bitmagnet.example.com
GRAFANA_ADMIN_PASSWORD=replace-with-a-long-secret
```

Start the app and proxy:

```bash
sudo docker compose -f docker-compose.prod.yml -f docker-compose.caddy.yml up -d --build
sudo docker compose -f docker-compose.prod.yml -f docker-compose.caddy.yml ps
```

The reverse proxy opens ports 80 and 443 and obtains a certificate automatically.
Keep DNS pointed at the server before starting Caddy.

## Backups

Create a PostgreSQL backup:

```bash
sudo ./scripts/backup-postgres.sh
```

Restore a backup:

```bash
sudo ./scripts/restore-postgres.sh ./data/backups/postgres/bitmagnet-TIME.sql.gz
```

Backups use the PostgreSQL `custom` format wrapped in gzip and are not deleted
automatically. Store copies off-host and test restores regularly. Stop the
Bitmagnet application before restoring; leave PostgreSQL running. Restore
validates the archive, prompts for `RESTORE`, and replaces database objects in
one transaction.

## Monitoring

Start Prometheus and Grafana:

```bash
mkdir -p data/monitoring-secrets
chmod 700 data/monitoring-secrets
# Create username and password files here, without trailing newlines; their
# contents must match the HTTP_SERVER_BASIC_AUTH_* values in .env.
sudo chown 65534:65534 data/monitoring-secrets/username data/monitoring-secrets/password
sudo chmod 600 data/monitoring-secrets/username data/monitoring-secrets/password
```

Set `PROMETHEUS_USERNAME_FILE=./data/monitoring-secrets/username` and
`PROMETHEUS_PASSWORD_FILE=./data/monitoring-secrets/password` in `.env`, as
well as a `GRAFANA_ADMIN_PASSWORD`. Then start the monitoring overlay:

```bash
sudo docker compose -f docker-compose.prod.yml -f docker-compose.monitoring.yml up -d
```

The app exposes `/metrics`, Prometheus listens on `127.0.0.1:9090`, and Grafana
listens on `127.0.0.1:3000`. Grafana anonymous access is disabled. Prometheus
must use the same credentials as the application. Access both via SSH tunnels.
The exporter uses `POSTGRES_PASSWORD` (default `postgres`); changing this
variable does not change the password of an existing PostgreSQL data directory.

## Safe updates

Use the deployment wrapper:

```bash
./scripts/deploy.sh feat/geolite2-updates
```

It fetches and fast-forwards the named branch, rebuilds the image, recreates
the containers, and preserves database and GeoIP volumes.

## Maintenance

Review Docker logs and rotation:

```bash
sudo docker compose -f docker-compose.prod.yml logs --tail=200 bitmagnet
sudo docker system df
```

The maintenance script runs `VACUUM (ANALYZE)` without deleting torrents:

```bash
docker exec -i bitmagnet-postgres psql -U postgres -d bitmagnet \
  < scripts/cleanup-postgres.sql
```

To schedule cleanup in Docker:

```bash
sudo docker compose -f docker-compose.prod.yml -f docker-compose.maintenance.yml up -d
```

Set `CLEANUP_INTERVAL_SECONDS` to control the interval. Automatic record
deletion is not configured.

## Alerts

Send an alert to Discord or Telegram:

```bash
DISCORD_WEBHOOK_URL='https://discord.com/api/webhooks/...' \
  ./scripts/send-alert.sh "bitmagnet needs attention"
```

Telegram requires `TELEGRAM_BOT_TOKEN` and `TELEGRAM_CHAT_ID`. Email support uses
the host `sendmail` command and `SMTP_TO` / `SMTP_FROM`. These commands send
manual alerts; automatic alert triggering is not implemented.

## Migration rollback

Before upgrading, create a backup. To restore that backup after a failed
migration:

```bash
sudo ./scripts/rollback-migration.sh ./data/backups/postgres/bitmagnet-TIME.sql.gz
```
