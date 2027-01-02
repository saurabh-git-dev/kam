import { render } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { CharacterSvg } from "./character-svg"
import { Critter } from "./critter"
import { playMood } from "./moods"

function made(calm: boolean) {
    const { container } = render(
        <span>
            <CharacterSvg id="t" size={24} flat={false} pupils />
        </span>,
    )
    return new Critter(container.firstElementChild as HTMLElement, 24, calm)
}

afterEach(() => vi.restoreAllMocks())

describe("Critter with reduced motion", () => {
    it("moves nothing but still changes its face", async () => {
        const animate = vi.fn(() => ({ finished: Promise.resolve(), cancel() {} }))
        Object.defineProperty(Element.prototype, "animate", { value: animate, configurable: true })
        const c = made(true)
        vi.useFakeTimers()
        const sad = playMood(c, "sad")
        await vi.runAllTimersAsync()
        await sad
        vi.useRealTimers()
        expect(animate).not.toHaveBeenCalled()
        expect(c.part("lean").style.transform).toBe("")
        expect(c.face).toBe("open")

        c.setFace("happy")
        expect(c.host.querySelector('[data-face="happy"]')!.getAttribute("opacity")).toBe("1")
        expect(c.host.querySelector('[data-face="open"]')!.getAttribute("opacity")).toBe("0")
    })

    it("hops with full motion", async () => {
        const animate = vi.fn(() => ({ finished: Promise.resolve(), cancel() {} }))
        Object.defineProperty(Element.prototype, "animate", { value: animate, configurable: true })
        const c = made(false)
        await c.hop()
        expect(animate.mock.calls.length).toBeGreaterThan(3)
    })
})
