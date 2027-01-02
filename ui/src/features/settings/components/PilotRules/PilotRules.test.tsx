import type { Rules } from "@kam/api"
import { fireEvent, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { pilotApi } from "../../../../shared/api/hooks/pilot"
import { renderPage } from "../../../integrations/components/testing"
import { PilotRules } from "."

const rules: Rules = {
    places: [
        { surface: "comment", place: "Comments", off: false },
        { surface: "chat", place: "Pilot chat", off: false },
        { surface: "slack", place: "Slack", off: true },
    ],
    highestMode: "act",
    memory: true,
    memoryLimit: 200,
    sessionsAtOnce: 15,
    subSessions: 5,
    advisorAtOnce: 3,
    answerMinutes: 10,
    collectorMinutes: 15,
    helperTokens: 2000000,
    answerLookups: 15,
    subSessionLookups: 150,
    answerTokens: 4000000,
    subSessionMinutes: 30,
    progressMinutes: 5,
    waitingMessages: 10,
    sessionGapHours: 12,
    postRetryMinutes: 5,
    restartResumeMinutes: 5,
    createCardHours: 6,
    cardHours: 24,
    cardRefreshMinutes: 15,
    nearbyExchanges: 3,
    nearbyHours: 24,
}

afterEach(() => vi.restoreAllMocks())

describe("Pilot's places and limits", () => {
    it("turns a place off with the others kept, and saves the limits together", async () => {
        vi.spyOn(pilotApi, "pilotRules").mockResolvedValue(rules)
        const save = vi.spyOn(pilotApi, "savePilotRules").mockResolvedValue()
        renderPage(<PilotRules />)
        expect(await screen.findByText("Pilot chat")).toBeTruthy()
        await userEvent.click(screen.getByRole("switch", { name: /Comments/ }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({
                body: { setPlaces: true, placesOff: ["comment", "slack"] },
            }),
        )
        fireEvent.change(screen.getByLabelText(/Sub sessions at once/), { target: { value: "2" } })
        fireEvent.click(screen.getAllByRole("button", { name: "Save changes" })[0])
        await waitFor(() =>
            expect(save).toHaveBeenLastCalledWith({
                body: {
                    sessionsAtOnce: 15,
                    subSessions: 2,
                    advisorAtOnce: 3,
                    answerMinutes: 10,
                    collectorMinutes: 15,
                    helperTokens: 2000000,
                    answerLookups: 15,
                    answerTokens: 4000000,
                    subSessionMinutes: 30,
                    subSessionLookups: 150,
                    progressMinutes: 5,
                },
            }),
        )
        await userEvent.click(screen.getByRole("switch", { name: /Pilot remembers/ }))
        await waitFor(() => expect(save).toHaveBeenLastCalledWith({ body: { memory: false } }))
    })

    it("explains every setting in a guide", async () => {
        vi.spyOn(pilotApi, "pilotRules").mockResolvedValue(rules)
        renderPage(<PilotRules />)
        // Each limit of the page is in the guide under the name it has there, without what it adds after a comma
        // or in brackets.
        const names = (await screen.findAllByRole("spinbutton")).map((field) =>
            (field.closest("label")?.textContent ?? "").replace(/[,(].*$/, "").trim(),
        )
        await userEvent.click(screen.getByRole("button", { name: "Guide" }))
        const guide = await screen.findByRole("dialog", { hidden: true })
        expect(guide.textContent).toContain("Guide to places and limits")
        expect(names.length).toBeGreaterThan(5)
        for (const name of names) expect(guide.textContent).toContain(name)
    })
})
