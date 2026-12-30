# NOTICE

This repository ships files under different licenses (MIT, HMSL 2.0 and
Apache 2.0). Please respect each of them when redistributing.

## 1. Original code (MIT License)

All Go source code in this repository — `openccudata.go`, the tests, the
`script/` helpers and the build/CI configuration — is original work and
licensed under the [MIT License](./LICENSE).

## 2. Extracted data artifacts (eQ-3 Homematic Software License)

The files under `data/` are copied unchanged from the
[openccu-data](https://github.com/SukramJ/openccu-data) release named by
`SnapshotVersion`. Except where noted below, they are derivative works generated from
[OpenCCU-Base](https://github.com/OpenCCU/OpenCCU-Base), the base of the
OpenCCU firmware with components of eQ-3 AG, and from compatible distributions such as
[OpenCCU](https://github.com/OpenCCU/OpenCCU).

Specifically these files:

- `data/easymode_extract.json.gz`
- `data/translation_extract.json.gz`
- `data/device_semantics.json` _(curated, MIT)_
- `data/feature_catalog.json` _(curated catalog, MIT)_
- `data/diagnosis_catalog.json`, `data/redaction_rules.json`, `data/diagnosis_fixtures/**/*.json` _(curated CCU diagnosis contract, MIT)_
- `data/translation_custom/*.json` _(curated additions, MIT)_
- `data/profiles/*.json.gz` (+ `_receiver_type_aliases.json`)
- `data/device_images/250/**/*.png` _(except the images of homebrew devices, see below)_

are obtained by parsing TCL configuration and JavaScript translation files
under `www/` of OpenCCU-Base; the device images are unmodified byte-for-byte
copies from `www/config/img/devices/250/` of OpenCCU-Base. They retain the
licensing of the original upstream sources. Per OpenCCU-Base's
`licenses/licenses.md`, files are published under the "Homematic Software
License" version 2.0 (HMSL 2.0) unless stated otherwise. The same file lists
`src/webui`, which is installed to `www`, as Apache 2.0 "if not stated
otherwise"; it has no entry for `www/` itself. openccu-data therefore treats the
extracted artifacts as HMSL 2.0, and so does this module.

Its text is in [`licenses/HMSL-2.0.txt`](./licenses/HMSL-2.0.txt), unchanged
from OpenCCU-Base's `licenses/HMSL2.txt`. Whoever receives or uses a copy of
these files is bound by it, and whoever passes a copy on has to bind the
recipient to it and to leave its text in place.

The images of the homebrew (HB) devices, `data/device_images/250/hb-*.png`, are a
separate case:

- `hb-lc-bl2-rd.png` and `hb-cdl-6.png` are copies from OpenCCU-Base, whose
  `licenses/licenses.md` puts them under the Apache License 2.0. Its text is in
  [`licenses/Apache-2.0.txt`](./licenses/Apache-2.0.txt).
- All others are drawings made for openccu-data and released under the MIT
  License. The images the WebUI shows for these devices are under licenses of
  Icons8 and Flaticon and are **not** part of this module.

The `translation_custom/` files, `device_semantics.json`, `feature_catalog.json` and the CCU diagnosis
contract (`diagnosis_catalog.json`, `redaction_rules.json`,
`diagnosis_fixtures/`) are the exceptions inside the data tree: they contain
hand-curated translation overrides, device semantics, the backend feature catalog and the
diagnosis catalogue authored by the openccu-data maintainers (not
extracted from OpenCCU-Base) and are released under the MIT License together
with the rest of the code.

## Trademarks

"Homematic" and "HomematicIP" are trademarks of eQ-3 AG. This project is not
affiliated with or endorsed by eQ-3 AG.
