#!/bin/bash
# Run the console against the scripts in this repo, without GitHub.
# Needs the airdropsionodes binary next to this file (see Releases).
# Safe to try: nodes, flop, view flop install, status flop, help.
cd "$(dirname "$0")"
BIN=./airdropsionodes
[ -x "$BIN" ] || BIN=./airdropsionodes-linux-amd64
AIRDROPSIONODES_LOCAL_PATH="$PWD" "$BIN" "$@"
