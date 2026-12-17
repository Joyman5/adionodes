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
  sudo apt-get update && sudo apt-get install -y curl wget git jq openssl build-essential pkg-config libssl-dev

  printDelimiter
  printGreen "Arcium testnet settings"
  printDelimiter

  read -p "Enter a unique Node Offset: " NODE_OFFSET
  echo 'export NODE_OFFSET='$NODE_OFFSET >> $HOME/.bash_profile

  DEFAULT_IP=$(curl -s -4 https://ifconfig.me)
  read -p "Enter your IP address (default $DEFAULT_IP): " NODE_IP
  NODE_IP=${NODE_IP:-$DEFAULT_IP}
  echo 'export NODE_IP='$NODE_IP >> $HOME/.bash_profile

  read -p "Enter an RPC URL (for example from Helius): " RPC_URL
  RPC_URL=${RPC_URL:-https://api.devnet.solana.com}
  echo 'export RPC_URL='$RPC_URL >> $HOME/.bash_profile

  source $HOME/.bash_profile

  printDelimiter
  echo -e "Node Offset: \e[1m\e[32m$NODE_OFFSET\e[0m"
  echo -e "IP address:  \e[1m\e[32m$NODE_IP\e[0m"
  echo -e "RPC URL:     \e[1m\e[32m$RPC_URL\e[0m"
  printDelimiter

  printGreen "1. Installing Rust, Solana CLI and Docker..."
  curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y
  source $HOME/.cargo/env
  sh -c "$(curl -sSfL https://release.anza.xyz/stable/install)"
  export PATH="$HOME/.local/share/solana/install/active_release/bin:$PATH"
  if ! command -v docker >/dev/null 2>&1; then
    sudo apt-get install -y docker.io
  fi
  sudo systemctl start docker && sudo systemctl enable docker
  sleep 1

  printGreen "2. Installing Arcium tooling..."
  mkdir -p $HOME/arcium-node-setup && cd $HOME/arcium-node-setup
  curl --proto '=https' --tlsv1.2 -sSfL https://install.arcium.com/ | bash
  export PATH="$HOME/.arcium/bin:$PATH"
  source ~/.bashrc
  sleep 1

  printGreen "3. Generating keys (node, callback, identity, BLS)..."
  solana-keygen new --outfile node-keypair.json --no-bip39-passphrase
  solana-keygen new --outfile callback-kp.json --no-bip39-passphrase
  openssl genpkey -algorithm Ed25519 -out identity.pem
  arcium gen-bls-key bls-keypair.json
  sleep 1

  printGreen "4. Requesting devnet SOL..."
  solana config set --url "$RPC_URL"
  solana airdrop 2 "$(solana address --keypair node-keypair.json)" -u devnet
  solana airdrop 2 "$(solana address --keypair callback-kp.json)" -u devnet
  sleep 2

  printGreen "5. Initialising node accounts on-chain..."
  arcium init-arx-accs \
    --keypair-path node-keypair.json \
    --callback-keypair-path callback-kp.json \
    --peer-keypair-path identity.pem \
    --bls-keypair-path bls-keypair.json \
    --node-offset "$NODE_OFFSET" \
    --ip-address "$NODE_IP" \
    --rpc-url "$RPC_URL"

  printGreen "6. Writing node-config.toml..."
  cat <<TOML > node-config.toml
[node]
offset = $NODE_OFFSET
hardware_claim = 0
starting_epoch = 0
ending_epoch = 9223372036854775807

[network]
address = "0.0.0.0"

[solana]
endpoint_rpc = "$RPC_URL"
endpoint_wss = "${RPC_URL/http/ws}"
cluster = "Devnet"
commitment.commitment = "confirmed"
TOML

  printGreen "7. Starting the node in Docker..."
  mkdir -p arx-node-logs
  docker run -d \
    --name arx-node \
    --restart unless-stopped \
    -e NODE_IDENTITY_FILE=/usr/arx-node/node-keys/node_identity.pem \
    -e NODE_KEYPAIR_FILE=/usr/arx-node/node-keys/node_keypair.json \
    -e CALLBACK_AUTHORITY_KEYPAIR_FILE=/usr/arx-node/node-keys/callback_authority_keypair.json \
    -e BLS_PRIVATE_KEY_FILE=/usr/arx-node/node-keys/bls_keypair.json \
    -v "$(pwd)/node-config.toml:/usr/arx-node/arx/node_config.toml" \
    -v "$(pwd)/node-keypair.json:/usr/arx-node/node-keys/node_keypair.json:ro" \
    -v "$(pwd)/callback-kp.json:/usr/arx-node/node-keys/callback_authority_keypair.json:ro" \
    -v "$(pwd)/identity.pem:/usr/arx-node/node-keys/node_identity.pem:ro" \
    -v "$(pwd)/bls-keypair.json:/usr/arx-node/node-keys/bls_keypair.json:ro" \
    -v "$(pwd)/arx-node-logs:/usr/arx-node/logs" \
    -p 8001:8001 \
    -p 8002:8002 \
    arcium/arx-node

  printDelimiter
  printGreen "Installation finished"
  echo "Check status: arcium arx-info $NODE_OFFSET --rpc-url $RPC_URL"
  echo "Logs:         docker logs -f arx-node"
  printYellow "Back up the key files in $HOME/arcium-node-setup"
  printDelimiter
}

install
