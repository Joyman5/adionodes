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

# Community scripts by 0andadream, pinned to the commit reviewed for adionodes.
# Update-Flop.sh moves to a newer commit only after you confirm.
REPO_URL="https://github.com/0andadream/flop-testnet-faucet-guide"
PINNED="75666576ed5aa2860c887c6bb577ad796f9a4124"
DIR=/opt/flop
ENV_FILE=/etc/flop/flop.env

set -e
logo
printDelimiter
printGreen "Installing FLOP testnet agent (faucet + voucher farming)"
printDelimiter
echo "Use a SEPARATE testnet wallet: its password will be stored on this server."
echo ""

printGreen "[1/6] System packages and Node.js 22"
apt-get update
apt-get install -y curl git jq python3 ca-certificates
if ! command -v node >/dev/null 2>&1 || [ "$(node -v | cut -d. -f1 | tr -d v)" -lt 22 ]; then
  curl -fsSL https://deb.nodesource.com/setup_22.x | bash -
  apt-get install -y nodejs
fi
echo "node $(node -v), npm $(npm -v)"

printGreen "[2/6] Scripts (pinned commit ${PINNED:0:7})"
if [ ! -d "$DIR/.git" ]; then
  git clone "$REPO_URL" "$DIR"
fi
cd "$DIR"
git fetch --quiet origin
git checkout --quiet "$PINNED"
npm install --no-audit --no-fund --silent

printGreen "[3/6] Wallet"
if [ ! -f "$DIR/wallet.json" ]; then
  for cand in /root/wallet.json "$HOME/wallet.json"; do
    if [ -f "$cand" ]; then mv "$cand" "$DIR/wallet.json"; echo "Using $cand"; break; fi
  done
fi
while [ ! -f "$DIR/wallet.json" ]; do
  echo "Paste the full contents of your EXISTING FLOP testnet wallet.json"
  echo "(the encrypted keystore, starts with {). Then press Enter on an empty line:"
  JSON=""
  while IFS= read -r line; do
    [ -z "$line" ] && [ -n "$JSON" ] && break
    JSON+="$line"$'\n'
  done
  [ -n "$JSON" ] || { printRed "No input, stopping"; exit 1; }
  if printf '%s' "$JSON" | python3 -c 'import sys,json; d=json.load(sys.stdin); sys.exit(0 if isinstance(d,dict) and ("encoded" in d or "crypto" in d or "address" in d) else 1)' 2>/dev/null; then
    umask 077
    printf '%s' "$JSON" > "$DIR/wallet.json"
    unset JSON
    printGreen "wallet.json saved"
  else
    printRed "That is not a keystore JSON. Try again (Ctrl+C to cancel)."
  fi
done
chmod 600 "$DIR/wallet.json"
npx --yes @flop-labs/cli@0.11.1 keys inspect "$DIR/wallet.json" || true

printGreen "[4/6] Keystore password"
mkdir -p /etc/flop && chmod 700 /etc/flop
if [ ! -f "$ENV_FILE" ]; then
  read -r -s -p "keystore password (hidden): " PW; echo
  [ -n "$PW" ] || { printRed "empty password"; exit 1; }
  case "$PW" in *"'"*) printRed "A password with a single quote (') is not supported here"; exit 1 ;; esac
  umask 077
  # single quotes: read literally by both systemd and bash
  printf "FLOP_PW='%s'\nFLOP_KEYSTORE='%s'\n" "$PW" "$DIR/wallet.json" > "$ENV_FILE"
  unset PW
fi
chmod 600 "$ENV_FILE"

printGreen "[5/6] Checking the password (signs a claim, submits nothing)"
set -a; . "$ENV_FILE"; set +a
if ! bash claim-loop.sh --dry-run; then
  printRed "Dry run failed. Wrong password? Remove $ENV_FILE and run install again."
  exit 1
fi

printGreen "[6/6] Services"
cat > /etc/systemd/system/flop-claim.service <<UNIT
[Unit]
Description=FLOP testnet faucet claim
After=network-online.target
[Service]
Type=oneshot
WorkingDirectory=$DIR
EnvironmentFile=$ENV_FILE
ExecStart=/bin/bash $DIR/claim-loop.sh
TimeoutStartSec=2h
UNIT
cat > /etc/systemd/system/flop-claim.timer <<UNIT
[Unit]
Description=FLOP faucet claim every 3 hours (the faucet itself allows one grant per 24h)
[Timer]
OnBootSec=3min
OnUnitActiveSec=3h
RandomizedDelaySec=10min
[Install]
WantedBy=timers.target
UNIT
cat > /etc/systemd/system/flop-spender.service <<UNIT
[Unit]
Description=FLOP inference spender (agent vouchers)
After=network-online.target
[Service]
WorkingDirectory=$DIR
EnvironmentFile=$ENV_FILE
ExecStart=/bin/bash $DIR/spender.sh
# the spender exits when free balance is below ~1.2 FLOP; try again after a while
Restart=always
RestartSec=20min
[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable --now flop-claim.timer flop-spender.service

printDelimiter
printGreen "✅ FLOP agent is running"
echo "Status:  adionodes status flop"
echo "Logs:    adionodes logs flop"
echo "Reclaim stuck FLOP (manual, check the fee first): adionodes other flop-reclaim"
printYellow "Password is stored in $ENV_FILE (root only). wallet.json is in $DIR."
printDelimiter
