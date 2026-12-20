import { act, fireEvent, render, screen } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import { confirm } from "../lib/confirm"
import { ConfirmDialog } from "./Confirm"

const ask = (go: () => void, stay: () => void, list = ["one.png", "an image"]) =>
    act(() =>
        confirm(
            {
                title:
                    list.length === 1 ? "One file won’t show here" : "Some files won’t show here",
                about: "They may have been copied from an item you can’t open, or deleted.",
                list,
                cancel: "Go back and edit",
                action: "Save anyway",
                stay,
            },
            go,
        ),
    )

describe("the question before saving files that won't show", () => {
    it("lists the files, and goes back by default", () => {
        render(<ConfirmDialog />)
        const go = vi.fn()
        const stay = vi.fn()
        ask(go, stay)
        expect(screen.getByText("Some files won’t show here")).toBeTruthy()
        expect(screen.getByText("one.png")).toBeTruthy()
        expect(screen.getByText("an image")).toBeTruthy()
        const back = screen.getByText("Go back and edit").closest("button")!
        expect(document.activeElement).toBe(back)
        fireEvent.click(back)
        expect(stay).toHaveBeenCalledOnce()
        expect(go).not.toHaveBeenCalled()
    })

    it("saves anyway", () => {
        render(<ConfirmDialog />)
        const go = vi.fn()
        const stay = vi.fn()
        ask(go, stay, ["shot.png"])
        expect(screen.getByText("One file won’t show here")).toBeTruthy()
        fireEvent.click(screen.getByText("Save anyway").closest("button")!)
        expect(go).toHaveBeenCalledOnce()
        expect(stay).not.toHaveBeenCalled()
    })

    it("goes back when closed with Escape", () => {
        render(<ConfirmDialog />)
        const go = vi.fn()
        const stay = vi.fn()
        ask(go, stay)
        fireEvent.keyDown(document.activeElement!, { key: "Escape" })
        expect(stay).toHaveBeenCalledOnce()
        expect(go).not.toHaveBeenCalled()
    })
})
