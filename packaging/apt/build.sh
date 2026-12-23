#!/usr/bin/env bash
# Builds the files that make witr's GitHub releases an apt repository:
#
#   build.sh <folder of .deb files> <tag> <output folder> [public key]
#
# Packages lists the release's .deb files, InRelease is the signed summary of
# Packages that apt checks, and witr.asc and witr.sources are what a user
# installs once. apt reads all four from releases/latest/download, and the
# .deb files from releases/download/<tag>, so a package list fetched before a
# newer release still installs.
#
# APT_SIGNING_KEY holds the private key (see README.md here). It must be the
# one whose public half users already have, packaging/apt/witr.asc unless
# another is given: signed by any other, every user's apt would refuse it.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
debs=$1 tag=$2 out=$3 public=${4:-$here/witr.asc}

fail() { echo "apt repository: $*" >&2; exit 1; }
[ -n "${APT_SIGNING_KEY:-}" ] || fail "APT_SIGNING_KEY is empty: add the private key to the workflow's environment"
[ -s "$public" ] || fail "no public key at $public"
command -v apt-ftparchive >/dev/null || fail "apt-ftparchive is missing (package apt-utils)"

shopt -s nullglob
files=("$debs"/*.deb)
[ ${#files[@]} -gt 0 ] || fail "no .deb files in $debs"
for f in "${files[@]}"; do
  version=$(dpkg-deb -f "$f" Version)
  [ "$version" = "${tag#v}" ] || fail "$(basename "$f") is version $version, not ${tag#v}"
done

GNUPGHOME=$(mktemp -d)
export GNUPGHOME
trap 'gpgconf --kill all || true; rm -rf "$GNUPGHOME"' EXIT
gpg --batch --quiet --import <<<"$APT_SIGNING_KEY"
fingerprint=$(gpg --batch --show-keys --with-colons "$public" | awk -F: '$1 == "fpr" { print $10; exit }')
gpg --batch --list-secret-keys "$fingerprint" >/dev/null 2>&1 || fail "APT_SIGNING_KEY isn't the private half of $public"

mkdir -p "$out"
out=$(cd "$out" && pwd)
rm -f "$out"/{Packages,Release,InRelease}
(cd "$debs" && apt-ftparchive packages .) | sed "s|^Filename: \(\./\)*|Filename: download/$tag/|" >"$out/Packages"
architectures=$(awk '$1 == "Architecture:" { print $2 }' "$out/Packages" | sort -u | paste -sd ' ')

# apt asks the user to confirm when Origin, Label, Suite or Codename change,
# so they stay the same in every release. It also warns unless the Suite or
# the Codename is the path in witr.sources.
release=$(cd "$out" && apt-ftparchive \
  -o APT::FTPArchive::Release::Origin=witr \
  -o APT::FTPArchive::Release::Label=witr \
  -o APT::FTPArchive::Release::Suite=stable \
  -o APT::FTPArchive::Release::Codename=latest/download \
  -o APT::FTPArchive::Release::Architectures="$architectures" \
  release .)
gpg --batch --yes --local-user "$fingerprint!" --digest-algo SHA512 --clearsign --output "$out/InRelease" <<<"$release"

# Checked as apt will: with the public key alone.
gpg --batch --yes --dearmor --output "$GNUPGHOME/public.gpg" "$public"
gpgv --quiet --keyring "$GNUPGHOME/public.gpg" "$out/InRelease" || fail "InRelease doesn't verify with $public"

cp "$public" "$out/witr.asc"
cp "$here/witr.sources" "$out/witr.sources"
echo "apt repository for $tag: ${#files[@]} packages ($architectures), signed by $fingerprint"
