#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SSH_HOST="${QEL_SSH_HOST:-folabuilds}"
REMOTE_DIR="/opt/qel"
ENV_FILE="${ROOT_DIR}/.env.prod"
ENV_ONLY="${1:-}"

if [[ ! -f "${ENV_FILE}" ]]; then
  echo "Error: ${ENV_FILE} not found." >&2
  exit 1
fi

if [[ "${ENV_ONLY}" != "--env-only" ]]; then
  echo "==> Syncing Qel Go backend and Docker files to ${SSH_HOST}:${REMOTE_DIR}..."
  COPYFILE_DISABLE=1 tar czf - -C "${ROOT_DIR}" apps/server docker docker-compose.yml .env.example deploy \
    | ssh -o BatchMode=yes "${SSH_HOST}" "mkdir -p ${REMOTE_DIR} && tar xzf - -C ${REMOTE_DIR}"
fi

echo "==> Uploading .env.prod -> ${SSH_HOST}:${REMOTE_DIR}/.env (chmod 600)..."
scp -q "${ENV_FILE}" "${SSH_HOST}:${REMOTE_DIR}/.env"
ssh -o BatchMode=yes "${SSH_HOST}" "chmod 600 ${REMOTE_DIR}/.env"

if [[ "${ENV_ONLY}" == "--env-only" ]]; then
  echo "==> Restarting containers with updated .env..."
  ssh -o BatchMode=yes "${SSH_HOST}" "cd ${REMOTE_DIR} && docker compose up -d"
else
  echo "==> Building and starting containers..."
  ssh -o BatchMode=yes "${SSH_HOST}" "cd ${REMOTE_DIR} && docker compose up -d --build"
fi

echo "==> Waiting for services..."
sleep 6
ssh -o BatchMode=yes "${SSH_HOST}" "cd ${REMOTE_DIR} && docker compose ps && echo '' && curl -sS http://127.0.0.1:8080/health && echo ''"
