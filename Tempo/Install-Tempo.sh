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

function install() {
  clear
  logo
  printDelimiter
  printGreen "Installing Tempo node (RPC)"
  printDelimiter

  echo ""
  printGreen "[1/5] Updating the system and installing dependencies"
  sudo apt-get update && sudo apt-get upgrade -y
  sudo apt-get install -y curl wget jq lz4 make nano htop nvme-cli unzip

  echo ""
  printGreen "[2/5] Installing Docker"
  if ! command -v docker >/dev/null 2>&1; then
    curl -fsSL https://get.docker.com | sh
  else
    echo "Docker is already installed: $(docker --version)"
  fi

  echo ""
  printGreen "[3/5] Opening ports (30303, 8545, 8000, 9000)"
  for rule in 30303/tcp 30303/udp 8545/tcp 8000/tcp 9000/tcp; do
    sudo ufw allow "$rule" >/dev/null 2>&1
  done
  sudo iptables -I INPUT -p tcp --dport 30303 -j ACCEPT 2>/dev/null
  sudo iptables -I INPUT -p udp --dport 30303 -j ACCEPT 2>/dev/null
  sudo iptables -I INPUT -p tcp --dport 8545 -j ACCEPT 2>/dev/null
  sudo iptables -I INPUT -p tcp --dport 8000 -j ACCEPT 2>/dev/null
  sudo iptables -I INPUT -p tcp --dport 9000 -j ACCEPT 2>/dev/null
  sudo sh -c "iptables-save > /etc/iptables/rules.v4" 2>/dev/null || true

  echo ""
  printGreen "[4/5] Pulling the Tempo image and the snapshot"
  docker pull ghcr.io/tempoxyz/tempo:latest
  printYellow "Downloading the snapshot, this can take a while..."
  docker run -d \
    -v cache:/root/.cache/reth \
    -v local:/root/.local/share/reth \
    --name tempo-snap \
    ghcr.io/tempoxyz/tempo:latest download
  docker wait tempo-snap
  docker rm tempo-snap

  echo ""
  printGreen "[5/5] Writing docker-compose.yml and starting the node"
  cat > /root/docker-compose.yml << 'YAML'
version: "3.8"
services:
  tempo-node:
    image: ghcr.io/tempoxyz/tempo:latest
    container_name: tempo-node
    restart: always
    command: node --chain moderato --follow --port 30303 --discovery.addr 0.0.0.0 --discovery.port 30303 --http --http.addr 0.0.0.0 --http.port 8545 --http.api eth,net,web3,txpool,trace --metrics 9000
    ports:
      - "30303:30303"
      - "8545:8545"
    volumes:
      - cache:/root/.cache/reth
      - local:/root/.local/share/reth
volumes:
  cache:
  local:
YAML

  cd /root && docker compose up -d
  sleep 3

  echo ""
  if docker ps --format '{{.Names}}' | grep -q "tempo-node"; then
    printGreen "✅ Tempo node is installed and running"
  else
    printRed "❌ The node did not start. Check the logs:"
    echo "docker logs -f tempo-node"
  fi

  printDelimiter
  printGreen "Useful commands:"
  echo "Logs:    docker logs -f tempo-node"
  echo "Status:  docker ps"
  echo "Restart: cd /root && docker compose restart"
  echo "Stop:    cd /root && docker compose down"
  printDelimiter
}

install
