#!/bin/bash
b() { echo -e "\e[1m\e[38;5;39m$1\e[0m"; }
b "System";  echo "  $(hostname) · $(. /etc/os-release; echo $PRETTY_NAME) · up $(uptime -p | sed 's/up //')"
b "Load";    echo "  $(cut -d' ' -f1-3 /proc/loadavg) on $(nproc) cores"
b "Memory";  free -h | sed 's/^/  /'
b "Disk";    df -h -x tmpfs -x devtmpfs -x overlay | sed 's/^/  /'
b "Network"; ip -brief addr | sed 's/^/  /'
b "Top CPU"; ps -eo pid,comm,%cpu,%mem --sort=-%cpu | head -6 | sed 's/^/  /'
if command -v docker >/dev/null 2>&1; then
  b "Docker"; docker ps --format "  {{.Names}}\t{{.Status}}" 2>/dev/null
fi
