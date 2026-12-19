// The first screen stays small: the entry chunk and what it imports at once, read from the build's manifest.
// Run after `pnpm build`; without a build there is nothing to measure.
import test from "node:test"
import assert from "node:assert/strict"
import { existsSync, readFileSync, statSync } from "node:fs"
import { fileURLToPath } from "node:url"

const dist = fileURLToPath(new URL("../../internal/platform/web/dist/", import.meta.url))
const manifestPath = dist + ".vite/manifest.json"
// ATL-234: 1,256 kB before P1, 958 kB after it, 1,029 kB with Vite 8, 504 kB after P10 made the pages, the API
// client and the components load as they are used.
const limit = 600 * 1024

test(
    "The entry and its static imports stay under the limit",
    { skip: !existsSync(manifestPath) && "no build" },
    () => {
        const manifest = JSON.parse(readFileSync(manifestPath, "utf8"))
        const entry = Object.keys(manifest).find((key) => manifest[key].isEntry)
        const loaded = new Set()
        const walk = (key) => {
            if (loaded.has(key)) return
            loaded.add(key)
            for (const one of manifest[key].imports ?? []) walk(one)
        }
        walk(entry)
        const size = [...loaded].reduce(
            (sum, key) => sum + statSync(dist + manifest[key].file).size,
            0,
        )
        assert.ok(
            size <= limit,
            `the first screen loads ${Math.round(size / 1024)} kB of script; the limit is ${limit / 1024} kB`,
        )
    },
)
