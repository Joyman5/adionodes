#!/bin/bash
sudo apt-get update
sudo apt-get install -y ufw
SSH_PORT=$(sudo ss -tlnp | awk '/sshd/ {sub(".*:", "", $4); print $4; exit}')
sudo ufw allow "${SSH_PORT:-22}/tcp"
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw --force enable
sudo ufw status verbose
echo "Open node ports with: sudo ufw allow <port>/tcp"
