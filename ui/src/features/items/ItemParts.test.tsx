import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { PlanningPreview } from "./PlanningPreview"
import { CopyKey } from "./KeyButton"
import { Priority } from "./Priority"

describe("The small parts of work items", () => {
    it("names a priority for screen readers", () => {
        render(<Priority value="high" compact />)
        expect(screen.getByLabelText("High")).toBeTruthy()
    })

    it("copies an item's key", async () => {
        const write = vi.fn().mockResolvedValue(undefined)
        // jsdom has no Popover API, which the "copied" tip opens.
        Object.assign(HTMLElement.prototype, { showPopover: vi.fn(), hidePopover: vi.fn() })
        render(<CopyKey itemKey="ATL-7" />)
        Object.assign(navigator, { clipboard: { writeText: write } })
        await userEvent.click(screen.getByRole("button", { name: "Copy ID ATL-7" }))
        expect(write).toHaveBeenCalledWith("ATL-7")
    })

    it("says how far a cycle is, without cancelled work", () => {
        render(
            <PlanningPreview
                plan={{ id: "c", name: "Sprint 1", startsOn: "2000-01-01", endsOn: "2000-01-14" }}
                projectKey="ATL"
                states={[
                    { id: "done", name: "Done", stateGroup: "completed" },
                    { id: "no", name: "No", stateGroup: "cancelled" },
                    { id: "todo", name: "Todo", stateGroup: "unstarted" },
                ]}
                items={["done", "no", "todo"].map((stateId, i) => ({
                    id: stateId,
                    title: stateId,
                    number: i,
                    cycleId: "c",
                    moduleId: null,
                    stateId,
                    archivedAt: null,
                }))}
            />,
        )
        expect(screen.getByText("Ended")).toBeTruthy()
        expect(screen.getByText("1 of 2 completed")).toBeTruthy()
        expect(screen.getByText("3 work items · 1 cancelled")).toBeTruthy()
    })
})
