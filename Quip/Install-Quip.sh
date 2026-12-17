#!/bin/bash
set -e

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
printDelimiter
printGreen "Installing Quip Network node"
printDelimiter

sudo apt-get update && sudo apt-get upgrade -y
if ! command -v docker >/dev/null 2>&1; then
  curl -fsSL https://get.docker.com | bash
fi
sudo systemctl enable docker && sudo systemctl start docker
sudo apt-get install -y docker-compose-plugin git openssl

sudo ufw allow 20049/udp || true
sudo ufw allow 20049/tcp || true
sudo ufw allow 20050/tcp || true

cd "$HOME"
if [ ! -d "$HOME/quip-node" ]; then
  git clone https://gitlab.com/quip.network/nodes.quip.network.git quip-node
fi
cd quip-node

NODENAME="${1:-$(hostname)-cpu-node}"
SECRET=$(openssl rand -hex 32)

cp data/config.cpu.toml data/config.toml
sed -i "s/CHANGE_ME/$SECRET/" data/config.toml
sed -i "s/my-cpu-node/$NODENAME/" data/config.toml
cp env.example .env

docker compose --profile cpu -f "$HOME/quip-node/docker-compose.yml" up -d

if [ -f cron.sh ]; then
  chmod +x cron.sh
  ./cron.sh --install || echo "cron skipped"
fi

echo ""
printDelimiter
printGreen "Quip node is installed and running"
echo "Node name: $NODENAME"
printYellow "SAVE YOUR SECRET:"
echo "$SECRET"
printDelimiter
docker compose --profile cpu -f "$HOME/quip-node/docker-compose.yml" ps
