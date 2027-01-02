import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { setDateSettings } from "../lib/dates"
import { DayField } from "./DayField"
import { TimeField } from "./TimeField"

afterEach(() => setDateSettings({}))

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
})
