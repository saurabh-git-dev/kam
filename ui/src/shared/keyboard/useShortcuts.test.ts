import { renderHook } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { ariaKeys, keysText, normalKeys } from "./keys"
import { clashesOf, keysOf, remapShortcut, setKeyOverrides } from "./keyMap"
import { useShortcuts } from "./useShortcuts"

const press = (key: string, init: KeyboardEventInit = {}, target: EventTarget = window) =>
    target.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, ...init }))

afterEach(() => setKeyOverrides({}))

describe("the keyboard registry", () => {
    it("runs a sequence and a chord with a modifier", () => {
        const inbox = vi.fn()
        const menu = vi.fn()
        renderHook(() => useShortcuts({ "go-inbox": inbox, "command-menu": menu }))
        press("g")
        press("i")
        press("k", { metaKey: true })
        expect(inbox).toHaveBeenCalledOnce()
        expect(menu).toHaveBeenCalledOnce()
    })

    it("ignores keys typed in a field, except those meant for fields", () => {
        const inbox = vi.fn()
        const menu = vi.fn()
        renderHook(() => useShortcuts({ "go-inbox": inbox, "command-menu": menu }))
        const input = document.body.appendChild(document.createElement("input"))
        press("g", {}, input)
        press("i", {}, input)
        press("k", { ctrlKey: true }, input)
        input.remove()
        expect(inbox).not.toHaveBeenCalled()
        expect(menu).toHaveBeenCalledOnce()
    })

    it("answers to the keys the person chose, and no longer to the default", () => {
        const search = vi.fn()
        renderHook(() => useShortcuts({ "board-search": search }))
        remapShortcut("board-search", "shift+F")
        press("/")
        press("F", { shiftKey: true })
        expect(search).toHaveBeenCalledOnce()
        expect(keysOf("board-search")).toBe("shift+f")
        remapShortcut("board-search")
        expect(keysOf("board-search")).toBe("/")
    })

    it("finds clashes in the same scope and with shortcuts that work anywhere", () => {
        expect(clashesOf("board-create", "1").map((one) => one.id)).toEqual(["board-layout-board"])
        expect(clashesOf("board-create", "g").map((one) => one.id)).toContain("go-inbox")
        expect(clashesOf("item-state", "1")).toEqual([])
    })

    it("writes keys one way and reads them out", () => {
        expect(normalKeys("Shift+Ctrl+K")).toBe("mod+shift+k")
        expect(keysText("g i")).toBe("G then I")
        expect(ariaKeys("mod+k")).toBe("Control+K Meta+K")
        expect(ariaKeys("escape")).toBe("Escape")
    })
})
