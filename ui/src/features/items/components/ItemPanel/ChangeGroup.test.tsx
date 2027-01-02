import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"
import { ChangeGroup } from "./ChangeGroup"
import type { Entry } from "./context"
import { renderPanel } from "./testing"

const change = (id: number, field: string, oldValue: string, newValue: string) =>
    ({
        id,
        field,
        oldValue,
        newValue,
        via: "",
        at: "2026-12-30T09:0" + id + ":00Z",
        name: "Sam Rivera",
        actorId: "p2",
        oldPerson: "",
        newPerson: newValue && "p1",
    }) as Entry

const states = [
    { id: "b", name: "Backlog", stateGroup: "backlog" },
    { id: "t", name: "Todo", stateGroup: "unstarted" },
    { id: "r", name: "Review", stateGroup: "started" },
]

describe("A line of changes by one person", () => {
    it("reads as one sentence, the moves of the status from where they started to where they ended", async () => {
        renderPanel(
            <ol>
                <ChangeGroup
                    entries={[
                        change(1, "created", "", ""),
                        change(2, "state", "Backlog", "Todo"),
                        change(3, "label", "", "Auth"),
                        change(4, "state", "Todo", "Review"),
                        change(5, "label", "", "Bug"),
                        change(6, "assignee", "", "Ada"),
                    ]}
                />
            </ol>,
            { states, labels: [{ id: "l1", name: "Auth", color: "#d33" }] as never },
        )
        const line = screen.getByRole("listitem")
        expect(line.textContent).toMatch(
            /^SRSam Rivera created this, moved it from Backlog to Review \(2 moves\), added labels Auth and Bug, assigned AAda · /,
        )
        expect(line.textContent?.match(/Status/g)).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "(2 moves)" }))
        expect(line.textContent).toContain("from Backlog → Todo → Review")
    })

    it("sets and removes a value in words of its own", () => {
        renderPanel(
            <ol>
                <ChangeGroup
                    entries={[
                        change(1, "priority", "none", "urgent"),
                        change(2, "cycle", "", "Cycle 14"),
                        change(3, "due date", "2026-12-24", ""),
                    ]}
                />
            </ol>,
        )
        expect(screen.getByRole("listitem").textContent).toMatch(
            /set priority to Urgent, added it to Cycle 14, removed the due date .*24/,
        )
    })

    it("names three of a long set, and the rest on hover", async () => {
        const names = ["Ada", "Ben", "Kai", "Nora", "Sam"]
        renderPanel(
            <ol>
                <ChangeGroup
                    entries={names.map((name, i) => change(i + 1, "assignee", "", name))}
                />
            </ol>,
        )
        const line = screen.getByRole("listitem")
        expect(line.textContent).toContain("assigned AAda, BBen, KKai and +2 more ·")
        await userEvent.hover(screen.getByText("+2 more"))
        expect(await screen.findByText("Ada, Ben, Kai, Nora, Sam")).toBeTruthy()
    })
})
