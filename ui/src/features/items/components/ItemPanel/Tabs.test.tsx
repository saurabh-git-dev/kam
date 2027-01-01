import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { useState } from "react"
import { describe, expect, it, vi } from "vitest"
import { codehostsApi } from "../../../../shared/api/hooks/codehosts"
import { discussionsApi } from "../../../../shared/api/hooks/subscriptions"
import { tabInAddress, tabName } from "../../itemTabs"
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
    it("counts comments always, and shows the tabs of outside services as marks only", async () => {
        vi.spyOn(discussionsApi, "listItemDiscussions").mockResolvedValue({
            connected: ["slack"],
            places: [{}, {}] as never,
        })
        vi.spyOn(codehostsApi, "itemDevelopment").mockResolvedValue({
            activity: [],
            settingsPath: "",
            hosts: [
                { kind: "github", status: "ready", links: [], hidden: [] },
                { kind: "gitlab", status: "unlinked", links: [], hidden: [] },
                { kind: "gitea", status: "unavailable", links: [], hidden: [] },
            ],
        } as never)
        renderPanel(<TabList split={false} />, {
            detail: detailOf({
                history: [comment],
                links: [],
                counts: {
                    comments: 1,
                    activities: 1,
                    relations: 0,
                    attachments: 0,
                    discussions: 2,
                },
            }),
        })
        const discussions = await screen.findByRole("tab", { name: "Discussions" })
        expect(screen.getAllByRole("tab").map((tab) => tab.getAttribute("aria-label"))).toEqual([
            "Overview",
            "Comments",
            "Activities",
            "Relations",
            "Development",
            "Discussions",
        ])
        expect(screen.getByRole("tab", { name: "Comments" }).textContent).toBe("Comments1")
        // No name shows, also when selected: the marks of what is connected, the count, and the name as a tooltip.
        expect(discussions.textContent).toBe("2")
        expect(discussions.title).toBe("Discussions")
        expect(discussions.querySelectorAll("svg")).toHaveLength(1)
        const development = screen.getByRole("tab", { name: "Development" })
        await waitFor(() => expect(development.querySelectorAll("svg")).toHaveLength(2))
        expect(development.textContent).toBe("")
    })

    it("hides Discussions while no chat service is connected, and keeps the plain code icon", async () => {
        const read = vi
            .spyOn(discussionsApi, "listItemDiscussions")
            .mockResolvedValue({ connected: [], places: [] })
        renderPanel(<TabList split={false} />)
        await waitFor(() => expect(read).toHaveBeenCalled())
        expect(screen.queryByRole("tab", { name: "Discussions" })).toBeNull()
        const development = screen.getByRole("tab", { name: "Development" })
        expect(development.querySelectorAll("svg")).toHaveLength(1)
        expect(development.textContent).toBe("")
    })

    it("opens Discussions from an address saved for the tab it replaced", () => {
        for (const [name, tab] of [
            ["subscriptions", "Discussions"],
            ["discussions", "Discussions"],
            ["development", "Development"],
            ["nothing", "Overview"],
        ]) {
            history.replaceState(null, "", "/projects/ATL?item=ATL-7&tab=" + name)
            expect(tabInAddress()).toBe(tab)
        }
        expect(tabName("Discussions")).toBe("discussions")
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
        expect(setTab).toHaveBeenLastCalledWith("Development")
        screen.getByRole("tab", { name: "Overview" }).focus()
        await userEvent.keyboard("{ArrowLeft}")
        expect(setTab).toHaveBeenLastCalledWith("Development")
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
