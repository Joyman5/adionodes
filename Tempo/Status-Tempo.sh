#!/bin/bash
echo "=== Tempo node status ==="
echo ""
if docker ps --format '{{.Names}}' | grep -q "tempo-node"; then
  echo "✓ Node: RUNNING"
  echo ""
  echo "Container:"
  docker ps --filter name=tempo-node --format "  Image:   {{.Image}}\n  Started: {{.RunningFor}}\n  Status:  {{.Status}}"
  echo ""

  echo "Version:"
  docker exec tempo-node tempo --version 2>/dev/null || echo "  Could not detect"
  echo ""

  BLOCK=$(curl -s -X POST http://localhost:8545 -H "Content-Type: application/json" \
    -d '{"jsonrpc":"2.0","method":"eth_blockNumber","id":1}' | jq -r '.result' 2>/dev/null)
  if [ -n "$BLOCK" ] && [ "$BLOCK" != "null" ]; then
    echo "Block height: $((16#${BLOCK:2}))"
  else
    echo "Block height: RPC is not answering yet"
  fi

  PEERS=$(curl -s -X POST http://localhost:8545 -H "Content-Type: application/json" \
    -d '{"jsonrpc":"2.0","method":"net_peerCount","id":1}' | jq -r '.result' 2>/dev/null)
  if [ -n "$PEERS" ] && [ "$PEERS" != "null" ]; then
    echo "Peers: $((16#${PEERS:2}))"
  else
    echo "Peers: could not read"
  fi
else
  echo "✗ Node: NOT RUNNING"
  echo ""
  echo "Start it:  cd /root && docker compose up -d"
  echo "Or run install from the console."
fi
echo ""
