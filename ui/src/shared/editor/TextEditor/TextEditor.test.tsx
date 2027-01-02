import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, fireEvent, render, screen } from "@testing-library/react"
import type { Editor } from "@tiptap/react"
import { Slice } from "@tiptap/pm/model"
import { beforeAll, describe, expect, it } from "vitest"
import { TextEditor } from "."
import { setEditorBarChoice } from "./editorBarChoice"

const none = () => ({ top: 0, bottom: 0, left: 0, right: 0, width: 0, height: 0 }) as DOMRect
const blockMenu = () => document.querySelector('[role="listbox"][aria-label="Insert block"]')
const saved = () => (document.querySelector('input[name="text"]') as HTMLInputElement).value

beforeAll(() => {
    // jsdom lays nothing out. ProseMirror measures the cursor to scroll to it.
    Range.prototype.getBoundingClientRect = none
    Range.prototype.getClientRects = () => [] as unknown as DOMRectList
    document.elementFromPoint = () => null
    // jsdom has no top layer, where the lists at the cursor open.
    HTMLElement.prototype.showPopover = () => {}
})

function open(props: Partial<Parameters<typeof TextEditor>[0]> = {}) {
    render(
        <QueryClientProvider client={new QueryClient()}>
            <form>
                <TextEditor label="Description" name="text" {...props} />
            </form>
        </QueryClientProvider>,
    )
    const box = screen.getByRole("textbox", { name: "Description" })
    const editor = (box as HTMLElement & { editor: Editor }).editor
    return { editor }
}

describe("TextEditor", () => {
    it("keeps text it was opened with as it was", () => {
        const text = "# Plan\n\n- [ ] Write it\n- [x] Read it\n\nSee **this** and `that`."
        open({ defaultValue: text })
        expect(saved()).toBe(text)
    })

    it("toggles marks from its toolbar and saves them as Markdown", () => {
        const { editor } = open({ defaultValue: "hello world" })
        act(() => void editor.commands.selectAll())
        fireEvent.click(screen.getByRole("button", { name: "Bold" }))
        expect(saved()).toBe("**hello world**")
        expect(screen.getByRole("button", { name: "Bold" }).getAttribute("aria-pressed")).toBe(
            "true",
        )
        fireEvent.click(screen.getByRole("button", { name: "Bold" }))
        fireEvent.click(screen.getByRole("button", { name: "Italic" }))
        expect(saved()).toBe("*hello world*")
    })

    it("turns the line into a list from its toolbar", () => {
        const { editor } = open({ defaultValue: "one" })
        act(() => void editor.commands.focus("end"))
        fireEvent.click(screen.getByRole("button", { name: "Bullet list" }))
        expect(saved()).toBe("- one")
    })

    it("lists the blocks after a slash and inserts the one chosen with Enter", () => {
        const { editor } = open()
        act(() => void editor.chain().focus().insertContent("/tab").run())
        const list = blockMenu()!
        expect([...list.querySelectorAll("button")].map((one) => one.textContent)).toEqual([
            "Table",
        ])
        fireEvent.keyDown(editor.view.dom, { key: "Enter" })
        expect(blockMenu()).toBeNull()
        expect(editor.view.dom.querySelectorAll("table th")).toHaveLength(2)
        expect(editor.getText()).not.toContain("/tab")
    })

    it("offers only the blocks it can make", () => {
        const { editor } = open()
        act(() => void editor.chain().focus().insertContent("/").run())
        const names = [...blockMenu()!.querySelectorAll("button")].map((one) => one.textContent)
        expect(names[0]).toBe("Heading 1")
        expect(names).toContain("Bold")
        expect(names).not.toContain("Mention someone")
        expect(names).not.toContain("Image or file")
        expect(names).not.toContain("File already here")
        expect(names).not.toContain("Ask Pilot")
    })

    it("turns on a mark with its shortcut", () => {
        const { editor } = open({ defaultValue: "hello" })
        act(() => void editor.commands.selectAll())
        fireEvent.keyDown(editor.view.dom, { key: "e", ctrlKey: true })
        expect(saved()).toBe("`hello`")
    })

    it("shows the tools the person chose, and none when they turned the bar off", () => {
        act(() => setEditorBarChoice({ layout: "buttons", shown: ["bold"] }))
        open()
        expect(screen.getByRole("button", { name: "Bold" })).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Italic" })).toBeNull()
        expect(screen.getByRole("button", { name: "More formatting" })).toBeTruthy()
        act(() => setEditorBarChoice({ layout: "off", shown: [] }))
        expect(screen.queryByRole("toolbar")).toBeNull()
        localStorage.clear()
    })

    it("writes a link over the selected text with Ctrl K", () => {
        const { editor } = open({ defaultValue: "kam" })
        act(() => void editor.commands.selectAll())
        fireEvent.keyDown(editor.view.dom, { key: "k", ctrlKey: true })
        const address = screen.getByRole("textbox", { name: "Link address" })
        fireEvent.change(address, { target: { value: "javascript:alert(1)" } })
        fireEvent.keyDown(address, { key: "Enter" })
        expect(screen.getByText("Enter an HTTP, HTTPS or mailto link.").getAttribute("role")).toBe(
            "status",
        )
        fireEvent.change(address, { target: { value: "https://example.com" } })
        fireEvent.click(screen.getByRole("button", { name: "Apply" }))
        expect(saved()).toBe("[kam](https://example.com)")
        expect(screen.queryByRole("textbox", { name: "Link address" })).toBeNull()
    })

    it("starts with the Markdown itself where the editor would change it", () => {
        render(
            <QueryClientProvider client={new QueryClient()}>
                <TextEditor label="Page" name="text" defaultValue={"---\ntitle: x\n---\nText"} />
            </QueryClientProvider>,
        )
        expect(
            (screen.getByRole("textbox", { name: "Page" }) as HTMLTextAreaElement).value,
        ).toContain("title: x")
        expect(screen.getByRole("button", { name: "Preview" })).toBeTruthy()
    })

    it("asks before formatting text that only looks like Markdown, and keeps it as text if told", () => {
        const { editor } = open({ defaultValue: "one" })
        const clip = {
            files: [],
            types: ["text/plain", "text/html"],
            getData: (type: string) =>
                type === "text/plain" ? "# Notes\n- two" : type === "text/html" ? "<p>x</p>" : "",
        }
        act(() => {
            editor.commands.focus("end")
            editor.view.someProp("handlePaste", (handle) =>
                handle(
                    editor.view,
                    { clipboardData: clip, preventDefault() {} } as never,
                    Slice.empty,
                ),
            )
        })
        expect(screen.getByText("Looks like Markdown. Saving formats it.")).toBeTruthy()
        // Saved as it would be formatted, until the person says otherwise.
        expect(saved()).toContain("# Notes")
        fireEvent.click(screen.getByRole("button", { name: "Keep as text" }))
        expect(screen.queryByText("Looks like Markdown. Saving formats it.")).toBeNull()
        expect(saved()).toContain("\\# Notes")
    })

    it("saves a numbered item left empty after other text", () => {
        const { editor } = open({ defaultValue: "1. one\n\nSee the picture.\n\n4." })
        act(() => void editor.chain().focus("end").insertContent("four").run())
        expect(saved()).toBe("1. one\n\nSee the picture.\n\n4. four")
    })
})
