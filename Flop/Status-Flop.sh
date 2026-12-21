#!/bin/bash
# Is the FLOP agent healthy? Services, wallet, balance, last claim and last sessions.
DIR=/opt/flop
echo "=== FLOP agent status ==="
echo ""
if [ ! -f /etc/flop/flop.env ]; then echo "  ✗ not installed (run: install flop)"; echo ""; exit 0; fi
set -a; . /etc/flop/flop.env; set +a
mark() { [ "$1" = "active" ] && echo "✓ running" || echo "✗ $1"; }
SP=$(systemctl is-active flop-spender.service 2>/dev/null)
TM=$(systemctl is-active flop-claim.timer 2>/dev/null)
echo "  spender:      $(mark "$SP")"
[ "$SP" != "active" ] && systemctl show flop-spender -p ActiveEnterTimestamp,Result --value 2>/dev/null | head -2 | sed 's/^/                (/;s/$/)/'
echo "  faucet timer: $(mark "$TM"), next claim $(systemctl list-timers flop-claim.timer --no-legend 2>/dev/null | awk '{print $1, $2, $3}')"
echo "  CLI:          @flop-labs/cli $FLOP_CLI_VERSION"
ADDR=$(python3 -c 'import json;print(json.load(open("/opt/flop/wallet.json")).get("address",""))' 2>/dev/null)
echo "  wallet:       $ADDR"
FREE=$(cd "$DIR" && $FLOP_CLI --network testnet --rpc-timeout 30000 balance "$ADDR" --json 2>/dev/null \
  | python3 -c "import sys,json; print(round(int(json.load(sys.stdin)['free'])/1e18, 4))" 2>/dev/null)
echo "  free FLOP:    ${FREE:-could not read}"
if [ -f "$DIR/claims.log" ]; then
  LAST=$(grep -E '^\{|"ok"|reason|tx_hash' "$DIR/claims.log" | tail -n 1 | cut -c1-150)
  echo "  last claim:   ${LAST:-none yet}"
fi
if [ -f "$DIR/spender.log" ]; then
  OK=$(grep -c '"session_ok"' "$DIR/spender.log"); BAD=$(grep -c '"session_fail"' "$DIR/spender.log")
  LS=$(grep '"session_ok"' "$DIR/spender.log" | tail -n 1 | sed -n 's/.*"ts":"\([^"]*\)".*/\1/p')
  echo "  sessions:     $OK settled, $BAD failed, last settled ${LS:-never}"
  grep -q '"waiting_for_faucet"' <(tail -n 3 "$DIR/spender.log") && echo "  note:         balance is low, waiting for the next faucet grant"
fi
echo ""
echo "  More: vouchers flop · logs flop · other flop-reclaim"
echo ""
