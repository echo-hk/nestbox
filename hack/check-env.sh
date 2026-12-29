#!/usr/bin/env bash
# Read-only environment check for Linux. It changes nothing.
set -u

missing=0
row() { printf '%-14s %s\n' "$1" "$2"; }

check() {
  local name=$1
  shift
  if ! command -v "$name" >/dev/null 2>&1; then
    row "$name" "MISSING"
    missing=$((missing + 1))
    return
  fi
  local out
  if out=$("$@" 2>&1); then
    row "$name" "$(printf '%s\n' "$out" | head -n 1)"
  else
    row "$name" "INSTALLED, but the version check failed"
  fi
}

echo "== System =="
row "kernel" "$(uname -r)"
row "cpu threads" "$(nproc)"
row "memory" "$(awk '/MemTotal/ {printf "%.1f GiB", $2/1024/1024}' /proc/meminfo)"
row "disk free" "$(df -h . | awk 'NR==2 {print $4}')"

if [ "$(stat -fc %T /sys/fs/cgroup 2>/dev/null)" = "cgroup2fs" ]; then
  row "cgroup" "v2"
else
  row "cgroup" "v1 or hybrid (gVisor in kind may fail, see milestone 4)"
fi

if command -v wslinfo >/dev/null 2>&1; then
  row "wsl network" "$(wslinfo --networking-mode 2>/dev/null || echo unknown)"
fi

case "$(pwd -P)" in
  /mnt/[a-z]/*) row "location" "on a Windows drive, builds will be slow; copy the project to ~/nestbox" ;;
  *) row "location" "ok" ;;
esac

echo
echo "== Tools =="
check git git --version
check make make --version
check docker docker --version
check go go version
check kind kind version
check kubectl kubectl version --client
check kubebuilder kubebuilder version

if command -v docker >/dev/null 2>&1; then
  if docker info >/dev/null 2>&1; then
    row "docker daemon" "running"
  else
    row "docker daemon" "MISSING (not running, or no permission)"
    missing=$((missing + 1))
  fi
fi

echo
if [ "$missing" -eq 0 ]; then
  echo "All required tools were found."
else
  echo "$missing item(s) MISSING."
  exit 1
fi
