import { render, screen } from "@testing-library/react"
import { describe, expect, it } from "vitest"
import { PlanningPreview } from "./PlanningPreview"
import { Priority } from "./Priority"

describe("The small parts of work items", () => {
    it("names a priority for screen readers", () => {
        render(<Priority value="high" compact />)
        expect(screen.getByLabelText("High")).toBeTruthy()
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
