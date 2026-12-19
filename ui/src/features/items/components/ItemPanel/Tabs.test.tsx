import { screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { useState } from "react"
import { describe, expect, it, vi } from "vitest"
import type { Entry } from "./context"
import { Notices, ReadOnlyNote } from "./Notices"
import { ItemTabPanel, TabList } from "./Tabs"
import { detailOf, renderPanel } from "./testing"

const comment = { id: 1, field: "comment", via: "web", at: "2026-12-10T09:00:00Z" } as Entry

/** A tab that is shown and hidden by a button. */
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

const change = (id: number) => ({ id, field: "state", actor: "Ada", value: "Done" }) as never

describe("The tabs of an open item", () => {
    it("counts comments always, and files with links only when there are some", () => {
        renderPanel(<TabList split={false} />, {
            detail: detailOf({ history: [comment], links: [] }),
        })
        const tabs = screen.getAllByRole("tab")
        expect(tabs.map((tab) => tab.getAttribute("aria-label"))).toEqual([
            "Overview",
            "Comments",
            "Activity",
            "Relations",
            "Attachments",
            "Development and Slack",
        ])
        expect(screen.getByRole("tab", { name: "Comments" }).textContent).toBe("Comments1")
        expect(screen.getByRole("tab", { name: "Attachments" }).textContent).toBe("Attachments")
        expect(screen.getByRole("tab", { name: "Development and Slack" }).textContent).toBe(
            "Dev & Slack",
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
        expect(setTab).toHaveBeenLastCalledWith("Activity")
        await userEvent.keyboard("{End}")
        expect(setTab).toHaveBeenLastCalledWith("Development and Slack")
        screen.getByRole("tab", { name: "Overview" }).focus()
        await userEvent.keyboard("{ArrowLeft}")
        expect(setTab).toHaveBeenLastCalledWith("Development and Slack")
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
    it("tells the latest change by others and how many more, and leads to the activity", async () => {
        const setTab = vi.fn()
        const dismiss = vi.fn()
        renderPanel(<Notices notices={[change(1), change(2)]} dismiss={dismiss} />, { setTab })
        const latest = screen.getByRole("button", { name: /and 1 more$/ })
        await userEvent.click(latest)
        expect(dismiss).toHaveBeenCalled()
        expect(setTab).toHaveBeenCalledWith("Activity")
    })

    it("says once that a role only reads", () => {
        renderPanel(<ReadOnlyNote readOnly="viewer" />)
        expect(screen.getByRole("status").textContent).toBe(
            "You are a viewer in this project: you can read, not change.",
        )
    })
})
