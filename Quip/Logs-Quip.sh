#!/bin/bash
echo "=== Quip node logs (Ctrl+C to stop) ==="
docker compose --profile cpu -f "$HOME/quip-node/docker-compose.yml" logs -f -n 100
