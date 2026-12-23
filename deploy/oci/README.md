# Deploying Qel (`qel-server` + Hindsight + Postgres) to Oracle OCI

## 1. Recommended OCI Instance
- **Shape:** `VM.Standard.A1.Flex` (Always Free ARM64 Ampere — e.g., 2–4 OCPUs, 12–24 GB RAM).
- **OS:** Ubuntu 24.04 Minimal (aarch64).
- **Ingress Rules (OCI VCN Security List):**
  - Allow TCP `22` (SSH — ideally restrict to your IP or Tailscale).
  - Allow TCP `80` and `443` (HTTPS via Caddy for `qel-server`).
  - **NEVER open `8888`, `9999`, or `5432` to the public internet.** `docker-compose.yml` binds Hindsight strictly to `127.0.0.1`.

## 2. Server Bootstrap (Over SSH)
```bash
# Install Docker + Compose plugin + Caddy
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
sudo apt-get update && sudo apt-get install -y caddy

# Clone repo & configure .env
git clone <your-qel-repo-url> ~/qel
cd ~/qel
cp .env.example .env
nano .env   # Fill POSTGRES_PASSWORD, QEL_API_KEY, LLM_API_KEY, GROQ_API_KEY, and R2 S3_* keys

# Build and start the full stack
docker compose up -d --build
docker compose ps
curl -s http://127.0.0.1:8080/health | jq .
```

## 3. Reverse Proxy with Automatic TLS (Caddy)
Copy `deploy/oci/Caddyfile` to `/etc/caddy/Caddyfile`, replace `api.qel.yourdomain.com` with your domain, then:
```bash
sudo systemctl reload caddy
```

## 4. Connecting Claude Code / External Agents via Hindsight MCP (Private)
Install Tailscale on your OCI VM and laptop, or use an SSH tunnel:
```bash
ssh -N -L 8888:127.0.0.1:8888 ubuntu@<OCI_IP>
```
Then add the MCP endpoint to your agent:
```
http://127.0.0.1:8888/mcp/qel/
```

## 5. Moving Vault Storage from Cloudflare R2 → Oracle OCI Object Storage Later
Because `internal/platform/storage` uses standard S3 APIs, switching to Oracle OCI Object Storage requires **zero code changes**:
1. Create a bucket in OCI Object Storage + generate an OCI Customer Secret Key (S3 Compatibility API).
2. Copy the existing objects across, then update these env vars in `.env`:
   ```env
   S3_ENDPOINT=https://<OCI_NAMESPACE>.compat.objectstorage.<OCI_REGION>.oraclecloud.com
   S3_REGION=<OCI_REGION>
   S3_BUCKET=<YOUR_OCI_BUCKET>
   S3_ACCESS_KEY_ID=<OCI_CUSTOMER_ACCESS_KEY>
   S3_SECRET_ACCESS_KEY=<OCI_CUSTOMER_SECRET_KEY>
   ```
3. Restart: `docker compose up -d qel-server`.

## 6. Backups and Restore
`qel-server` dumps the `qel` and `hindsight` databases into the vault bucket every 24h (`BACKUP_INTERVAL`), starting 2 minutes after boot. Look for `backup_uploaded` in `docker logs qel-server`.

To restore, download the `.dump` you want from `backups/` in the bucket, then:
```bash
docker compose stop qel-server hindsight
docker compose exec -T postgres pg_restore -U qel -d qel --clean --if-exists --no-owner < qel.dump
docker compose exec -T postgres pg_restore -U qel -d hindsight --clean --if-exists --no-owner < hindsight.dump
docker compose up -d
```

## 7. R2 Token
The S3 keys need **Object Read & Write** on the vault bucket. Check with `curl -s http://127.0.0.1:8080/health`: `storage_ok` must be `true`.
