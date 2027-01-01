import { fireEvent, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { remindersApi } from "../../shared/api/hooks/reminders"
import { Reminders } from "./Reminders"
import { lists, reminder, show } from "./testing"

const pill = (name: string) => screen.getByRole("button", { name, hidden: true })
const value = (label: string) =>
    (screen.getByLabelText(label) as HTMLInputElement | HTMLTextAreaElement).value

afterEach(() => vi.restoreAllMocks())

describe("The reminder templates", () => {
    it("starts empty with templates, and a template fills the dialog", async () => {
        lists([])
        show(<Reminders workspace="acme" />)
        await userEvent.click(await screen.findByRole("button", { name: /Weekly team digest/ }))
        expect((screen.getByLabelText("Title") as HTMLInputElement).value).toBe(
            "Weekly team digest",
        )
        expect(screen.getByLabelText("What Pilot should do")).toBeTruthy()
    })

    it("offers the templates first in a new reminder, and each pick replaces the whole draft", async () => {
        lists([reminder()])
        const preview = vi.spyOn(remindersApi, "previewReminder").mockResolvedValue({
            words: "Mondays at 10:00",
            zone: "UTC",
            next: [],
        })
        show(<Reminders workspace="acme" />)
        await userEvent.click(await screen.findByRole("button", { name: "New reminder" }))
        const pressed = (name: string) => pill(name).getAttribute("aria-pressed")
        expect(
            screen.getByRole("group", { name: "Start from a template", hidden: true }),
        ).toBeTruthy()
        expect(pressed("No template")).toBe("true")
        expect(pressed("Note")).toBe("true")

        fireEvent.click(pill("Stalled items"))
        expect(pressed("No template")).toBe("false")
        expect(pressed("Stalled items")).toBe("true")
        expect(pressed("Pilot")).toBe("true")
        expect(value("Title")).toBe("Stalled items")
        expect(value("What Pilot should do")).toContain("did not change")
        fireEvent.click(pill("Next"))
        await waitFor(() =>
            expect(preview.mock.lastCall?.[0]).toEqual({
                body: expect.objectContaining({
                    schedule: { kind: "week", at: "10:00", days: [1] },
                }),
            }),
        )
        fireEvent.click(pill("Monthly"))
        fireEvent.change(screen.getByLabelText(/^Until/), { target: { value: "2030-01-31" } })
        fireEvent.click(pill("Back"))

        fireEvent.click(pill("My work today"))
        expect(pressed("Stalled items")).toBe("false")
        expect(value("Title")).toBe("My work today")
        expect(value("What Pilot should do")).toContain("due today")
        fireEvent.click(pill("Next"))
        await waitFor(() =>
            expect(preview.mock.lastCall?.[0]).toEqual({
                body: expect.objectContaining({
                    schedule: { kind: "week", at: "08:30", days: [1, 2, 3, 4, 5] },
                    endsOn: "",
                }),
            }),
        )
        fireEvent.click(pill("Back"))

        fireEvent.click(pill("No template"))
        expect(pressed("No template")).toBe("true")
        expect(pressed("Note")).toBe("true")
        expect(value("Title")).toBe("")
        expect(value("Text")).toBe("")
    })

    it("offers no templates when editing", async () => {
        lists([reminder()])
        show(<Reminders workspace="acme" />)
        await userEvent.click(await screen.findByRole("button", { name: "Edit" }))
        expect(screen.getByLabelText("Title")).toBeTruthy()
        expect(screen.queryByText("Start from a template")).toBeNull()
        expect(screen.queryByRole("button", { name: "No template", hidden: true })).toBeNull()
    })
})
