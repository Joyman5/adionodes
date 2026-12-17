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

function delete() {
  echo ""
  printRed "Stopping and removing the Tempo node..."
  cd /root && docker compose down 2>/dev/null || true
  docker rm -f tempo-node 2>/dev/null || true
  docker rmi ghcr.io/tempoxyz/tempo:latest 2>/dev/null || true
  docker volume rm root_cache root_local cache local 2>/dev/null || true
  rm -f /root/docker-compose.yml 2>/dev/null || true
  for rule in 30303/tcp 30303/udp 8545/tcp 8000/tcp 9000/tcp; do
    sudo ufw delete allow "$rule" >/dev/null 2>&1
  done
}

logo
delete
printGreen "✅ Tempo node removed"
