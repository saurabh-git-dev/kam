// The product's name is written once, in src/shared/lib/product.ts: everything people see says productName, so the name changes in
// one place. Comments, names in code and the workspace's package names (@kam/api) may say it; strings and text may not.
import { test } from "node:test"
import assert from "node:assert/strict"
import { readFileSync, readdirSync } from "node:fs"
import { join } from "node:path"

const name = readFileSync("src/shared/lib/product.ts", "utf8").match(/productName = "([^"]+)"/)[1]
// The name as a word people read. Names of code that join it to more with . - _ or :, such as the kam.theme storage key, the kam-prose
// class or the kam:command-menu event, are not text.
const word = new RegExp(`(?<![A-Za-z._-])${name}(?![A-Za-z_:-]|\\.[A-Za-z])`)

function* sources(dir) {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
        const path = join(dir, entry.name)
        if (entry.isDirectory()) yield* sources(path)
        else if (/\.tsx?$/.test(entry.name) && !/\.(test|stories)\.tsx?$/.test(entry.name))
            yield path
    }
}

test("the product's name is written only in src/shared/lib/product.ts", () => {
    const found = []
    for (const file of sources("src")) {
        if (file.replaceAll("\\", "/") === "src/shared/lib/product.ts") continue
        const code = readFileSync(file, "utf8")
            .replace(/\/\*[\s\S]*?\*\//g, "")
            .replace(/^\s*\/\/.*$/gm, "")
            .replace(/@[a-z]+\/[\w./-]+/g, "")
        if (word.test(code)) found.push(file)
    }
    assert.deepEqual(found, [], "write productName from src/shared/lib/product.ts instead")
})
