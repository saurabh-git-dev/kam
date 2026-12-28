import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { Offer } from "./SuggestionOffer"

describe("Offer", () => {
    it("asks before an undo that also undoes what others did", async () => {
        const act = vi.fn()
        const forget = vi.fn()
        render(<Offer offer="undo_anyway" isNew busy={false} act={act} forget={forget} />)
        await userEvent.click(screen.getByRole("button", { name: "Yes, archive" }))
        expect(act).toHaveBeenCalledWith("undo_anyway")
        await userEvent.click(screen.getByRole("button", { name: "No" }))
        expect(forget).toHaveBeenCalled()
    })

    it("shows the current values when the work changed since", async () => {
        const act = vi.fn()
        render(<Offer offer="show_current" isNew={false} busy={false} act={act} forget={vi.fn()} />)
        await userEvent.click(screen.getByRole("button", { name: "Show current values" }))
        expect(act).toHaveBeenCalledWith("refresh")
    })

    it("shows nothing for an offer made elsewhere", () => {
        const { container } = render(
            <Offer offer="ask_again" isNew={false} busy={false} act={vi.fn()} forget={vi.fn()} />,
        )
        expect(container.innerHTML).toBe("")
    })
})
