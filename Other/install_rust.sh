#!/bin/bash
sudo apt-get update
sudo apt-get install -y curl make clang pkg-config libssl-dev build-essential git jq unzip wget
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y
source "$HOME/.cargo/env"
rustc --version && cargo --version
