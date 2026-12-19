// The generated API client (@kam/api) says the same as docs/openapi.json (ATL-225). This is the check that needs no
// Java; pnpm --filter @kam/api check compares every file.
import assert from "node:assert/strict"
import test from "node:test"
import { createHash } from "node:crypto"
import { readdirSync, readFileSync } from "node:fs"

const text = readFileSync(new URL("../../docs/openapi.json", import.meta.url), "utf8")
const doc = JSON.parse(text)
const apis = new URL("../packages/api/src/generated/apis/", import.meta.url)
const code = readdirSync(apis)
    .filter((name) => name.endsWith("Api.ts"))
    .map((name) => readFileSync(new URL(name, apis), "utf8"))
    .join("\n")

test("The client has a call for every operation of the API, and no other", () => {
    const operations = Object.values(doc.paths).flatMap((methods) =>
        Object.values(methods).map((one) => one.operationId),
    )
    const calls = [...code.matchAll(/^ {4}async (\w+)\(/gm)]
        .map((match) => match[1])
        .filter((name) => !name.endsWith("Raw") && !name.endsWith("RequestOpts"))
    assert.deepEqual(calls.toSorted(), operations.toSorted())
})

test("Every type of the API with fields has a model in the client", () => {
    const models = new URL("../packages/api/src/generated/models/", import.meta.url)
    const names = new Set(readdirSync(models).map((name) => name.replace(/\.ts$/, "")))
    // An object without fields, such as ChatQuiet, is a plain object in the client.
    const missing = Object.entries(doc.components.schemas)
        .filter(
            ([name, schema]) =>
                Object.keys(schema.properties ?? { any: 1 }).length &&
                !names.has(name) &&
                !names.has("Model" + name),
        )
        .map(([name]) => name)
    assert.deepEqual(missing, [])
})

test("The client was generated from the description as it is now", () => {
    const made = readFileSync(
        new URL("../packages/api/src/generated/openapi.sha256", import.meta.url),
        "utf8",
    ).trim()
    const now = createHash("sha256").update(text.replace(/\r\n/g, "\n")).digest("hex")
    assert.equal(
        made,
        now,
        "docs/openapi.json changed since the client was made: run pnpm --filter @kam/api generate",
    )
})
