#!/usr/bin/env bash
#
# Technical (non-unit) smoke test of the TUI.
#
# It builds the binary, regenerates the fixture media tree, exercises the CLI
# list command against the real tree, then drives the Bubble Tea model headless
# through its panes. Invoked by `make test-gui`.

set -euo pipefail

cd "$(dirname "$0")/.."

echo "==> generating fixture media tree"
./gen_folder_structure.sh tests/data_dir >/dev/null

echo "==> building binary"
(cd src && go build -o ../bin/msh .)

echo "==> CLI: list movies from the fixture tree"
./bin/msh list --type movie --root tests/data_dir/movies

echo "==> CLI: list series from the fixture tree"
./bin/msh list --type serie --root tests/data_dir/series

echo "==> CLI: list music from the fixture tree"
./bin/msh list --type music --root tests/data_dir/music

echo "==> CLI: list documents from the fixture tree"
./bin/msh list --type document --root tests/data_dir/documents

echo "==> driving the TUI headless (pane navigation + metadata rendering)"
(cd src && go test ./ui -run TestTUI -count=1 -v)

echo "GUI smoke test OK"
