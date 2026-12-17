#!/bin/bash
echo "=== Tempo node logs (Ctrl+C to stop) ==="
echo ""
docker logs -f --tail 100 tempo-node
