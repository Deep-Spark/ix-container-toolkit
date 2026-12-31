#!/bin/bash
# Stock makeself rejects unknown flags (e.g. --uninstall) before invoking the
# embedded installer. Iluvatar makeself forwards them. Patch the generated .run
# header so --install / --uninstall reach pkg_installer.sh either way.
#
# Must keep the same header line count: makeself locates the payload with
# `head -n $SKIP`.
set -euo pipefail

RUN_FILE="${1:?usage: $0 <package.run>}"

if ! grep -q 'echo Unrecognized flag : "$1"' "$RUN_FILE" 2>/dev/null; then
	# Already forwards unknown args (e.g. Makeself 2.3.0-iluvatar), or not stock.
	exit 0
fi

if grep -aFq -- '--install|--uninstall)' "$RUN_FILE"; then
	exit 0
fi

python3 - "$RUN_FILE" <<'PY'
import sys

path = sys.argv[1]
with open(path, "rb") as f:
    data = f.read()

magic = data.find(b"\x1f\x8b")
if magic < 0:
    sys.exit("error: gzip payload not found in %s" % path)

header, payload = data[:magic], data[magic:]
# Same number of lines as stock makeself's Unrecognized-flag block.
old = (
    b"    -*)\n"
    b'\techo Unrecognized flag : "$1" >&2\n'
    b"\tMS_Help\n"
    b"\texit 1\n"
    b"\t;;\n"
)
new = (
    b"    --install|--uninstall)\n"
    b"\tbreak ;;\n"
    b"    -*)\n"
    b'\techo Unrecognized flag : "$1" >&2; MS_Help; exit 1\n'
    b"\t;;\n"
)
if old.count(b"\n") != new.count(b"\n"):
    sys.exit("error: patch must preserve header line count")
if old not in header:
    sys.exit("error: Unrecognized-flag block not found in %s header" % path)

header = header.replace(old, new, 1)
with open(path, "wb") as f:
    f.write(header)
    f.write(payload)
print("patched %s to forward --install/--uninstall" % path)
PY
