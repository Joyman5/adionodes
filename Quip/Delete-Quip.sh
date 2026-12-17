#!/bin/bash

function printDelimiter { echo "==========================================="; }
function printGreen { echo -e "\e[1m\e[32m${1}\e[0m"; }
function printYellow { echo -e "\e[1m\e[33m${1}\e[0m"; }
function printRed { echo -e "\e[1m\e[31m${1}\e[0m"; }
function logo {
  echo ""
  echo -e "  \e[1m\e[38;5;39mairdrops.io\e[0m  \e[38;5;245m·\e[0m  \e[1mnodes\e[0m"
  echo -e "  \e[38;5;245mGuides and checkers: https://airdrops.io\e[0m"
  echo ""
}

logo
printRed "Removing the Quip node..."

if [ -d "$HOME/quip-node" ]; then
  docker compose --profile cpu -f "$HOME/quip-node/docker-compose.yml" down -v || true
  cd "$HOME"
  rm -rf "$HOME/quip-node"
  echo "quip-node folder removed."
else
  echo "quip-node folder not found, it may already be removed."
fi

# clean up leftover containers and volumes
docker rm -f quip-validator quip-cpu quip-postgres quip-dashboard quip-caddy 2>/dev/null || true
docker volume rm quip-pgdata quip-caddy-data quip-caddy-config 2>/dev/null || true

echo ""
printGreen "✅ Quip node removed"
