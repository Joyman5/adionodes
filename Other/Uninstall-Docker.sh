#!/bin/bash
sudo systemctl stop docker.service docker.socket 2>/dev/null
sudo apt-get purge -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin docker-ce-rootless-extras docker.io 2>/dev/null
sudo apt-get autoremove -y --purge
sudo rm -rf /var/lib/docker /var/lib/containerd /etc/docker
sudo rm -f /etc/apt/sources.list.d/docker.list /etc/apt/keyrings/docker.asc /usr/share/keyrings/docker-archive-keyring.gpg
sudo groupdel docker 2>/dev/null
echo "Docker removed"
