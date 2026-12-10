#!/usr/bin/env bash
set -euo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
if (( $# != 1 )); then
  printf 'usage: release/bundle.sh OUTPUT_DIRECTORY\n' >&2
  exit 2
fi
case $(uname -s)/$(uname -m) in
  Linux/x86_64) platform=linux-amd64 ;;
  Linux/aarch64) platform=linux-arm64 ;;
  *) printf 'release: unsupported build platform\n' >&2; exit 1 ;;
esac
mkdir -p -- "$1"
out=$(cd -- "$1" && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
name="ryoni-$platform"
payload="$work/$name"
"$root/scripts/build.sh" "$payload"
install -m755 -- "$root/install.sh" "$root/uninstall.sh" "$payload/"
install -m644 -- "$root/README.md" "$root/LICENSE" "$root/NOTICE" "$payload/"
version=${RYONI_VERSION:-$(git -C "$root" describe --tags --always 2>/dev/null || printf source)}
printf '%s\n' "$version" > "$payload/share/ryoni/VERSION"
archive="$name.tar.gz"
epoch=${SOURCE_DATE_EPOCH:-$(git -C "$root" show -s --format=%ct HEAD)}
tar --sort=name --mtime="@$epoch" --owner=0 --group=0 --numeric-owner \
  -C "$work" -cf - "$name" | gzip -n > "$out/$archive"
(cd -- "$out" && sha256sum "$archive" > "$archive.sha256")
printf 'Release archive: %s/%s\n' "$out" "$archive"
