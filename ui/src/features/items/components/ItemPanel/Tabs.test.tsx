import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { useState } from "react"
import { describe, expect, it, vi } from "vitest"
import type { Entry } from "./context"
import { ReadOnlyNote } from "./ReadOnlyNote"
import { ItemTabPanel, TabList } from "./Tabs"
import { detailOf, renderPanel } from "./testing"

const comment = { id: 1, field: "comment", via: "web", at: "2026-12-10T09:00:00Z" } as Entry

function Switch() {
    const [shown, show] = useState(false)
    return (
        <>
            <button onClick={() => show(!shown)}>Switch</button>
            <ItemTabPanel name="Relations" selected={shown}>
                <input aria-label="Typed" />
            </ItemTabPanel>
        </>
    )
}

describe("The tabs of an open item", () => {
    it("counts comments always", () => {
        renderPanel(<TabList split={false} />, {
            detail: detailOf({
                history: [comment],
                links: [],
                counts: {
                    comments: 1,
                    activities: 1,
                    relations: 0,
                    attachments: 0,
                    subscriptions: 2,
                },
            }),
        })
        const tabs = screen.getAllByRole("tab")
        expect(tabs.map((tab) => tab.getAttribute("aria-label"))).toEqual([
            "Overview",
            "Comments",
            "Activities",
            "Relations",
            "Development and Slack",
            "Subscriptions",
        ])
        expect(screen.getByRole("tab", { name: "Comments" }).textContent).toBe("Comments1")
        expect(screen.getByRole("tab", { name: "Development and Slack" }).textContent).toBe(
            "Dev & Slack",
        )
        expect(screen.getByRole("tab", { name: "Subscriptions" }).textContent).toBe(
            "Subscriptions2",
        )
    })

    it("leaves the overview out of the tabs in the split view", () => {
        renderPanel(<TabList split />)
        expect(screen.queryByRole("tab", { name: "Overview" })).toBeNull()
    })

    it("moves with the arrows, Home and End, round the ends", async () => {
        const setTab = vi.fn()
        renderPanel(<TabList split={false} />, { current: "Comments", setTab })
        const comments = screen.getByRole("tab", { name: "Comments" })
        expect(comments.getAttribute("aria-selected")).toBe("true")
        expect(comments.tabIndex).toBe(0)
        comments.focus()
        await userEvent.keyboard("{ArrowRight}")
        expect(setTab).toHaveBeenLastCalledWith("Activities")
        await userEvent.keyboard("{End}")
        expect(setTab).toHaveBeenLastCalledWith("Subscriptions")
        screen.getByRole("tab", { name: "Overview" }).focus()
        await userEvent.keyboard("{ArrowLeft}")
        expect(setTab).toHaveBeenLastCalledWith("Subscriptions")
    })

    it("draws a tab on its first visit and keeps it after", async () => {
        renderPanel(<Switch />)
        expect(screen.queryByLabelText("Typed")).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "Switch" }))
        await userEvent.type(screen.getByLabelText("Typed"), "half done")
        await userEvent.click(screen.getByRole("button", { name: "Switch" }))
        const kept = screen.getByLabelText("Typed") as HTMLInputElement
        expect(kept.value).toBe("half done")
        expect(kept.closest("[role=tabpanel]")?.hasAttribute("hidden")).toBe(true)
    })
})

describe("Notes at the top of an open item", () => {
    it("says once that a role only reads", () => {
        renderPanel(<ReadOnlyNote readOnly="viewer" />)
        expect(screen.getByRole("status").textContent).toBe(
            "You are a viewer in this project: you can read, not change.",
        )
    })
})
