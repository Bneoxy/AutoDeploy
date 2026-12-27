#!/usr/bin/env bash
# Install missing host components only. Never remove an existing runtime.
set -euo pipefail
if (( EUID == 0 )); then sudo(){ "$@"; }; fi
updated=0
apt_install(){
  source /etc/os-release
  [[ $ID == ubuntu || $ID == debian ]] || { echo "Install these packages for your platform: $*" >&2; exit 1; }
  if (( !updated )); then sudo apt-get update; updated=1; fi
  sudo apt-get install -y --no-remove --no-install-recommends "$@"
}
missing=()
for tool in git curl; do
  if ! command -v "$tool" >/dev/null; then missing+=("$tool"); fi
done
if ! command -v ssh >/dev/null || ! command -v ssh-keygen >/dev/null; then missing+=(openssh-client); fi
if ! command -v stty >/dev/null; then missing+=(coreutils); fi
if ! command -v setpriv >/dev/null; then missing+=(util-linux); fi
if ! command -v sg >/dev/null; then missing+=(login); fi
if [[ ! -s /etc/ssl/certs/ca-certificates.crt ]]; then missing+=(ca-certificates); fi
if (( ${#missing[@]} )); then apt_install "${missing[@]}"; fi
if ! command -v docker >/dev/null || ! docker compose version >/dev/null 2>&1 || ! docker buildx version >/dev/null 2>&1; then
  source /etc/os-release
  [[ $ID == ubuntu || $ID == debian ]] || { echo 'Automatic Docker setup supports Ubuntu and Debian.' >&2; exit 1; }
  if dpkg-query -W -f='${Status}' docker.io 2>/dev/null | grep -q 'install ok installed'; then
    if [[ $ID == ubuntu ]]; then apt_install docker-compose-v2 docker-buildx; else apt_install docker-compose docker-buildx; fi
  else
    if ! grep -qs "download.docker.com/linux/$ID" /etc/apt/sources.list /etc/apt/sources.list.d/*; then
      key=$(mktemp)
      curl -fsSL "https://download.docker.com/linux/$ID/gpg" -o "$key"
      sudo install -d -m 0755 /etc/apt/keyrings
      sudo install -m 0644 "$key" /etc/apt/keyrings/autodeploy-docker.asc
      rm -f "$key"
      echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/autodeploy-docker.asc] https://download.docker.com/linux/$ID ${UBUNTU_CODENAME:-$VERSION_CODENAME} stable" | sudo tee /etc/apt/sources.list.d/autodeploy-docker.list >/dev/null
      updated=0
    fi
    packages=()
    if ! command -v docker >/dev/null; then packages+=(docker-ce docker-ce-cli containerd.io); fi
    if ! docker compose version >/dev/null 2>&1; then packages+=(docker-compose-plugin); fi
    if ! docker buildx version >/dev/null 2>&1; then packages+=(docker-buildx-plugin); fi
    if (( ${#packages[@]} )); then apt_install "${packages[@]}"; fi
  fi
fi
if ! docker info >/dev/null 2>&1; then
  if ! systemctl is-active --quiet docker; then sudo systemctl enable --now docker; fi
  if ! docker info >/dev/null 2>&1; then
    [[ -S /var/run/docker.sock && $(stat -c %G /var/run/docker.sock) == docker ]] || { echo 'Local Docker socket unavailable'; exit 1; }
    echo "Adding $(id -un) to docker grants root-equivalent Docker access."
    sudo usermod -aG docker "$(id -un)"
    sg docker -c 'docker info >/dev/null'
  fi
fi
docker compose version
docker buildx version
