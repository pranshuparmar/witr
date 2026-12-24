#!/usr/bin/env bash
# Prints the license texts that a copy of a released witr binary has to come
# with: witr's own, Go's (every binary holds its runtime and standard library)
# and those of the libraries in vendor/. Fails when a library has none, so a
# release can't leave one out.
set -euo pipefail
cd "$(dirname "$0")/.."

fail() { echo "licenses: $*" >&2; exit 1; }

section() { # title, file
  printf '%s\n' "$(printf '=%.0s' {1..78})" "$1" "$(printf '=%.0s' {1..78})" ""
  sed 's/\r$//' "$2"
  printf '\n\n'
}

echo "witr is licensed under the Apache License 2.0. It contains Go's standard"
echo "library and the libraries below, each under its own license."
echo

section "witr (https://github.com/pranshuparmar/witr)" LICENSE

goroot=$(go env GOROOT)
# Homebrew keeps the file in the folder above GOROOT, which elsewhere may hold
# another program's.
golicense=
for f in "$goroot/LICENSE" "$goroot/../LICENSE"; do
  if grep -qs "The Go Authors" "$f"; then
    golicense=$f
    break
  fi
done
[ -n "$golicense" ] || fail "no LICENSE of Go's in $goroot or the folder above it"
section "Go $(go env GOVERSION | sed 's/^go//') (https://go.dev)" "$golicense"

shopt -s nullglob nocaseglob
printed=0
while read -r module version; do
  dir=vendor/$module
  [ -d "$dir" ] || continue # required, but nothing of it is used
  licenses=("$dir"/{licen[cs]e,copying}*)
  [ ${#licenses[@]} -gt 0 ] || fail "$module has no license file in $dir"
  for f in "${licenses[@]}" "$dir"/{notice,patents}*; do
    section "$module $version: $(basename "$f")" "$f"
    printed=$((printed + 1))
  done
done < <(awk '$1 == "#" { print $2, $3 }' vendor/modules.txt)

# A library can carry another project's code, with its license in a folder of
# its own, which the loop above wouldn't see.
found=$(find vendor -type f \( -iname 'licen[cs]e*' -o -iname 'copying*' -o -iname 'notice*' -o -iname 'patents*' \) | wc -l)
[ "$printed" -eq "$found" ] || fail "vendor/ has $found license files, but only $printed belong to a module's own folder"
