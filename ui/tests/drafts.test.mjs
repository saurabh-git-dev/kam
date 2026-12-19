import assert from "node:assert/strict"
import test, { mock } from "node:test"

globalThis.localStorage = new Proxy(
    {},
    {
        get: (all, name) =>
            ({
                getItem: (key) => all[key] ?? null,
                setItem: (key, value) => {
                    all[key] = value
                },
                removeItem: (key) => {
                    delete all[key]
                },
            })[name] ?? all[name],
    },
)
const { draftsOf, dropOldDrafts, keepDraft, readDraft } =
    await import("../src/shared/lib/drafts.ts")

test("text with a time limit is gone after it, and other drafts stay", () => {
    mock.timers.enable({ apis: ["Date"], now: 1_000_000 })
    localStorage.setItem("kam.theme", "dark")
    keepDraft("me:item:reply:7", { text: "Half an answer" }, 5)
    keepDraft("me:description", { text: "Stays until it is saved" })
    mock.timers.setTime(1_000_000 + 4 * 60_000)
    dropOldDrafts()
    assert.equal(readDraft("me:item:reply:7").text, "Half an answer")
    assert.deepEqual(draftsOf("me:item:reply:"), ["7"])
    mock.timers.setTime(1_000_000 + 5 * 60_000 + 1)
    assert.equal(readDraft("me:item:reply:7"), null)
    assert.deepEqual(draftsOf("me:item:reply:"), [])
    dropOldDrafts()
    assert.deepEqual(Object.keys(localStorage), ["kam.theme", "kam.draft:me:description"])
    mock.timers.reset()
})
