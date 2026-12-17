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

function update() {
  echo ""
  printYellow "Current version:"
  docker exec tempo-node tempo --version 2>/dev/null || echo "Could not detect"

  echo ""
  printGreen "Pulling the new Tempo image..."
  docker pull ghcr.io/tempoxyz/tempo:latest

  echo ""
  printGreen "Restarting the node..."
  cd /root && docker compose down && docker compose up -d
  sleep 3

  echo ""
  printGreen "New version:"
  docker exec tempo-node tempo --version 2>/dev/null || echo "Could not detect"

  echo ""
  if docker ps --format '{{.Names}}' | grep -q "tempo-node"; then
    printGreen "✅ Tempo node updated and restarted"
  else
    printYellow "⚠️ Check the logs: docker logs -f tempo-node"
  fi
}

logo
update
