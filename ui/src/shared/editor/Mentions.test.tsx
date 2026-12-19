import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, fireEvent, render, screen } from "@testing-library/react"
import type { Editor } from "@tiptap/react"
import { beforeAll, describe, expect, it } from "vitest"
import { SizeGrip, useEditorSize } from "./EditorSize"
import { TextEditor } from "./TextEditor"
import type { Mentionable } from "./Mentions"

const none = () => ({ top: 0, bottom: 0, left: 0, right: 0, width: 0, height: 0 }) as DOMRect
const saved = () => (document.querySelector('input[name="text"]') as HTMLInputElement).value
const ana = "0b6a1c6e-1f43-4c7c-9a8f-6f4e2a1d9c01"
const people: Mentionable[] = [
    { id: ana, name: "Ana Lima", email: "ana@example.com", assignable: true },
    { id: "5d1c3b2a-0000-4000-8000-000000000002", name: "Bo", email: "bo@x.io", assignable: true },
]

beforeAll(() => {
    // jsdom lays nothing out and has no Popover API.
    Range.prototype.getBoundingClientRect = none
    Range.prototype.getClientRects = () => [] as unknown as DOMRectList
    document.elementFromPoint = () => null
    HTMLElement.prototype.showPopover = function () {}
})

function open() {
    render(
        <QueryClientProvider client={new QueryClient()}>
            <TextEditor label="Comment" name="text" people={people} />
        </QueryClientProvider>,
    )
    const box = screen.getByRole("textbox", { name: "Comment" })
    return (box as HTMLElement & { editor: Editor }).editor
}

describe("mentions", () => {
    it("lists who matches what follows @, and Enter mentions the one chosen", () => {
        const editor = open()
        act(() => void editor.chain().focus().insertContent("Ask @an").run())
        // A popover that jsdom cannot open counts as hidden.
        const list = document.querySelector('[role="listbox"][aria-label="Mention someone"]')!
        const options = [...list.querySelectorAll('[role="option"]')]
        expect(options.map((one) => one.textContent)).toEqual(["ALAna Limaana@example.com"])
        expect(options[0].getAttribute("aria-selected")).toBe("true")
        fireEvent.keyDown(editor.view.dom, { key: "Enter" })
        expect(saved()).toBe("Ask [@Ana Lima](person:" + ana + ")")
        expect(document.querySelector('[role="listbox"]')).toBeNull()
    })

    it("closes the list with Escape and keeps what was typed", () => {
        const editor = open()
        act(() => void editor.chain().focus().insertContent("@b").run())
        expect(document.querySelector('[role="listbox"]')).not.toBeNull()
        fireEvent.keyDown(editor.view.dom, { key: "Escape" })
        expect(document.querySelector('[role="listbox"]')).toBeNull()
        expect(saved()).toBe("@b")
    })
})

function Sized() {
    const size = useEditorSize({ current: null })
    return <SizeGrip size={size} label="Comment" />
}

describe("SizeGrip", () => {
    it("makes the box taller and shorter with the arrow keys", () => {
        render(<Sized />)
        const grip = screen.getByRole("separator", { name: "Height of comment" })
        expect(grip.getAttribute("aria-valuenow")).toBe("60")
        fireEvent.keyDown(grip, { key: "ArrowDown" })
        fireEvent.keyDown(grip, { key: "ArrowDown" })
        expect(grip.getAttribute("aria-valuenow")).toBe("108")
        fireEvent.keyDown(grip, { key: "ArrowUp" })
        expect(grip.getAttribute("aria-valuenow")).toBe("84")
    })
})
