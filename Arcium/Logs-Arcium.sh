#!/bin/bash
echo "=== Arcium node logs (Ctrl+C to stop) ==="
echo ""
docker logs -f --tail 100 arx-node
