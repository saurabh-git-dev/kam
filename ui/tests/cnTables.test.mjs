// The merge tables in the components package are compiled from its cn.config.mjs. After a change to the config,
// `pnpm --filter @kam/ui cn-tables` writes them again.
import test from "node:test"
import assert from "node:assert/strict"
import { mkdtempSync, readFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { fileURLToPath } from "node:url"
import { build } from "../packages/components/node_modules/cn/dist/build.js"

const components = fileURLToPath(new URL("../packages/components/", import.meta.url))

test("The merge tables match cn.config.mjs", async () => {
    const out = join(mkdtempSync(join(tmpdir(), "cn-")), "cnTables.ts")
    await build({ cwd: components, full: true, css: false, config: "cn.config.mjs", out })
    const committed = readFileSync(join(components, "src/lib/cnTables.ts"), "utf8")
    assert.equal(readFileSync(out, "utf8"), committed)
})
