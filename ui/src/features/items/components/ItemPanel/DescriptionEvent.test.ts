import { describe, expect, it } from "vitest"
import { lineChanges } from "./DescriptionEvent"

describe("What changed in a description", () => {
    it("keeps the lines both have, and marks the added and removed ones", () => {
        expect(lineChanges("one\ntwo\nthree", "one\n2\nthree\nfour")).toEqual([
            { text: "one", change: "same" },
            { text: "2", change: "added" },
            { text: "two", change: "removed" },
            { text: "three", change: "same" },
            { text: "four", change: "added" },
        ])
    })

    it("treats an empty text as no lines", () => {
        expect(lineChanges("", "new")).toEqual([{ text: "new", change: "added" }])
    })
})
