import assert from "node:assert/strict"
import test from "node:test"
import { firstSource, typedBefore } from "../src/features/projects/importForm.ts"

test("the form starts with the tracker of the last import", () => {
    assert.equal(firstSource(undefined), "linear")
    assert.equal(firstSource({ source: "github" }), "github")
})

test("fields are filled in only for the same tracker, and a token never is", () => {
    const last = {
        source: "github",
        inputs: { repository: "acme/web", api: "https://git.example.test/api/v3" },
    }
    assert.equal(typedBefore(last, "github", "repository"), "acme/web")
    assert.equal(typedBefore(last, "github", "api"), "https://git.example.test/api/v3")
    assert.equal(typedBefore(last, "jira", "site"), undefined)
    assert.equal(typedBefore(last, "github", "token"), undefined)
    assert.equal(typedBefore({ source: "linear" }, "linear", "team"), undefined)
    assert.equal(typedBefore(undefined, "linear", "team"), undefined)
})
