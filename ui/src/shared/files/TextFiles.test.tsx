import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, fireEvent, render, screen } from "@testing-library/react"
import type { Editor } from "@tiptap/react"
import { beforeAll, describe, expect, it, vi } from "vitest"
import { TextEditor } from "../editor/TextEditor"

const none = () => ({ top: 0, bottom: 0, left: 0, right: 0, width: 0, height: 0 }) as DOMRect
const saved = () => (document.querySelector('input[name="text"]') as HTMLInputElement).value
const report = { id: "3f2a9c1e-5b7d-4e8f-9a0b-1c2d3e4f5a6b", fileName: "Report.pdf" }

beforeAll(() => {
    // jsdom lays nothing out, has no Popover API, and here no server to load files from.
    Range.prototype.getBoundingClientRect = none
    Range.prototype.getClientRects = () => [] as unknown as DOMRectList
    document.elementFromPoint = () => null
    HTMLElement.prototype.showPopover = function () {}
    Element.prototype.scrollIntoView = function () {}
    vi.stubGlobal("fetch", () => Promise.reject(new Error("offline")))
})

describe("files in text", () => {
    it("puts a file already here in the text, and takes it out again", async () => {
        render(
            <QueryClientProvider client={new QueryClient()}>
                <TextEditor
                    label="Description"
                    name="text"
                    upload={async () => "unused"}
                    files={[report]}
                />
            </QueryClientProvider>,
        )
        const box = screen.getByRole("textbox", { name: "Description" })
        const editor = (box as HTMLElement & { editor: Editor }).editor
        act(() => void editor.chain().focus().insertContent("/file already").run())
        fireEvent.keyDown(editor.view.dom, { key: "Enter" })
        const list = document.querySelector('[role="listbox"][aria-label="Choose a file"]')!
        expect(list.textContent).toBe("Report.pdf")
        fireEvent.keyDown(editor.view.dom, { key: "Enter" })
        expect(saved()).toBe("![Report.pdf](file:" + report.id + ")")

        const remove = await screen.findByRole("button", {
            name: "Take Report.pdf out of the text",
        })
        fireEvent.click(remove)
        expect(saved()).toBe("")
    })
})
