import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { Markdown } from "../Markdown"
import { draw } from "./mermaid"

// jsdom cannot measure text, which Mermaid needs.
vi.mock("./mermaid", () => ({ draw: vi.fn() }))
const drawing = vi.mocked(draw)
const picture = "data:image/svg+xml;charset=utf-8,drawn"
const source = "flowchart LR\n  A --> B"
const answer = "```mermaid\n" + source + "\n```"

beforeEach(() => {
    drawing.mockReset()
    drawing.mockResolvedValue(picture)
    // The note "Copied" is a popover, which jsdom does not have.
    HTMLElement.prototype.showPopover = vi.fn()
})

describe("A diagram in an answer from Pilot", () => {
    it("is a picture that says where it is from, with its source a click away", async () => {
        render(<Markdown text={answer} pilot />)
        expect((await screen.findByRole("img")).getAttribute("src")).toBe(picture)
        expect(screen.getByText("Drawn from Pilot's answer")).toBeTruthy()
        expect(document.querySelector("pre")).toBeNull()
        // A pressed button moves, and would show a scrollbar in the part that scrolls.
        for (const button of screen.getAllByRole("button"))
            expect(button.closest(".diagram")).toBeNull()

        await userEvent.click(screen.getByRole("button", { name: "Show source" }))
        expect(document.querySelector("pre")?.textContent).toBe(source)
        expect(screen.getByRole("img")).toBeTruthy()

        await userEvent.click(screen.getByRole("button", { name: "Hide source" }))
        expect(document.querySelector("pre")).toBeNull()
    })

    it("copies its source", async () => {
        const user = userEvent.setup()
        render(<Markdown text={answer} pilot />)
        await user.click(await screen.findByRole("button", { name: "Copy source" }))
        expect(await navigator.clipboard.readText()).toBe(source)
    })

    it("stays code while it is written, and is drawn when it is complete", async () => {
        const { rerender } = render(<Markdown text={"```mermaid\n" + source} pilot />)
        expect(document.querySelector("pre")?.textContent).toBe(source)
        expect(screen.queryByText(/could not be drawn/)).toBeNull()
        expect(drawing).not.toHaveBeenCalled()

        rerender(<Markdown text={answer} pilot />)
        await screen.findByRole("img")
        rerender(<Markdown text={answer + "\n\nMore text"} pilot />)
        expect(screen.getByRole("img")).toBeTruthy()
        expect(drawing).toHaveBeenCalledTimes(1)
    })

    it("stays code with a note when it cannot be drawn", async () => {
        drawing.mockRejectedValue(Error("Parse error"))
        render(<Markdown text={answer} pilot />)
        await screen.findByText(/could not be drawn/)
        expect(document.querySelector("pre")?.textContent).toBe(source)
        expect(screen.queryByRole("img")).toBeNull()
        expect(screen.queryByText("Drawn from Pilot's answer")).toBeNull()
    })

    it("has no label when a person wrote it", async () => {
        render(<Markdown text={answer} />)
        await screen.findByRole("img")
        expect(screen.queryByText("Drawn from Pilot's answer")).toBeNull()
    })
})
