#!/bin/sh
set -eu
here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
command -v python3 >/dev/null 2>&1 || { echo 'Ryoni uninstaller requires Python 3 (standard library only).' >&2; exit 1; }
if [ -f "$here/scripts/lifecycle.py" ]; then
    exec python3 "$here/scripts/lifecycle.py" uninstall --checkout "$here" "$@"
fi
exec python3 "$here/share/ryoni/lifecycle.py" uninstall --tools "$here/bin" "$@"
