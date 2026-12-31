import { fireEvent, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import type { LiveChange } from "../../../board/liveChanges"
import type { Arrived } from "../../hooks/useHeldPlace"
import { Notices } from "./Notices"
import { renderPanel } from "./testing"

const change = (id: number, part: Partial<LiveChange> = {}): LiveChange => ({
    id,
    itemId: "i1",
    number: 7,
    field: "state",
    at: "2026-12-20T09:00:00Z",
    actorName: "Kai",
    mentionsMe: false,
    newValue: "Done",
    commentId: null,
    reaction: "",
    ...part,
})

function show(notices: LiveChange[], firstUnread = 0, arrived?: Arrived) {
    const calls = { dismiss: vi.fn(), read: vi.fn(), setTab: vi.fn(), showArrived: vi.fn() }
    renderPanel(
        <Notices
            split={false}
            notices={notices}
            firstUnread={firstUnread}
            dismiss={calls.dismiss}
            read={calls.read}
            arrived={arrived}
            showArrived={calls.showArrived}
        />,
        { setTab: calls.setTab },
    )
    return calls
}

describe("The notice over the bottom of an open item", () => {
    it("is an empty status region while there is nothing to tell", () => {
        show([])
        expect(screen.getByRole("status").textContent).toBe("")
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("says what one change was, and only how many there are of several", () => {
        show([change(1)])
        expect(screen.getByRole("button").textContent).toBe("Status changed to Done by Kai")
    })

    it("leads a change without a field of its own to the Activities tab, and reads it", async () => {
        const calls = show([change(1), change(2, { field: "title" })])
        await userEvent.click(screen.getByRole("button", { name: "2 updates" }))
        expect(calls.read).toHaveBeenCalled()
        expect(calls.dismiss).toHaveBeenCalled()
        expect(calls.setTab).toHaveBeenCalledWith("Activities")
    })

    it("leads to the first unread comment when there is one", async () => {
        const calls = show([change(5, { field: "comment" }), change(6)], 5)
        await userEvent.click(screen.getByRole("button", { name: "2 updates" }))
        expect(calls.setTab).toHaveBeenCalledWith("Comments")
        expect(location.hash).toBe("#comment-5")
        location.hash = ""
    })

    it("tells first of comments that came elsewhere in the list, and shows them", async () => {
        const calls = show([change(5, { field: "comment" }), change(6)], 5, {
            ids: [5, 7],
            side: "below",
        })
        await userEvent.click(screen.getByRole("button", { name: "2 new comments" }))
        expect(calls.showArrived).toHaveBeenCalled()
        expect(calls.read).not.toHaveBeenCalled()
    })

    it("goes with a swipe down, without opening anything", () => {
        const calls = show([change(1)])
        const pill = screen.getByRole("button")
        pill.setPointerCapture = vi.fn()
        fireEvent.pointerDown(pill, { clientY: 100 })
        fireEvent.pointerMove(pill, { clientY: 110 })
        expect(calls.dismiss).not.toHaveBeenCalled()
        fireEvent.pointerMove(pill, { clientY: 130 })
        fireEvent.pointerUp(pill)
        fireEvent.click(pill)
        expect(calls.dismiss).toHaveBeenCalledTimes(1)
        expect(calls.read).not.toHaveBeenCalled()
    })
})
