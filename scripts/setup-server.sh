#!/usr/bin/env bash
# Run once as root on a fresh server (cloud-init does the same): a deploy
# user with no sudo, the app directory, and a tmpfs directory for secrets.
#   ssh root@<ipv4> 'bash -s' < scripts/setup-server.sh
set -euo pipefail
id maze >/dev/null 2>&1 || useradd -m -s /bin/bash maze
passwd -l maze >/dev/null
install -d -m 700 -o maze -g maze /home/maze/.ssh
install -m 600 -o maze -g maze /root/.ssh/authorized_keys /home/maze/.ssh/authorized_keys
# The docker group is root in all but name: the maze key is as sensitive as root's.
usermod -aG docker maze
install -d -o maze -g maze /opt/maze
# Decrypted secrets live in tmpfs, so they never reach the disk.
echo 'd /run/maze 0700 maze maze -' > /etc/tmpfiles.d/maze.conf
systemd-tmpfiles --create
swapoff -a || true
echo "server ready for maze@"
