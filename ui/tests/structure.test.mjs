// Says where code belongs, so the folders stay tidy. See ui/README.md.
import test from "node:test"
import assert from "node:assert/strict"
import { readdirSync, readFileSync } from "node:fs"
import { dirname, join, posix } from "node:path"
import { fileURLToPath } from "node:url"

const src = fileURLToPath(new URL("../src", import.meta.url))
const files = readdirSync(src, { recursive: true, withFileTypes: true })
    .filter((one) => one.isFile())
    .map((one) =>
        join(one.parentPath, one.name)
            .slice(src.length + 1)
            .replaceAll("\\", "/"),
    )

test("Every file is in app, in a feature, in shared or in a provider", () => {
    assert.deepEqual(
        files.filter(
            (file) =>
                !/^(app\/|features\/[^/]+\/|shared\/[^/]+\/|providers\/registry(\.test)?\.ts$|providers\/[^/]+\/[^/]+\/)/.test(
                    file,
                ),
        ),
        [],
    )
})

test("Shared code does not know the features, features do not know the app, and providers know only themselves", () => {
    const wrong = []
    for (const file of files.filter((one) => /\.(tsx?|mjs)$/.test(one)))
        for (const [, path] of readFileSync(join(src, file), "utf8").matchAll(
            /(?:from|import)\s*\(?\s*["'](\.[^"']+)["']/g,
        )) {
            const to = posix.join(dirname(file).replaceAll("\\", "/"), path)
            if (to.startsWith("app/") && !file.startsWith("app/")) wrong.push(file + " uses " + to)
            if (to.startsWith("features/") && file.startsWith("shared/"))
                wrong.push(file + " uses " + to)
            // A provider (providers/<point>/<vendor>) knows only its own folder, the registry's types and shared.
            const own = /^providers\/[^/]+\/[^/]+\//.exec(file)?.[0]
            if (
                own &&
                !to.startsWith(own) &&
                to !== "providers/registry" &&
                !to.startsWith("shared/")
            )
                wrong.push(file + " uses " + to)
        }
    assert.deepEqual(wrong, [])
})
