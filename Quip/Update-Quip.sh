#!/bin/bash
set -e
cd "$HOME/quip-node" && git pull || true
docker compose --profile cpu -f "$HOME/quip-node/docker-compose.yml" pull
docker compose --profile cpu -f "$HOME/quip-node/docker-compose.yml" up -d
echo "✅ Quip node updated"
