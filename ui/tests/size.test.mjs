// Files stay small: at most 300 lines. The files listed here were larger when this limit came; each may only shrink,
// and leaves the list once it is under the limit. Lower a number when a file gets smaller, never raise it.
import test from "node:test"
import assert from "node:assert/strict"
import { readdirSync, readFileSync } from "node:fs"
import { join } from "node:path"
import { fileURLToPath } from "node:url"

const ui = fileURLToPath(new URL("..", import.meta.url))
const limit = 300
const larger = new Map([
    ["src/shared/editor/editor.css", 521],
    ["packages/components/src/shadcn.css", 629],
    ["src/shared/editor/EditorTools.tsx", 336],
    ["src/shared/editor/Markdown.tsx", 379],
    ["packages/components/src/work.tsx", 356],
    ["src/app/Workspace.tsx", 302],
])

function lines(folder) {
    return readdirSync(join(ui, folder), { recursive: true, withFileTypes: true })
        .filter((one) => one.isFile() && /\.(tsx?|css)$/.test(one.name))
        .map((one) => {
            const file = join(one.parentPath, one.name).slice(ui.length).replaceAll("\\", "/")
            return [file, readFileSync(join(ui, file), "utf8").split("\n").length]
        })
}

const files = [...lines("src"), ...lines("packages/components/src")]

test("No file grows past its size", () => {
    const over = files
        .filter(([file, count]) => count > (larger.get(file) ?? limit))
        .map(
            ([file, count]) =>
                file + ": " + count + " lines, at most " + (larger.get(file) ?? limit),
        )
    assert.deepEqual(over, [])
})

test("The list of larger files only holds files that are still larger", () => {
    const sizes = new Map(files)
    const stale = [...larger]
        .filter(([file, most]) => (sizes.get(file) ?? 0) < most)
        .map(
            ([file, most]) =>
                file + ": " + (sizes.get(file) ?? "gone") + " lines now, listed as " + most,
        )
    assert.deepEqual(stale, [])
})
