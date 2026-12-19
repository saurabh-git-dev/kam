import { fireEvent, render, screen } from "@testing-library/react"
import type { ComponentProps } from "react"
import { describe, expect, it, vi } from "vitest"
import { BrokenBoard, StaleNotice, UnavailableItem } from "./BoardProblem"
import { QuickCreate } from "./QuickCreate"
import { fakeBoard, fakeData, renderBoard } from "./boardFake"

vi.mock("../../../../shared/components/AppLink", () => ({
    // oxlint-disable-next-line jsx-a11y/anchor-has-content -- a stand-in for AppLink: the content comes in its props
    AppLink: (props: ComponentProps<"a">) => <a {...props} />,
}))

describe("BrokenBoard", () => {
    it("tells someone who is not a member how to get in", () => {
        render(<BrokenBoard problem="unreachable" retry={() => {}} />)
        expect(screen.getByText("This project doesn't exist or you are not a member")).toBeTruthy()
        expect(screen.getByRole("link", { name: "Back to Projects" }).getAttribute("href")).toBe(
            "/projects",
        )
    })

    it("offers to try again when the board failed to load", () => {
        const retry = vi.fn()
        render(<BrokenBoard problem="failed" retry={retry} />)
        expect(screen.getByRole("alert").textContent).toContain("Could not open this project.")
        fireEvent.click(screen.getByRole("button", { name: "Retry" }))
        expect(retry).toHaveBeenCalled()
    })
})

describe("the notes above the board", () => {
    it("keeps a stale board with a note and Retry", () => {
        const refetch = vi.fn()
        const board = fakeBoard({ problem: "stale" })
        renderBoard(<StaleNotice />, { ...board, board: { ...board.board, refetch } })
        fireEvent.click(screen.getByRole("button", { name: "Retry" }))
        expect(refetch).toHaveBeenCalled()
    })

    it("says nothing while the board is current", () => {
        const { container } = renderBoard(<StaleNotice />)
        expect(container.textContent).toBe("")
    })

    it("says when the item in the address is not there, and dismisses it", () => {
        const openItem = vi.fn()
        renderBoard(<UnavailableItem />, fakeBoard({ reference: "ATL-9", openItem }))
        expect(screen.getByRole("status").textContent).toContain("Work item unavailable.")
        fireEvent.click(screen.getByRole("button", { name: "Dismiss" }))
        expect(openItem).toHaveBeenCalledWith(null)
    })

    it("reads out what went wrong with the last change", () => {
        const board = fakeBoard({ data: fakeData({ canEdit: false }) })
        renderBoard(<QuickCreate />, {
            ...board,
            write: { ...board.write, error: new Error("Not allowed") } as typeof board.write,
        })
        expect(screen.getByRole("alert").textContent).toBe("Not allowed")
    })
})
