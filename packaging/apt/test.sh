#!/usr/bin/env bash
# Installs witr with apt, in containers, from a repository build.sh makes of
# a release's .deb files, signed with a key made for the test:
#
#   test.sh [image...]
#
# Uses the latest release's .deb files, or those in $DEBS. The repository is
# served here in the layout of GitHub's releases.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
images=("$@")
[ ${#images[@]} -gt 0 ] || images=(debian:stable ubuntu:22.04)
latest=https://github.com/pranshuparmar/witr/releases/latest/download

tmp=$(mktemp -d)
server=
trap '[ -z "$server" ] || kill "$server"; gpgconf --kill all || true; rm -rf "$tmp"' EXIT

debs=${DEBS:-}
if [ -z "$debs" ]; then
  debs=$tmp/debs
  mkdir "$debs"
  curl -fsSL "$latest/SHA256SUMS" -o "$tmp/SHA256SUMS"
  grep -o 'witr-[^ ]*\.deb$' "$tmp/SHA256SUMS" | while read -r f; do
    curl -fsSL "$latest/$f" -o "$debs/$f"
  done
  (cd "$debs" && grep '\.deb$' "$tmp/SHA256SUMS" | sha256sum --quiet -c -)
fi
first=$(find "$debs" -name '*.deb' | head -1)
version=$(dpkg-deb -f "$first" Version)

mkdir -m 700 "$tmp/gnupg"
export GNUPGHOME=$tmp/gnupg
gpg --batch --quiet --passphrase '' --quick-gen-key "witr apt test" ed25519 sign 1d
gpg --armor --export >"$tmp/test.asc"
APT_SIGNING_KEY=$(gpg --batch --armor --export-secret-keys)
export APT_SIGNING_KEY

www=$tmp/www
mkdir -p "$www/latest" "$www/download"
bash "$here/build.sh" "$debs" "v$version" "$www/latest/download" "$tmp/test.asc"
ln -s "$(cd "$debs" && pwd)" "$www/download/v$version"

# A key other than the one users have is refused before anything is published.
gpg --batch --quiet --passphrase '' --quick-gen-key "another key" ed25519 sign 1d
gpg --armor --export "another key" >"$tmp/other.asc"
if APT_SIGNING_KEY=$(gpg --batch --armor --export-secret-keys "another key") \
  bash "$here/build.sh" "$debs" "v$version" "$tmp/refused" "$tmp/test.asc" 2>/dev/null; then
  echo "build.sh signed with a key that isn't the public one" >&2
  exit 1
fi

python3 -u -m http.server --bind 127.0.0.1 --directory "$www" 0 >"$tmp/server.log" 2>&1 &
server=$!
for _ in $(seq 50); do
  port=$(sed -n 's/.* port \([0-9]*\) .*/\1/p' "$tmp/server.log")
  [ -z "$port" ] || break
  sleep 0.1
done
[ -n "$port" ] || { cat "$tmp/server.log" >&2; exit 1; }

mkdir "$tmp/etc"
cp "$www/latest/download/witr.asc" "$tmp/etc/"
sed "s|https://github.com/pranshuparmar/witr/releases|http://127.0.0.1:$port|" "$here/witr.sources" >"$tmp/etc/witr.sources"
chmod -R a+rX "$tmp/etc"

# shellcheck disable=SC2016 # expanded in the container
install='
set -e
rm -f /etc/apt/sources.list /etc/apt/sources.list.d/*
mkdir -p /etc/apt/keyrings
cp /witr-apt/witr.asc /etc/apt/keyrings/
cp /witr-apt/witr.sources /etc/apt/sources.list.d/
apt-get update 2>&1 | tee /tmp/update
if grep -q "^[WE]:" /tmp/update; then exit 1; fi
apt-get install -y witr
witr --version
test "$(dpkg-query -W -f "\${Version}" witr)" = "$1"
witr --version | grep -qF "v$1 "
'
status=0
pids=()
for i in "${!images[@]}"; do
  docker run --rm --network host -v "$tmp/etc:/witr-apt:ro" "${images[$i]}" \
    sh -c "$install" sh "$version" >"$tmp/$i.log" 2>&1 &
  pids+=($!)
done
for i in "${!images[@]}"; do
  if wait "${pids[$i]}"; then
    echo "ok   ${images[$i]}: $(tail -1 "$tmp/$i.log")"
  else
    echo "FAIL ${images[$i]}:"
    cat "$tmp/$i.log"
    status=1
  fi
done
exit $status
