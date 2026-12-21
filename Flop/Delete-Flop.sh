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
systemctl disable --now flop-spender.service flop-claim.timer 2>/dev/null
rm -f /etc/systemd/system/flop-spender.service /etc/systemd/system/flop-claim.service /etc/systemd/system/flop-claim.timer
systemctl daemon-reload
rm -rf /usr/local/lib/adionodes/flop
rm -f /etc/flop/flop.env && rmdir /etc/flop 2>/dev/null
if [ -f "$DIR/wallet.json" ]; then
  mv "$DIR/wallet.json" /root/flop-wallet-backup.json && chmod 600 /root/flop-wallet-backup.json
  printYellow "wallet.json kept at /root/flop-wallet-backup.json"
fi
rm -rf "$DIR"
printGreen "✅ FLOP agent removed. Escrow still stuck in channels stays on-chain: reclaim it before deleting next time."
