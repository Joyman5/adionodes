#!/bin/bash
DIR=/opt/flop
echo "=== FLOP agent status ==="
echo ""
if [ ! -f /etc/flop/flop.env ]; then echo "✗ not installed (run: install flop)"; echo ""; exit 0; fi
set -a; . /etc/flop/flop.env; set +a
for u in flop-spender.service flop-claim.timer; do
  printf '  %-22s %s\n' "$u" "$(systemctl is-active $u 2>/dev/null)"
done
echo "  next claim:            $(systemctl list-timers flop-claim.timer --no-legend 2>/dev/null | awk '{print $1, $2, $3}')"
echo "  official CLI:          $FLOP_CLI_VERSION   RPC: $FLOP_RPC"
echo ""
cd "$DIR" && bash spender.sh --dry-run 2>/dev/null | grep -E '^(wallet|free|ready miner)' | sed 's/^/  /'
echo ""
if [ -f claims.log ]; then
  echo "  last faucet answer:"
  tail -n 1 claims.log | cut -c1-200 | sed 's/^/    /'
fi
if [ -f spender.log ]; then
  ok=$(grep -c '"session_ok"' spender.log); bad=$(grep -c '"session_fail"' spender.log)
  echo "  sessions: $ok settled, $bad failed (all time)"
  echo "  last events:"
  tail -n 5 spender.log | sed 's/^/    /'
fi
echo ""
echo "  Explorer: https://testnet.flopscan.io/"
echo ""
