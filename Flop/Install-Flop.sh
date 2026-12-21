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

# What runs where:
#  - faucet claim: OFFICIAL @flop-labs/cli (signed locally, only address+nonce+signature are sent)
#  - inference loop: community spender.sh (0andadream/flop-testnet-faucet-guide), pinned to a
#    reviewed commit, run with the official CLI, the official RPC and the official offer feed,
#    and patched from --via force to --via auto (takes a miner-signed offer when one exists)
#  - stuck-channel refunds: community reclaim script, manual only (adionodes other flop-reclaim)
CLI_VERSION="0.12.4"
REPO_URL="https://github.com/0andadream/flop-testnet-faucet-guide"
PINNED="75666576ed5aa2860c887c6bb577ad796f9a4124"
DIR=/opt/flop
LIB=/usr/local/lib/adionodes/flop
ENV_FILE=/etc/flop/flop.env

set -e
logo
printDelimiter
printGreen "Installing FLOP testnet agent (faucet + agent vouchers)"
printDelimiter
echo "Use a SEPARATE testnet wallet: its password will be stored on this server (root only)."
echo ""

printGreen "[1/7] System packages and Node.js 22"
apt-get update
apt-get install -y curl git jq python3 ca-certificates
if ! command -v node >/dev/null 2>&1 || [ "$(node -v | cut -d. -f1 | tr -d v)" -lt 22 ]; then
  curl -fsSL https://deb.nodesource.com/setup_22.x | bash -
  apt-get install -y nodejs
fi
echo "node $(node -v), npm $(npm -v)"

printGreen "[2/7] Official FLOP CLI $CLI_VERSION"
npx --yes --package "@flop-labs/cli@$CLI_VERSION" flop --version

printGreen "[3/7] Community spender (pinned commit ${PINNED:0:7})"
if [ ! -d "$DIR/.git" ]; then
  git clone "$REPO_URL" "$DIR"
fi
cd "$DIR"
git fetch --quiet origin
git checkout --quiet -- . 2>/dev/null || true
git checkout --quiet "$PINNED"
npm install --no-audit --no-fund --silent
# take a miner-signed offer when one exists instead of always force-opening
sed -i 's/--via force/--via auto/' spender.sh
grep -q -- '--via auto' spender.sh || { printRed "could not patch spender.sh"; exit 1; }

printGreen "[4/7] Wallet"
if [ ! -f "$DIR/wallet.json" ]; then
  for cand in /root/wallet.json "$HOME/wallet.json"; do
    if [ -f "$cand" ]; then mv "$cand" "$DIR/wallet.json"; echo "Using $cand"; break; fi
  done
fi
NEW_PW=""
while [ ! -f "$DIR/wallet.json" ]; do
  echo "Wallet:"
  echo "  1) I already farm FLOP: paste my existing wallet.json (keeps my vouchers)"
  echo "  2) I'm new: create a fresh testnet wallet on this server"
  read -r -p "Choose 1 or 2: " choice
  case "$choice" in
  1)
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
      printRed "That is not a keystore JSON (an address or DID will not work). Try again."
    fi
    ;;
  2)
    echo "Choose a password for the new wallet (at least 8 characters, no single quote)."
    read -r -s -p "password (hidden): " P1; echo
    read -r -s -p "repeat password:   " P2; echo
    if [ "$P1" != "$P2" ]; then printRed "Passwords do not match"; continue; fi
    if [ ${#P1} -lt 8 ]; then printRed "Too short"; continue; fi
    case "$P1" in *"'"*) printRed "No single quote (') please"; continue ;; esac
    umask 077
    FLOP_NEWPW="$P1" npx --yes --package "@flop-labs/cli@$CLI_VERSION" flop --offline keys generate \
      --type sr25519 --name flop-agent --out "$DIR/wallet.json" --password-env FLOP_NEWPW \
      || { printRed "Wallet creation failed"; rm -f "$DIR/wallet.json"; exit 1; }
    NEW_PW="$P1"; unset P1 P2
    printGreen "New wallet created"
    printYellow "BACK IT UP NOW: download $DIR/wallet.json to your computer (Termius: SFTP tab)"
    printYellow "and keep the password separately. Lose either one and the wallet is gone."
    echo "Its first faucet claim pays 5 FLOP."
    read -r -p "Press Enter when the backup is saved... " _
    ;;
  *) printRed "Type 1 or 2" ;;
  esac
