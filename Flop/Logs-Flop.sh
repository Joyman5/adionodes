#!/bin/bash
echo "=== FLOP agent logs (Ctrl+C to stop) ==="
journalctl -u flop-spender -u flop-claim -n 100 -f --no-hostname
