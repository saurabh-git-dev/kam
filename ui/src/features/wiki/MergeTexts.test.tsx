import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { MergeTexts } from "./MergeTexts"

describe("Putting two texts together", () => {
    it("takes over one-sided changes and asks where both changed the same line", async () => {
        const done = vi.fn()
        render(
            <MergeTexts
                base={"one\ntwo\nthree"}
                mine={"one\nmine\nthree"}
                theirs={"one\ntheirs\nthree"}
                name="Bo"
                done={done}
                cancel={vi.fn()}
            />,
        )
        const use = screen.getByRole("button", { name: "Use this text" })
        expect((use as HTMLButtonElement).disabled).toBe(true)
        expect(screen.getByText("One choice left")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Keep both" }))
        expect(screen.getByRole("button", { name: "Keep both" }).getAttribute("aria-pressed")).toBe(
            "true",
        )
        await userEvent.click(use)
        expect(done).toHaveBeenCalledWith("one\ntheirs\nmine\nthree")
    })
})
