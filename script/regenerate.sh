#!/bin/bash
# Regenerate the embedded data snapshot from an openccu-data checkout.
#
# Usage: script/regenerate.sh <path-to-openccu-data-checkout>
#
# Copies the distributed artifacts into data/ and stamps
# SnapshotVersion in openccudata.go from the checkout's const.py.
# Run by the regenerate-on-data-release workflow on every openccu-data
# release; usable locally for development snapshots.
set -euo pipefail

SRC="${1:?usage: script/regenerate.sh <openccu-data-checkout>}"
DATA_SRC="$SRC/openccu_data/data"
[ -d "$DATA_SRC" ] || { echo "not an openccu-data checkout: $SRC" >&2; exit 1; }

ROOT="$(cd "$(dirname "$0")/.." && pwd)"

# Everything is checked before the committed snapshot is touched.
VERSION="$(sed -n 's/^VERSION: Final = "\(.*\)"$/\1/p' "$SRC/openccu_data/const.py")"
[ -n "$VERSION" ] || { echo "could not read VERSION from const.py" >&2; exit 1; }
[[ "$VERSION" =~ ^[0-9]{4}\.[0-9]{1,2}\.[0-9]{1,3}$ ]] || { echo "not a release version in const.py: $VERSION" >&2; exit 1; }
# cp follows a symbolic link, so the snapshot would hold whatever it names.
OTHER="$(find "$DATA_SRC" ! -type f ! -type d)"
[ -z "$OTHER" ] || { echo "not a regular file in openccu-data: $OTHER" >&2; exit 1; }

# The new snapshot is built beside the old one, which it replaces when it is
# complete.
NEW="$ROOT/data.new"
trap 'rm -rf "$NEW"' EXIT
rm -rf "$NEW"
mkdir -p "$NEW/profiles" "$NEW/translation_custom"
cp "$DATA_SRC/translation_extract.json.gz" "$NEW/"
cp "$DATA_SRC/easymode_extract.json.gz" "$NEW/"
cp "$DATA_SRC/device_semantics.json" "$NEW/"
cp "$DATA_SRC/feature_catalog.json" "$NEW/"
# The CCU diagnosis contract (openccu-loom ADR 0098): catalogue, redaction
# rules and the shared fixtures, kept in their <kind>/ subdirectories.
for f in diagnosis_catalog.json redaction_rules.json; do
	[ -f "$DATA_SRC/$f" ] || { echo "missing in openccu-data: $f" >&2; exit 1; }
	cp "$DATA_SRC/$f" "$NEW/"
done
[ -d "$DATA_SRC/diagnosis_fixtures" ] || { echo "missing in openccu-data: diagnosis_fixtures/" >&2; exit 1; }
cp -R "$DATA_SRC/diagnosis_fixtures" "$NEW/"
cp "$DATA_SRC"/profiles/*.json.gz "$NEW/profiles/"
cp "$DATA_SRC/profiles/_receiver_type_aliases.json" "$NEW/profiles/"
cp "$DATA_SRC"/translation_custom/*.json "$NEW/translation_custom/"
# Device images keep their subdirectories (device_icons references coupling/<name>.png).
cp -R "$DATA_SRC/device_images" "$NEW/"
rm -rf "$ROOT/data"
mv "$NEW" "$ROOT/data"

sed -i.bak "s/^const SnapshotVersion = \".*\"$/const SnapshotVersion = \"$VERSION\"/" "$ROOT/openccudata.go"
rm -f "$ROOT/openccudata.go.bak"

echo "snapshot regenerated from openccu-data $VERSION"
