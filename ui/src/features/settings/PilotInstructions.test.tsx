import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import type { InstructionsAnswer } from "@kam/api"
import { pilotApi } from "../../shared/api/hooks/pilot"
import { renderPage } from "../integrations/components/testing"
import { PilotInstructions } from "./PilotInstructions"

const answer = (change: Partial<InstructionsAnswer> = {}) =>
    ({
        sessions: "",
        summaries: "",
        most: 4000,
        rules: [{ name: "chat", text: "Never share a password." }],
        ...change,
    }) as InstructionsAnswer

afterEach(() => vi.restoreAllMocks())

describe("Pilot's instructions", () => {
    it("says first that there are none, and keeps the fixed rules closed", async () => {
        vi.spyOn(pilotApi, "instructions").mockResolvedValue(answer())
        renderPage(<PilotInstructions />)
        expect(await screen.findByText("No instructions yet")).toBeTruthy()
        expect(screen.queryByText("Never share a password.")).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Fixed rules" }))
        expect(screen.getByText("Never share a password.")).toBeTruthy()
    })

    it("saves what was written and says that Pilot uses it", async () => {
        vi.spyOn(pilotApi, "instructions").mockResolvedValue(answer({ sessions: "Be short." }))
        const save = vi.spyOn(pilotApi, "saveInstructions").mockResolvedValue()
        renderPage(<PilotInstructions />)
        expect(await screen.findByText("Pilot uses your instructions")).toBeTruthy()
        const button = screen.getByRole("button", { name: "Save instructions" })
        expect(button).toHaveProperty("disabled", true)
        await userEvent.type(screen.getByRole("textbox", { name: /^For summaries/ }), "Say who.")
        await userEvent.click(button)
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith(
                { body: { sessions: "Be short.", summaries: "Say who." } },
                expect.anything(),
            ),
        )
    })
})
