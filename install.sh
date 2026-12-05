#!/bin/sh
set -eu
cd "$(dirname -- "$0")"
app_id=dev.ryoku.rashin.v2
libexec="$HOME/.local/libexec/ryoku"
data="${XDG_DATA_HOME:-$HOME/.local/share}"
mkdir -p "$libexec" "$data/applications"
install -Dm644 assets/rashin-v2.svg "$data/icons/hicolor/scalable/apps/$app_id.svg"
staging=$(mktemp "$libexec/.rashin-v2.XXXXXX")
trap 'rm -f -- "$staging"' EXIT
install -m755 build/rashin-v2 "$staging"
mv -f -- "$staging" "$libexec/rashin-v2"
cat > "$data/applications/$app_id.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Rashin v2
Comment=Rashin desktop with Wails
Exec="$libexec/rashin-v2"
Icon=$app_id
Terminal=false
Categories=Development;
StartupWMClass=$app_id
DESKTOP
