#!/usr/bin/env bash
# Installs the latest release of witr from GitHub
# Repo: https://github.com/pranshuparmar/witr

set -euo pipefail

REPO="pranshuparmar/witr"

# Standard configurable install prefix (override to avoid sudo):
#   INSTALL_PREFIX="$HOME/.local" ./install.sh
INSTALL_PREFIX="${INSTALL_PREFIX:=/usr/local}"

INSTALL_PATH="$INSTALL_PREFIX/bin/witr"
INSTALL_MAN_DIR="$INSTALL_PREFIX/share/man/man1"

# Detect OS
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$OS" in
    linux)
        OS=linux
        ;;
    darwin)
        OS=darwin
        ;;
    freebsd)
        OS=freebsd
        ;;
    *)
        echo "Unsupported OS: $OS" >&2
        exit 1
        ;;
esac


# Detect Architecture
ARCH=$(uname -m)
case "$OS/$ARCH" in
    */x86_64|*/amd64)
        ARCH=amd64
        ;;
    */aarch64|*/arm64)
        ARCH=arm64
        ;;
    */loongarch64|*/loong64)
        ARCH=loong64
        ;;
    # 32-bit builds are for Linux only.
    linux/i[3-6]86)
        ARCH=386
        ;;
    # One build for all of them; armv8l is a 64-bit CPU running 32-bit Linux
    # programs.
    linux/armv6l|linux/armv7l|linux/armv8l)
        ARCH=armv6
        ;;
    *)
        echo "Unsupported architecture: $ARCH" >&2
        exit 1
        ;;
esac

# Ensure required tools exist
for cmd in curl install; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Missing required command: $cmd"
    exit 1
  fi
done

# fetch downloads with curl. GitHub has several addresses; one that doesn't
# answer gives way to the next after some seconds, where curl alone waits for
# minutes.
fetch() {
    curl --connect-timeout 10 -fL "$@"
}

# The latest release's tag, from where its page sends on to: .../releases/tag/v1.2.3.
# GitHub's API knows it too, but answers each address only so often an hour.
LATEST=$(curl --connect-timeout 10 -fsS -o /dev/null -w '%{redirect_url}' "https://github.com/$REPO/releases/latest" || true)
case "$LATEST" in
    */releases/tag/*)
        LATEST=${LATEST##*/}
        ;;
    *)
        LATEST=$(fetch -sS "https://api.github.com/repos/$REPO/releases/latest" | grep '"tag_name"' | cut -d '"' -f4)
        ;;
esac
if [[ -z "$LATEST" ]]; then
    echo "Could not determine latest release tag." >&2
    exit 1
fi

# Construct download URL
URL="https://github.com/$REPO/releases/download/$LATEST/witr-$OS-$ARCH"
TMP=$(mktemp)
MAN_TMP=$(mktemp -d)
SUMSURL="https://github.com/$REPO/releases/download/$LATEST/SHA256SUMS"
SUMS_TMP=$(mktemp)

# Cleanup on exit
cleanup() {
    rm -f "${TMP:-}" "${SUMS_TMP:-}"
    rm -rf "${MAN_TMP:-}"
}
trap cleanup EXIT

# Download release
fetch "$URL" -o "$TMP"
fetch -sS "$SUMSURL" -o "$SUMS_TMP"

# The man pages: witr.1 and one per subcommand (witr-all.1, ...), as many as
# the release lists. Releases before 0.4.0 list none, and have witr.1 alone.
MAN_NAMES=$(awk '{ n = $2; sub(/^\*/, "", n) } n ~ /^witr(-[a-z0-9-]+)?\.1$/ { print n }' "$SUMS_TMP")
[[ -n "$MAN_NAMES" ]] || MAN_NAMES="witr.1"
for name in $MAN_NAMES; do
    fetch "https://github.com/$REPO/releases/download/$LATEST/$name" -o "$MAN_TMP/$name"
done

# file_sha256 prints a file's SHA-256 with the tool the system has: sha256sum
# (Linux), shasum (macOS) or sha256 (FreeBSD).
file_sha256() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | cut -d ' ' -f1
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 "$1" | cut -d ' ' -f1
    elif command -v sha256 >/dev/null 2>&1; then
        sha256 -q "$1"
    else
        echo "Can't verify the download: no sha256sum, shasum or sha256 found" >&2
        return 1
    fi
}

# verify checks a download against the release's SHA256SUMS. A file the list
# doesn't name fails, unless it's optional: releases before 0.4.0 list no man
# page.
verify() {
    local file=$1 name=$2 optional=${3:-}
    local expected actual
    expected=$(awk -v n="$name" '$2 == n || $2 == "*" n { print $1; exit }' "$SUMS_TMP")
    if [[ -z "$expected" ]]; then
        [[ -n "$optional" ]] && return 0
        echo "Checksum verification failed: $name isn't listed in SHA256SUMS" >&2
        exit 1
    fi
    actual=$(file_sha256 "$file")
    if [[ "$actual" != "$expected" ]]; then
        echo "Checksum mismatch for $name" >&2
        echo "Expected: $expected" >&2
        echo "Actual:   $actual" >&2
        exit 1
    fi
}

verify "$TMP" "witr-$OS-$ARCH"
for name in $MAN_NAMES; do
    verify "$MAN_TMP/$name" "$name" optional
done
echo "Checksum verified."

INSTALL_BIN_DIR=$(dirname "$INSTALL_PATH")

# Decide whether we need sudo (based on whether we can write to the target dirs)
need_sudo=0
if ! mkdir -p "$INSTALL_BIN_DIR" 2>/dev/null; then need_sudo=1; fi
if ! mkdir -p "$INSTALL_MAN_DIR" 2>/dev/null; then need_sudo=1; fi
if [[ "$need_sudo" == "0" ]]; then
    [[ -w "$INSTALL_BIN_DIR" ]] || need_sudo=1
    [[ -w "$INSTALL_MAN_DIR" ]] || need_sudo=1
fi

SUDO=()
if [[ "$need_sudo" == "1" ]]; then
    # checking for sudo because alpine using doas and people like me started to use run0
    if command -v sudo >/dev/null 2>&1; then
        # echo "sudo is available"
        SUDO=(sudo)
    elif command -v doas >/dev/null 2>&1; then
        # echo "doas is available"
        SUDO=(doas)
    elif command -v run0 >/dev/null 2>&1; then
        # echo "run0 is available"
        SUDO=(run0)
    fi

fi

# Install
${SUDO[@]+"${SUDO[@]}"} mkdir -p "$INSTALL_BIN_DIR"
${SUDO[@]+"${SUDO[@]}"} install -m 755 "$TMP" "$INSTALL_PATH"

# Install the man pages
${SUDO[@]+"${SUDO[@]}"} mkdir -p "$INSTALL_MAN_DIR"
for name in $MAN_NAMES; do
    ${SUDO[@]+"${SUDO[@]}"} install -m 644 "$MAN_TMP/$name" "$INSTALL_MAN_DIR/$name"
done
echo "witr installed successfully to $INSTALL_PATH (version: $LATEST, os: $OS, arch: $ARCH)"
echo "Man pages installed to $INSTALL_MAN_DIR: ${MAN_NAMES//$'\n'/ }"

# For an AI agent that ran this script; versions before 0.6.0 have no guide.
if "$INSTALL_PATH" help skill >/dev/null 2>&1; then
    echo "AI agents: run \"$INSTALL_PATH\" skill to learn how to use witr"
fi
