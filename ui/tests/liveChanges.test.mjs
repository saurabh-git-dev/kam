import assert from "node:assert/strict"
import test from "node:test"
import { chimeAt, describeChange } from "../src/features/board/liveChanges.ts"

const change = (part) => ({
    id: 1,
    itemId: "a",
    number: 1,
    field: "state",
    at: "",
    actorName: "Kai",
    mentionsMe: false,
    newValue: "",
    ...part,
})

test("the open item says what changed in a few words", () => {
    assert.equal(describeChange(change({ field: "comment" })), "New comment by Kai")
    assert.equal(
        describeChange(change({ field: "comment", mentionsMe: true })),
        "Kai mentioned you",
    )
    assert.equal(describeChange(change({ newValue: "Done" })), "Status changed to Done by Kai")
    assert.equal(describeChange(change({ field: "due date" })), "Kai changed the due date")
    assert.equal(
        describeChange(change({ field: "something new", actorName: "" })),
        "Someone changed this item",
    )
})

test("the chime plays at most once per interval, and what comes meanwhile waits for one chime", () => {
    const minute = 60_000
    assert.equal(chimeAt(10 * minute, 0, 5), 10 * minute)
    assert.equal(chimeAt(10 * minute, 4 * minute, 5), 10 * minute)
    assert.equal(chimeAt(10 * minute, 8 * minute, 5), 13 * minute)
    assert.equal(chimeAt(10 * minute, 9.5 * minute, 1), 10.5 * minute)
})

test("a changed card says who changed it last, and how often", async () => {
    const { unreadByItem, cardLine } = await import("../src/features/board/liveChanges.ts")
    const items = unreadByItem([
        change({ id: 3 }),
        change({ id: 5, actorName: "Mia" }),
        change({ id: 4, itemId: "b" }),
    ])
    assert.equal(cardLine(items.get("a")), "2 updates · latest by Mia")
    assert.equal(cardLine(items.get("b")), "New update by Kai")
})