done
chmod 600 "$DIR/wallet.json"
npx --yes --package "@flop-labs/cli@$CLI_VERSION" flop --offline keys inspect "$DIR/wallet.json" || true

printGreen "[5/7] Keystore password and settings"
mkdir -p /etc/flop && chmod 700 /etc/flop
if [ -n "$NEW_PW" ]; then
  PW="$NEW_PW"; unset NEW_PW
elif [ ! -f "$ENV_FILE" ] || ! grep -q '^FLOP_PW=' "$ENV_FILE"; then
  read -r -s -p "keystore password (hidden): " PW; echo
  [ -n "$PW" ] || { printRed "empty password"; exit 1; }
  case "$PW" in *"'"*) printRed "A password with a single quote (') is not supported here"; exit 1 ;; esac
else
  PW=$(sed -n "s/^FLOP_PW='\(.*\)'$/\1/p" "$ENV_FILE")
fi
umask 077
# single quotes: read literally by both systemd and bash
cat > "$ENV_FILE" <<ENV
FLOP_PW='$PW'
FLOP_KEY_PASSWORD='$PW'
FLOP_KEYSTORE='$DIR/wallet.json'
FLOP_CLI='npx --yes --package @flop-labs/cli@$CLI_VERSION flop'
FLOP_CLI_VERSION='$CLI_VERSION'
FLOP_RPC='wss://testnet.flop.network'
FLOP_INDEXER_URL='https://mailbox.testnet.flop.network'
ENV
unset PW
chmod 600 "$ENV_FILE"

printGreen "[6/7] Checking the password (signs a claim, submits nothing)"
set -a; . "$ENV_FILE"; set +a
if ! bash claim-loop.sh --dry-run; then
  printRed "Dry run failed. Wrong password? Run: rm $ENV_FILE  and install again."
  exit 1
fi

printGreen "[7/7] Services"
mkdir -p "$LIB"
cat > "$LIB/claim.sh" <<'SH'
#!/bin/bash
# One official faucet claim. The faucet itself decides: 5 FLOP first claim, then 10 FLOP per
# rolling 24h and only after the previous grant paid an independent miner for inference.
set -a; . /etc/flop/flop.env; set +a
cd /opt/flop
$FLOP_CLI --network testnet --keystore "$FLOP_KEYSTORE" --password-env FLOP_PW faucet request --json 2>&1 \
  | tee -a /opt/flop/claims.log
exit 0
SH
chmod 700 "$LIB/claim.sh"

cat > /etc/systemd/system/flop-claim.service <<UNIT
[Unit]
Description=FLOP testnet faucet claim (official CLI)
After=network-online.target
[Service]
Type=oneshot
ExecStart=/bin/bash $LIB/claim.sh
TimeoutStartSec=15min
UNIT
cat > /etc/systemd/system/flop-claim.timer <<UNIT
[Unit]
Description=FLOP faucet claim every 15 minutes while the faucet is busy (it pays at most once per rolling 24h)
[Timer]
OnBootSec=3min
OnUnitActiveSec=15min
RandomizedDelaySec=3min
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
# the spender exits when free balance drops below ~1.2 FLOP; try again later
Restart=always
RestartSec=20min
[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable --now flop-claim.timer flop-spender.service
systemctl start --no-block flop-claim.service

printDelimiter
printGreen "✅ FLOP agent is running"
echo "Status:  adionodes status flop"
echo "Logs:    adionodes logs flop"
echo "Reclaim stuck FLOP (manual, check the fee first): adionodes other flop-reclaim"
printYellow "Keystore: $DIR/wallet.json · password: $ENV_FILE (both root only)"
printDelimiter
