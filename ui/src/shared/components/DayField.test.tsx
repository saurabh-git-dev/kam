import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { setDateSettings } from "../lib/dates"
import { DayField } from "./DayField"
import { TimeField } from "./TimeField"

afterEach(() => {
    setDateSettings({})
    vi.useRealTimers()
    vi.restoreAllMocks()
})

/** The option the list has active, which the keys start from; the search field of a long list names it. */
const activeOption = () => {
    const search = screen.getByRole("combobox", { hidden: true })
    return document.getElementById(search.getAttribute("aria-activedescendant")!)!.textContent
}

describe("The day and time fields of a form", () => {
    it("shows the day in the person's format, picks one in the calendar, and clears it", async () => {
        setDateSettings({ dateFormat: "iso" })
        const change = vi.fn()
        const clear = vi.fn()
        render(<DayField label="Until" value="2031-03-14" onChange={change} onClear={clear} />)
        await userEvent.click(screen.getByRole("button", { name: "Until: 2031-03-14" }))
        await userEvent.click(await screen.findByText("20"))
        expect(change).toHaveBeenCalledWith("2031-03-20")
        await userEvent.click(screen.getByRole("button", { name: "Clear until" }))
        expect(clear).toHaveBeenCalled()
    })

    it("shows a time in the person's clock, and keeps a time that is not on a quarter", async () => {
        setDateSettings({ timeFormat: "12h" })
        const change = vi.fn()
        render(<TimeField label="At" value="21:10" onChange={change} />)
        const field = screen.getByRole("button", { name: "At" })
        expect(field.textContent).toMatch(/^09:10\s?PM$/i)
        await userEvent.click(field)
        await userEvent.click(
            await screen.findByRole("option", { name: /^09:15\s?PM$/i, hidden: true }),
        )
        expect(change.mock.lastCall?.[0]).toBe("21:15")
    })

    it("opens the list at the chosen time, scrolled to the middle of the list", async () => {
        setDateSettings({ timeFormat: "24h" })
        // Rows 32 px tall in a list 200 px tall, as jsdom lays nothing out.
        vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function (
            this: HTMLElement,
        ) {
            const list = this.closest("[role=listbox]")
            const row = list ? [...list.children].indexOf(this) : -1
            const top = this.getAttribute("role") === "option" ? row * 32 - list!.scrollTop : 0
            const height = this.getAttribute("role") === "listbox" ? 200 : 32
            return { top, bottom: top + height, height } as DOMRect
        })
        render(<TimeField label="At" value="14:30" onChange={vi.fn()} />)
        await userEvent.click(screen.getByRole("button", { name: "At" }))
        await screen.findByRole("listbox", { hidden: true })
        expect(activeOption()).toBe("14:30")
        // 14:30 is the 59th quarter: its top at 58 × 32, less half of the 168 px left around it.
        expect(screen.getByRole("listbox", { hidden: true }).scrollTop).toBe(58 * 32 - 84)
    })

    it("opens the list at the quarter nearest now when no time is chosen", async () => {
        setDateSettings({ timeFormat: "24h" })
        vi.useFakeTimers({ toFake: ["Date"] })
        vi.setSystemTime(new Date(2031, 2, 14, 8, 53))
        render(<TimeField label="At" value="" onChange={vi.fn()} />)
        await userEvent.click(screen.getByRole("button", { name: "At" }))
        await screen.findByRole("listbox", { hidden: true })
        expect(activeOption()).toBe("09:00")
    })
})
