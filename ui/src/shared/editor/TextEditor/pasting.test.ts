import { Editor } from "@tiptap/react"
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest"
import { extensions, markdown, parseMarkdown } from "../Markdown"
import { paste, type Pasting } from "./pasting"

const none = () => ({ top: 0, bottom: 0, left: 0, right: 0, width: 0, height: 0 }) as DOMRect
beforeAll(() => {
    Range.prototype.getBoundingClientRect = none
    Range.prototype.getClientRects = () => [] as unknown as DOMRectList
})

let editor: Editor
afterEach(() => editor.destroy())

function write(text: string) {
    editor = new Editor({ extensions, content: parseMarkdown(text) })
    return editor
}
function clipboard(data: Record<string, string>, files: File[] = []) {
    const event = {
        clipboardData: {
            files,
            types: [...Object.keys(data), ...(files.length ? ["Files"] : [])],
            getData: (type: string) => data[type] ?? "",
        },
        preventDefault: vi.fn(),
    }
    return event as unknown as ClipboardEvent & { preventDefault: ReturnType<typeof vi.fn> }
}
function pasting(more: Partial<Pasting> = {}): Pasting {
    return { editor, inline: false, plain: { current: false }, kept: { current: true }, ...more }
}
const text = () => markdown.serialize(editor.getJSON()).trimEnd()

describe("paste", () => {
    it("reads pasted Markdown", () => {
        write("")
        const done = paste(
            editor.view,
            clipboard({ "text/plain": "# Plan\n\n- one\n- **two**" }),
            pasting(),
        )
        expect(done).toBe(true)
        expect(text()).toBe("# Plan\n\n- one\n- **two**")
    })

    it("makes selected text a link when a link is pasted over it", () => {
        write("kam")
        editor.commands.selectAll()
        paste(editor.view, clipboard({ "text/plain": "https://example.com" }), pasting())
        expect(text()).toBe("[kam](https://example.com)")
    })

    it("keeps a picture on its own as a file, and a picture beside text as text", () => {
        write("")
        const place = vi.fn()
        const picture = new File(["x"], "chart.png", { type: "image/png" })
        const alone = clipboard({}, [picture])
        expect(paste(editor.view, alone, pasting({ place }))).toBe(true)
        expect(place).toHaveBeenCalledWith([picture])
        expect(alone.preventDefault).toHaveBeenCalled()

        place.mockClear()
        // Plain words are left to the editor's own paste.
        const beside = clipboard({ "text/plain": "Sales" }, [picture])
        expect(paste(editor.view, beside, pasting({ place }))).toBe(false)
        expect(place).not.toHaveBeenCalled()
    })

    it("reads no Markdown after Ctrl+Shift+V, and keeps the text as typed", () => {
        write("")
        const at = pasting({ plain: { current: true }, kept: { current: false } })
        expect(paste(editor.view, clipboard({ "text/plain": "# not a heading" }), at)).toBe(false)
        expect(at.plain.current).toBe(false)
        expect(at.kept.current).toBe(true)
    })

    it("keeps text from a web page that only looks like Markdown, and asks to format it later", () => {
        write("")
        const at = pasting()
        paste(
            editor.view,
            clipboard({
                "text/plain": "# Notes\n- one",
                "text/html": "<p># Notes</p><p>- one</p>",
            }),
            at,
        )
        expect(at.kept.current).toBe(false)
        expect(editor.getJSON().content?.[0]).toEqual({
            type: "paragraph",
            content: [
                { type: "text", text: "# Notes" },
                { type: "hardBreak" },
                { type: "text", text: "- one" },
            ],
        })
    })

    it("leaves an empty line out after each line ended with \\r\\r\\n in code", () => {
        write("```\n\n```")
        editor.commands.setTextSelection(1)
        paste(editor.view, clipboard({ "text/plain": "a\r\r\nb" }), pasting())
        expect(editor.state.doc.firstChild?.textContent).toBe("a\nb")
    })
})
