import { renderHook } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import { useBoardShortcuts } from "./useBoardShortcuts"

const press = (key: string, init: KeyboardEventInit = {}, target: EventTarget = window) =>
    target.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, ...init }))

function setup(active = true, canCreate = true) {
    const actions = { focusSearch: vi.fn(), setLayout: vi.fn(), create: vi.fn(), itemMenu: vi.fn() }
    renderHook(() =>
        useBoardShortcuts(active, { ...actions, create: canCreate ? actions.create : undefined }),
    )
    return actions
}

describe("useBoardShortcuts", () => {
    it("switches the layout with the number keys and searches with /", () => {
        const actions = setup()
        press("3")
        press("/")
        expect(actions.setLayout).toHaveBeenCalledWith("table")
        expect(actions.focusSearch).toHaveBeenCalledOnce()
    })

    it("opens the item menu with .", () => {
        const actions = setup()
        press(".")
        expect(actions.itemMenu).toHaveBeenCalledOnce()
    })

    it("creates with c only for people who may", () => {
        const allowed = setup()
        press("c")
        expect(allowed.create).toHaveBeenCalledOnce()
        const viewer = setup(true, false)
        press("c")
        expect(viewer.create).not.toHaveBeenCalled()
    })

    it("leaves keys with a modifier and keys typed in a field alone", () => {
        const actions = setup()
        press("1", { ctrlKey: true })
        const input = document.body.appendChild(document.createElement("input"))
        press("1", {}, input)
        input.remove()
        expect(actions.setLayout).not.toHaveBeenCalled()
    })

    it("listens only while the board is shown", () => {
        const actions = setup(false)
        press("1")
        expect(actions.setLayout).not.toHaveBeenCalled()
    })
})
