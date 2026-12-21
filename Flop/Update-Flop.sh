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
ENV_FILE=/etc/flop/flop.env
logo
[ -f "$ENV_FILE" ] || { printRed "not installed"; exit 1; }
set -a; . "$ENV_FILE"; set +a

printGreen "Official CLI"
LATEST=$(npm view @flop-labs/cli version 2>/dev/null)
echo "  installed $FLOP_CLI_VERSION, latest $LATEST"
if [ -n "$LATEST" ] && [ "$LATEST" != "$FLOP_CLI_VERSION" ]; then
  read -r -p "Switch to @flop-labs/cli@$LATEST? [y/N] " a
  if [ "$a" = "y" ]; then
    sed -i "s/@flop-labs\/cli@$FLOP_CLI_VERSION/@flop-labs\/cli@$LATEST/; s/^FLOP_CLI_VERSION=.*/FLOP_CLI_VERSION='$LATEST'/" "$ENV_FILE"
    npx --yes --package "@flop-labs/cli@$LATEST" flop --version
    printGreen "  CLI switched to $LATEST"
  fi
fi

printGreen "Community spender"
cd "$DIR"
git fetch --quiet origin
CUR=$(git rev-parse --short HEAD); NEW=$(git rev-parse --short origin/main)
if [ "$CUR" = "$NEW" ]; then
  echo "  already on the latest commit ($CUR)"
else
  printYellow "  new commits ($CUR -> $NEW), NOT reviewed:"
  git log --oneline HEAD..origin/main
  echo "  read them first: git -C $DIR diff HEAD origin/main"
  read -r -p "Update the spender anyway? [y/N] " a
  if [ "$a" = "y" ]; then
    git checkout --quiet -- spender.sh
    git checkout --quiet origin/main
    npm install --no-audit --no-fund --silent
    sed -i 's/--via force/--via auto/' spender.sh
    printGreen "  spender updated to $NEW"
  fi
fi
systemctl restart flop-spender
printGreen "✅ Restarted"
