#!/bin/bash
if command -v docker >/dev/null 2>&1; then
  echo "Docker is already installed: $(docker --version)"
else
  curl -fsSL https://get.docker.com | sh
fi
sudo apt-get install -y docker-compose-plugin >/dev/null 2>&1 || true
sudo systemctl enable --now docker
docker --version
docker compose version
