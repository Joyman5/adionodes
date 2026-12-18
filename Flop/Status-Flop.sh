#!/bin/bash
DIR=/opt/flop
echo "=== FLOP agent status ==="
echo ""
for u in flop-spender.service flop-claim.timer; do
  printf '  %-22s %s\n' "$u" "$(systemctl is-active $u 2>/dev/null)"
done
echo "  next claim:            $(systemctl list-timers flop-claim.timer --no-legend 2>/dev/null | awk '{print $1, $2, $3}')"
echo ""
if [ -d "$DIR" ]; then
  cd "$DIR" && bash spender.sh --dry-run 2>/dev/null | grep -E '^(wallet|free|ready miner)' | sed 's/^/  /'
  echo ""
  if [ -f spender.log ]; then
    ok=$(grep -c '"session_ok"' spender.log); bad=$(grep -c '"session_fail"' spender.log)
    echo "  sessions: $ok settled, $bad failed (all time)"
    echo "  last events:"
    tail -n 5 spender.log | sed 's/^/    /'
  fi
else
  echo "✗ not installed"
fi
echo ""
