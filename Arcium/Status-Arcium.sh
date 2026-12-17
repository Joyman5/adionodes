#!/bin/bash
source "$HOME/.bash_profile" 2>/dev/null || true
echo "=== Arcium node status ==="
echo ""
if docker ps --format '{{.Names}}' | grep -q "^arx-node$"; then
  echo "✓ Node: RUNNING"
  echo ""
  docker ps --filter "name=arx-node" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
  echo ""
  docker stats arx-node --no-stream --format "  CPU:     {{.CPUPerc}}\n  Memory:  {{.MemUsage}}\n  Network: {{.NetIO}}"
  if [ -n "$NODE_OFFSET" ] && command -v arcium >/dev/null 2>&1; then
    echo ""
    arcium arx-info "$NODE_OFFSET" --rpc-url "${RPC_URL:-https://api.devnet.solana.com}"
  fi
else
  echo "✗ Node: NOT RUNNING"
  echo "Use install from the console to set it up."
fi
echo ""
