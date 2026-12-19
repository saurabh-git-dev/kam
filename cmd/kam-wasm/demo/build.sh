#!/bin/bash
# Builds the in-browser demo of kam (ATL-275) into cmd/kam-wasm/demo/out: the web app, kam's API compiled to wasm,
# PGlite and a ready database, all static, for the path given as the first argument (default /demo/).
#   bash cmd/kam-wasm/demo/build.sh /kam/demo/    # for https://<user>.github.io/kam/demo/
# Copy out/ to that path of the site, and out/404.html to the site's root, which sends deep links to the demo.
# Try it locally with: python cmd/kam-wasm/demo/serve.py 8090   (serves out/ at /demo/)
set -e
# Git Bash on Windows would turn /demo/ into a Windows path; every path below is written as E:/... there instead.
export MSYS_NO_PATHCONV=1
base=${1:-/demo/}
demo=$(cd "$(dirname "$0")" && (pwd -W 2>/dev/null || pwd))
root=$(cd "$demo/../../.." && (pwd -W 2>/dev/null || pwd))
out="$demo/out"
runtime="$out/runtime"
testdata=$(cd "$demo/../testdata" && (pwd -W 2>/dev/null || pwd))
goroot=$(go env GOROOT | tr '\\' '/')
tags=kamnoint,kamslim,nomsgpack
rm -rf "$out" && mkdir -p "$runtime/pglite"
[ -d "$demo/node_modules/@electric-sql/pglite-socket" ] || (cd "$demo" && npm ci --no-audit --no-fund)

# The server: pgconn imports os/user, which has no js code; the overlay adds a stub to GOROOT for this build only.
printf '{"Replace":{"%s/src/os/user/zz_wasm_stub.go":"%s/os_user_stub.go"}}' "$goroot" "$testdata" >"$testdata/overlay.json"
cd "$root"
go generate ./...
GOOS=js GOARCH=wasm go build -overlay="$testdata/overlay.json" -trimpath -ldflags="-s -w" -tags $tags \
    -o "$runtime/kam.wasm" ./cmd/kam-wasm
cp "$goroot/lib/wasm/wasm_exec.js" "$runtime/"

# The ready database: the same API, built natively, migrates and seeds PGlite in Node. The stamp names the
# migrations it has, so a visitor's older copy runs only the new ones.
seeder="$demo/node_modules/.kam-demo-seed$(go env GOEXE)"
go build -trimpath -tags $tags -o "$seeder" ./cmd/kam-wasm
(cd "$demo" && node makedb.mjs "$seeder" "$runtime/kam-demo.tar.gz")
stamp=$(find internal/database/migrations -type f | sort | xargs cat | sha256sum | cut -c1-16)
printf '{"stamp":"%s"}\n' "$stamp" >"$runtime/version.json"

# PGlite, from the demo's own package.
pglite="$demo/node_modules/@electric-sql/pglite/dist"
cp "$pglite"/*.js "$pglite"/pglite.wasm "$pglite"/pglite.data "$pglite"/initdb.wasm "$runtime/pglite/"
cp "$demo/web/worker.js" "$demo/web/boot.js" "$runtime/"
cp "$demo/web/sw.js" "$out/"

# The web app, unchanged but for its base; boot.js takes the place of its script tag and loads it.
(cd ui && pnpm exec vite build --base "$base" --outDir "$out" --emptyOutDir false)
python - "$out" "$base" <<'PY'
import re, sys
out, base = sys.argv[1], sys.argv[2]
html = open(f"{out}/index.html", encoding="utf-8").read()
html, n = re.subn(r'<script type="module" crossorigin src="([^"]+)"></script>',
                  rf'<script src="{base}runtime/boot.js" data-app="\1"></script>', html)
assert n == 1, "the app's script tag was not found"
open(f"{out}/index.html", "w", encoding="utf-8").write(html)
# GitHub Pages has no rewrites: the site's 404.html sends a deep link into the demo back to it, as ?to=.
open(f"{out}/404.html", "w", encoding="utf-8").write(f"""<!doctype html>
<meta charset="utf-8"><title>Not found</title>
<script>
const base = {base!r}
if (location.pathname.startsWith(base))
    location.replace(base + "?to=" + encodeURIComponent(location.pathname.slice(base.length) + location.search + location.hash))
</script>
<p>Not found.</p>
""")
PY
du -sh "$out"
