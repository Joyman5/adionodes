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

DIR=/opt/flop
logo
cd "$DIR" || { printRed "not installed"; exit 1; }
git fetch --quiet origin
CUR=$(git rev-parse --short HEAD); NEW=$(git rev-parse --short origin/main)
if [ "$CUR" = "$NEW" ]; then printGreen "Already on the latest commit ($CUR)"; exit 0; fi
printYellow "New commits in the community scripts ($CUR -> $NEW):"
git log --oneline HEAD..origin/main
echo ""
echo "These changes were NOT reviewed. Read them first: git -C $DIR diff HEAD origin/main"
read -r -p "Update anyway? [y/N] " a
[ "$a" = "y" ] || { echo "Cancelled"; exit 0; }
systemctl stop flop-spender
git checkout --quiet origin/main
npm install --no-audit --no-fund --silent
systemctl start flop-spender
printGreen "✅ Updated to $NEW and restarted"
