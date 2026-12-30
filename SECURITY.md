# Security policy

## Supported versions

Only the latest release of `sukramj.dev/go-openccu-data` receives fixes. The module
is v0.x: consumers pin an exact version.

## Reporting a vulnerability

Report it privately through GitHub's private vulnerability reporting:
<https://github.com/SukramJ/go-openccu-data/security/advisories/new>.
Do not open a public issue. Include the version (the module's and
`SnapshotVersion`), and the workflow, script or file concerned with the steps
that reproduce it.

## Scope

The module is embedded data and takes no input at run time, so the scope is
its delivery and what the data can do in a consumer: the workflows and the
script that regenerate the snapshot and release it, a snapshot that does not
match the openccu-data release it names, a redaction rule that leaves a
secret in a public report, and a text or image that is harmful where a
consumer shows it.

Out of scope: the CCU firmware the extracts come from, and how a consumer
decodes and uses the data. The documents are made and validated in
[openccu-data](https://github.com/SukramJ/openccu-data); an error in them
without a security effect is an ordinary issue there.
