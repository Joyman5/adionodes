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
  docker stop arx-node 2>/dev/null || true
  docker rm arx-node 2>/dev/null || true
  rm -rf "$HOME/arcium-node-setup"
  rm -rf "$HOME/.arcium"
  sed -i '/NODE_OFFSET/d' $HOME/.bash_profile
  sed -i '/NODE_IP/d' $HOME/.bash_profile
  sed -i '/RPC_URL/d' $HOME/.bash_profile
}

logo
delete
printGreen "✅ Arcium node removed"
