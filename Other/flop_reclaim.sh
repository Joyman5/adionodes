#!/bin/bash
# Return FLOP from stuck compute channels. Shows the fee first, submits only after you confirm.
DIR=/opt/flop
cd "$DIR" || { echo "FLOP agent is not installed"; exit 1; }
set -a; . /etc/flop/flop.env; set +a
bash reclaim-channels.sh --dry-run
echo ""
echo "Submit only if the fee quote above is LOWER than your free balance."
read -r -p "Reclaim eligible channels now? [y/N] " a
[ "$a" = "y" ] || { echo "Nothing submitted"; exit 0; }
bash reclaim-channels.sh
