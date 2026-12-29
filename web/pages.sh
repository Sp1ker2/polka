#!/bin/sh
# Builds the version that works without a server into web/dist-pages: the same
# pages, and the search engine as WebAssembly with its files next to it.
set -eu
cd "$(dirname "$0")"
go=${GO:-go}
files=$(mktemp -d)
trap 'rm -rf "$files"' EXIT
(
  cd ../search
  GOOS=js GOARCH=wasm $go build -trimpath -ldflags="-s -w" -o "$files/polka.wasm" ./cmd/browser
  $go run ./cmd/pack -books ../data -to "$files"
  cp "$($go env GOROOT)/lib/wasm/wasm_exec.js" "$files/"
)
gzip -9n "$files/polka.wasm"
# A new engine lives in a new folder, so old and new files never meet.
engine=engine-$(cat "$files"/*.gz "$files"/text/*.gz | shasum -a 256 | cut -c1-12)
VITE_DEMO=1 VITE_ENGINE=$engine npm run build
mkdir "dist-pages/$engine"
cp -R "$files"/. "dist-pages/$engine/"
cp dist-pages/index.html dist-pages/404.html # any address opens the site
du -sh dist-pages
