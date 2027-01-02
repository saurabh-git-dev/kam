import { describe, expect, it } from "vitest"
import { applyLook, storedLook } from "./appearance"

describe("applyLook", () => {
    it("marks strong borders on the page and keeps them for the next load", () => {
        const root = document.createElement("html")
        applyLook({ borders: "strong" }, root)
        expect(root.dataset.borders).toBe("strong")
        expect(storedLook().borders).toBe("strong")
        applyLook({ borders: "soft" }, root)
        expect(root.dataset.borders).toBeUndefined()
    })
})
