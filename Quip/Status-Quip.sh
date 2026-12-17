#!/bin/bash
echo "=== Quip node status ==="
if [ -f "$HOME/quip-node/docker-compose.yml" ]; then
  docker compose --profile cpu -f "$HOME/quip-node/docker-compose.yml" ps
else
  echo "✗ Quip is not installed (no $HOME/quip-node)"
fi
