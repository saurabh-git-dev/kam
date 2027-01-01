import { describe, expect, it } from "vitest"
import { imageTypes, pdfTypes, readsAny, withReads } from "./model"

const word = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

describe("what a model reads", () => {
    const reads = [
        { types: ["image/png", "image/webp"], maxSize: 15_700_000 },
        { types: pdfTypes, maxPages: 600 },
        { types: [word], maxSize: 50_000_000 },
    ]

    it("turns a kind off and keeps the others with their limits", () => {
        expect(withReads(reads, imageTypes, false)).toEqual(reads.slice(1))
        expect(withReads(reads, pdfTypes, false)).toEqual([reads[0], reads[2]])
    })

    it("turns a kind on without limits", () => {
        const text = withReads(withReads(reads, imageTypes, false), pdfTypes, false)
        expect(readsAny(text, imageTypes) || readsAny(text, pdfTypes)).toBe(false)
        expect(withReads(text, imageTypes, true)).toEqual([reads[2], { types: imageTypes }])
    })

    it("takes only the types of a kind out of an entry that has more", () => {
        expect(withReads([{ types: ["image/png", word], maxSize: 5 }], imageTypes, false)).toEqual([
            { types: [word], maxSize: 5 },
        ])
    })
})
