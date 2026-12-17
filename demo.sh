#!/bin/bash
# Run the console against the scripts in this repo, without GitHub.
# Needs the adionodes binary next to this file (see Releases).
# Safe to try: nodes, tempo, info, view install, my, system, hardware, help.
cd "$(dirname "$0")"
BIN=./adionodes
[ -x "$BIN" ] || BIN=./adionodes-linux-amd64
ADIONODES_LOCAL_PATH="$PWD" "$BIN" "$@"
