#!/usr/bin/env bash
# Installs the Nestbox development tools on a fresh Ubuntu server.
# Safe to run again: tools that already have the expected version are skipped.
#
# Usage: bash hack/setup-ubuntu.sh
set -euo pipefail

GO_VERSION=1.27.5
KIND_VERSION=v0.33.0
KUBECTL_VERSION=v1.37.4
KUBEBUILDER_VERSION=v4.16.0

log() { printf '\n==> %s\n' "$*"; }
die() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

[ -r /etc/os-release ] || die "cannot read /etc/os-release"
# shellcheck source=/dev/null
. /etc/os-release
[ "${ID:-}" = "ubuntu" ] || die "this script supports Ubuntu only, found: ${ID:-unknown}"

case "$(uname -m)" in
  x86_64) ARCH=amd64 ;;
  aarch64) ARCH=arm64 ;;
  *) die "unsupported CPU architecture: $(uname -m)" ;;
esac

SUDO=""
if [ "$(id -u)" -ne 0 ]; then
  command -v sudo >/dev/null 2>&1 || die "run as root, or install sudo"
  SUDO="sudo"
fi

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

# fetch URL FILE
fetch() { curl -fsSL --retry 3 --connect-timeout 15 -o "$2" "$1" || die "download failed: $1"; }

# verify FILE CHECKSUM_FILE: the checksum is the first field of the file.
verify() {
  local want got
  want=$(awk 'NR==1 {print $1}' "$2")
  got=$(sha256sum "$1" | awk '{print $1}')
  [ -n "$want" ] && [ "$want" = "$got" ] || die "checksum mismatch for $1"
}

install_bin() { $SUDO install -m 0755 "$1" "/usr/local/bin/$2"; }

log "Installing base packages"
$SUDO apt-get update -q
$SUDO apt-get install -y -q ca-certificates curl git make gcc jq

log "Checking network access"
unreachable=0
for url in https://download.docker.com https://dl.google.com/go/ https://dl.k8s.io \
  https://github.com https://registry-1.docker.io/v2/ https://proxy.golang.org; do
  # Any HTTP answer counts. Only a failed connection is a problem.
  if curl -s -o /dev/null --connect-timeout 10 --max-time 20 "$url"; then
    echo "ok           $url"
  else
    echo "UNREACHABLE  $url"
    unreachable=$((unreachable + 1))
  fi
done
[ "$unreachable" -eq 0 ] || die "some hosts are unreachable; servers in mainland China often need mirrors"

if command -v docker >/dev/null 2>&1; then
  log "Docker is already installed"
else
  log "Installing Docker Engine"
  $SUDO install -m 0755 -d /etc/apt/keyrings
  $SUDO curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
  $SUDO chmod a+r /etc/apt/keyrings/docker.asc
  $SUDO tee /etc/apt/sources.list.d/docker.sources >/dev/null <<SOURCES
Types: deb
URIs: https://download.docker.com/linux/ubuntu
Suites: ${UBUNTU_CODENAME:-$VERSION_CODENAME}
Components: stable
Architectures: $(dpkg --print-architecture)
Signed-By: /etc/apt/keyrings/docker.asc
SOURCES
  $SUDO apt-get update -q
  $SUDO apt-get install -y -q docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
fi

if [ -n "$SUDO" ]; then
  $SUDO usermod -aG docker "$(id -un)"
fi

if [ "$(/usr/local/go/bin/go version 2>/dev/null | awk '{print $3}')" = "go$GO_VERSION" ]; then
  log "Go $GO_VERSION is already installed"
else
  log "Installing Go $GO_VERSION"
  tarball="go$GO_VERSION.linux-$ARCH.tar.gz"
  fetch "https://dl.google.com/go/$tarball" "$TMP/go.tgz"
  fetch "https://dl.google.com/go/$tarball.sha256" "$TMP/go.sum"
  verify "$TMP/go.tgz" "$TMP/go.sum"
  $SUDO rm -rf /usr/local/go
  $SUDO tar -C /usr/local -xzf "$TMP/go.tgz"
fi
$SUDO tee /etc/profile.d/nestbox-go.sh >/dev/null <<'PROFILE'
export PATH="$PATH:/usr/local/go/bin:$HOME/go/bin"
PROFILE

if [ "$(kind version 2>/dev/null | awk '{print $2}')" = "$KIND_VERSION" ]; then
  log "kind $KIND_VERSION is already installed"
else
  log "Installing kind $KIND_VERSION"
  base="https://github.com/kubernetes-sigs/kind/releases/download/$KIND_VERSION/kind-linux-$ARCH"
  fetch "$base" "$TMP/kind"
  fetch "$base.sha256sum" "$TMP/kind.sum"
  verify "$TMP/kind" "$TMP/kind.sum"
  install_bin "$TMP/kind" kind
fi

if [ "$(kubectl version --client 2>/dev/null | awk '/Client Version/ {print $3}')" = "$KUBECTL_VERSION" ]; then
  log "kubectl $KUBECTL_VERSION is already installed"
else
  log "Installing kubectl $KUBECTL_VERSION"
  base="https://dl.k8s.io/release/$KUBECTL_VERSION/bin/linux/$ARCH/kubectl"
  fetch "$base" "$TMP/kubectl"
  fetch "$base.sha256" "$TMP/kubectl.sum"
  verify "$TMP/kubectl" "$TMP/kubectl.sum"
  install_bin "$TMP/kubectl" kubectl
fi

log "Installing kubebuilder $KUBEBUILDER_VERSION"
base="https://github.com/kubernetes-sigs/kubebuilder/releases/download/$KUBEBUILDER_VERSION"
fetch "$base/kubebuilder_linux_$ARCH" "$TMP/kubebuilder"
fetch "$base/checksums.txt" "$TMP/checksums.txt"
awk -v f="kubebuilder_linux_$ARCH" '$2 == f {print $1}' "$TMP/checksums.txt" >"$TMP/kubebuilder.sum"
verify "$TMP/kubebuilder" "$TMP/kubebuilder.sum"
install_bin "$TMP/kubebuilder" kubebuilder

log "Raising inotify limits (recommended by the kind documentation)"
$SUDO tee /etc/sysctl.d/99-nestbox.conf >/dev/null <<'SYSCTL'
fs.inotify.max_user_watches = 524288
fs.inotify.max_user_instances = 512
SYSCTL
$SUDO sysctl -q --system

cat <<'DONE'

All tools are installed.

Next:
  1. Log out and log in again, so that PATH and the docker group take effect.
  2. bash hack/check-env.sh
  3. kind create cluster --config hack/kind.yaml
DONE
