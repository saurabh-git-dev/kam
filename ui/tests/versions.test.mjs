import test from "node:test"
import assert from "node:assert/strict"
import { byVersion } from "../src/shared/files/versions.ts"

test("The newest version of a file counts, also when the first one was removed", () => {
    const groups = byVersion([
        { id: "b", versionOf: "a", version: 2 },
        { id: "x", versionOf: "x", version: 1 },
        { id: "d", versionOf: "a", version: 4 },
        { id: "old" },
    ])
    assert.deepEqual(
        groups.map((one) => [one.latest.id, one.earlier.map((file) => file.id)]),
        [
            ["d", ["b"]],
            ["x", []],
            ["old", []],
        ],
    )
})
