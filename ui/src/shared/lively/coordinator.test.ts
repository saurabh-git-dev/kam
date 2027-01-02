import { afterEach, beforeAll, describe, expect, it, vi } from "vitest"
import { cooldownMs, livelyNow, react, resetReactions, setLively } from "./coordinator"

/** A reaction that plays until `finish` is called. */
function later() {
    const reaction = { finish: () => {}, play: () => played }
    const played = new Promise<void>((done) => (reaction.finish = done))
    return reaction
}

beforeAll(() => {
    // jsdom has no Web Animations; without them the mark stays still and nothing reacts.
    Object.defineProperty(Element.prototype, "animate", { value: () => {}, configurable: true })
    setLively({ on: true, calm: false })
})

afterEach(() => {
    resetReactions()
    setLively({ on: true, calm: false })
    vi.restoreAllMocks()
})

describe("react", () => {
    it("plays one reaction at a time and drops the others", async () => {
        const first = later()
        const second = vi.fn(() => Promise.resolve())
        const playing = react("inbox", first.play, { now: 0 })
        expect(await react("item-done", second, { now: 0 })).toBe(false)
        expect(second).not.toHaveBeenCalled()
        first.finish()
        expect(await playing).toBe(true)
        expect(await react("item-done", second, { now: 0 })).toBe(true)
    })

    it("plays a reaction that waits after the one on screen", async () => {
        const first = later()
        const second = vi.fn(() => Promise.resolve())
        const playing = react("item-done", first.play, { now: 0 })
        const waiting = react("save-failed", second, { now: 0, waits: true })
        expect(second).not.toHaveBeenCalled()
        first.finish()
        await playing
        expect(await waiting).toBe(true)
        expect(second).toHaveBeenCalledOnce()
    })

    it("plays the same reaction at most once a minute", async () => {
        const play = vi.fn(() => Promise.resolve())
        expect(await react("inbox", play, { now: 1000 })).toBe(true)
        expect(await react("inbox", play, { now: 1000 + cooldownMs - 1 })).toBe(false)
        expect(await react("search-empty", play, { now: 1000 + cooldownMs - 1 })).toBe(true)
        expect(await react("inbox", play, { now: 1000 + cooldownMs })).toBe(true)
        expect(play).toHaveBeenCalledTimes(3)
    })

    it("plays nothing when the person turned the mark off", async () => {
        setLively({ on: false, calm: false })
        const play = vi.fn(() => Promise.resolve())
        expect(await react("inbox", play)).toBe(false)
        expect(play).not.toHaveBeenCalled()
        expect(livelyNow().on).toBe(false)
        expect(localStorage.getItem("kam.lively")).toBe("off")
    })

    it("plays nothing in a hidden tab", async () => {
        vi.spyOn(document, "hidden", "get").mockReturnValue(true)
        const play = vi.fn(() => Promise.resolve())
        expect(await react("inbox", play)).toBe(false)
        expect(play).not.toHaveBeenCalled()
    })
})

describe("reduced motion", () => {
    it("follows the person's own wish for less motion", () => {
        expect(livelyNow().calm).toBe(false)
        setLively({ on: true, calm: true })
        expect(livelyNow()).toEqual({ on: true, calm: true })
    })

    it("follows the device's setting", async () => {
        vi.resetModules()
        vi.stubGlobal("matchMedia", (query: string) => ({
            matches: query.includes("reduce"),
            addEventListener: () => {},
        }))
        const fresh = await import("./coordinator")
        expect(fresh.livelyNow().calm).toBe(true)
        vi.unstubAllGlobals()
    })
})
