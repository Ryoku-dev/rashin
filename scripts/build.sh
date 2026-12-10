#!/bin/sh
# Build a relocatable Linux payload; never installs or starts a service.
set -eu
here=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
if [ "$#" != 1 ]; then
    echo 'usage: scripts/build.sh OUTPUT_DIRECTORY' >&2
    exit 2
fi
mkdir -p -- "$1"
out=$(CDPATH='' cd -- "$1" && pwd)
for tool in go cc c++ pkg-config wayland-scanner; do
    command -v "$tool" >/dev/null 2>&1 || { echo "build: missing $tool" >&2; exit 1; }
done
packages='wayland-client wayland-cursor wayland-egl xkbcommon xkbcommon-x11 egl x11 x11-xcb xcursor xfixes'
pkg-config --exists $packages || { echo "build: install development packages for: $packages" >&2; exit 1; }
mkdir -p -- "$out/bin" "$out/share/ryoni"
(cd "$here" && GOWORK=off go build -mod=mod -trimpath -o "$out/bin/onid" ./cmd/onid && GOWORK=off go build -mod=mod -trimpath -o "$out/bin/ryoni" ./cmd/ryoni)
(cd "$here/app" && GOWORK=off go build -mod=mod -trimpath -o "$out/bin/ryoni-app" ./cmd/ryoni-app)
(cd "$here/desktop/runtime" && GOWORK=off go build -mod=mod -trimpath -o "$out/bin/ryoni-service" .)
sh "$here/wayland/build.sh" "$out/bin"
mkdir -p -- "$out/share/ryoni/desktop"
cp -- "$here/desktop/shell.qml" "$out/share/ryoni/desktop/"
cp -R -- "$here/desktop/oni" "$out/share/ryoni/desktop/"
cp -R -- "$here/desktop/ask" "$out/share/ryoni/desktop/"
cp -R -- "$here/desktop/runtime/qml" "$out/share/ryoni/qml"
cp -R -- "$here/desktop/browser" "$out/share/ryoni/browser"
sh "$out/share/ryoni/browser/build.sh"
cp -- "$here/scripts/lifecycle.py" "$out/share/ryoni/lifecycle.py"
for license in "$here"/LICENSE*; do
    [ -f "$license" ] || continue
    mkdir -p -- "$out/share/licenses/ryoni"
    cp -- "$license" "$out/share/licenses/ryoni/"
done
cp -- "$here/NOTICE" "$out/share/licenses/ryoni/"
mkdir -p -- "$out/share/licenses/ryoni/app" "$out/share/icons/hicolor/scalable/apps"
cp -- "$here/app/packaging/THIRD-PARTY-NOTICES" "$here/app/packaging/LICENSE.apache-2.0" "$out/share/licenses/ryoni/app/"
cp -- "$here/app/packaging/dev.ryoku.oni.svg" "$out/share/icons/hicolor/scalable/apps/ryoni.svg"
find "$here/vendor" -type f \( -name 'LICENSE*' -o -name 'COPYING*' -o -name 'NOTICE*' \) -print | while IFS= read -r license; do
    relative=${license#"$here/vendor/"}
    destination="$out/share/licenses/ryoni/core/$relative"
    mkdir -p -- "$(dirname -- "$destination")"
    cp -- "$license" "$destination"
done
cp -R -- "$here/lib/i18n/catalog" "$out/share/ryoni/i18n"
cp -R -- "$here/knowledge" "$out/share/ryoni/knowledge"
printf 'Built payload: %s\n' "$out"
