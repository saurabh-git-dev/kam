import { act, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { secondsText, setDateZone, timeText } from "../lib/dates"
import { DateText } from "./DateText"

const now = Date.parse("2026-06-10T12:00:00Z")
const ago = (minutes: number) => new Date(now - minutes * 60_000).toISOString()

beforeEach(() => {
    vi.useFakeTimers({ now })
    setDateZone("UTC")
})
afterEach(() => vi.useRealTimers())

describe("A time in a feed", () => {
    it("is relative for 59 minutes and shows its time from the 60th", () => {
        render(
            <>
                <DateText at={ago(59)} form="recent" />
                <DateText at={ago(60)} form="recent" />
            </>,
        )
        expect(screen.getByText("59 min ago")).toBeTruthy()
        expect(screen.getByText(timeText(ago(60)))).toBeTruthy()
    })

    it("moves on as the minutes pass", () => {
        render(<DateText at={ago(0.5)} form="recent" />)
        expect(screen.getByText("just now")).toBeTruthy()
        act(() => vi.advanceTimersByTime(10 * 60_000))
        expect(screen.getByText("10 min ago")).toBeTruthy()
    })

    it("shows the full date and time to the second on a click, and the short form on the next", () => {
        render(<DateText at={ago(10)} form="recent" />)
        const time = screen.getByRole("button", { name: "10 min ago" })
        fireEvent.click(time)
        expect(time.textContent).toBe(secondsText(ago(10)))
        expect(time.getAttribute("aria-pressed")).toBe("true")
        fireEvent.click(time)
        expect(time.textContent).toBe("10 min ago")
    })
})
