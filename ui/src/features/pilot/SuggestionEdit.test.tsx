import type { ShownAction } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react"
import type { Editor } from "@tiptap/react"
import { beforeAll, beforeEach, describe, expect, it, vi } from "vitest"
import { pilotApi } from "../../shared/api/hooks/pilot"
import { projectPeopleOptions } from "../../shared/api/hooks/projects"
import { ConfirmDialog } from "../../shared/components/Confirm"
import { uploadDraft } from "../../shared/editor/uploadFile"
import { SuggestionEdit } from "./SuggestionEdit"

// The editor is there at once, as if writing had started.
vi.mock("../../shared/editor/LazyTextEditor", async () => ({
    TextEditor: (await import("../../shared/editor/TextEditor")).TextEditor,
}))
vi.mock("../../shared/editor/uploadFile", () => ({ uploadDraft: vi.fn() }))
vi.mock("../../shared/api/hooks/wiki", async (original) => ({
    ...(await original<object>()),
    checkTextFiles: async () => ({ files: [] }),
}))

const ana = "0b6a1c6e-1f43-4c7c-9a8f-6f4e2a1d9c01"
const file = "0b6a1c6e-1f43-4c7c-9a8f-6f4e2a1d9c02"
const link = "[#ATL-3](item:0b6a1c6e-1f43-4c7c-9a8f-6f4e2a1d9c03)"
const mention = `[@Ana Lima](person:${ana})`
const none = () => ({ top: 0, bottom: 0, left: 0, right: 0, width: 0, height: 0 }) as DOMRect

beforeAll(() => {
    // jsdom lays nothing out and has no Popover API.
    Range.prototype.getBoundingClientRect = none
    Range.prototype.getClientRects = () => [] as unknown as DOMRectList
    document.elementFromPoint = () => null
    HTMLElement.prototype.showPopover = function () {}
    const watcher = class {
        observe() {}
        unobserve() {}
        disconnect() {}
    }
    vi.stubGlobal("IntersectionObserver", watcher)
    vi.stubGlobal("ResizeObserver", watcher)
})

const send = vi.spyOn(pilotApi, "editAction")
beforeEach(() => void send.mockReset().mockResolvedValue())

function open(texts: Record<string, string>) {
    const client = new QueryClient({
        defaultOptions: { queries: { staleTime: Infinity, retry: false } },
    })
    const person = { id: ana, name: "Ana Lima", assignable: true }
    client.setQueryData(projectPeopleOptions("kam", "ATL").queryKey, {
        people: [{ ...person, bot: false, botKey: "", readOnly: "" }],
    } as never)
    const suggestion: ShownAction = {
        call: "r1",
        request: null,
        id: "s1",
        kind: "create_item",
        direct: false,
        needs: [],
        item: "",
        new: true,
        project: "ATL",
        projectName: "Atlas",
        status: "open",
        title: "",
        fields: Object.entries(texts).map(([name, value]) => ({
            name,
            old: "",
            new: value,
            optional: false,
        })),
    }
    const close = vi.fn()
    render(
        <QueryClientProvider client={client}>
            <SuggestionEdit suggestion={suggestion} workspace="kam" chat="c1" close={close} />
            <ConfirmDialog />
        </QueryClientProvider>,
    )
    return close
}

const editor = (name: string) =>
    (screen.getByRole("textbox", { name, hidden: true }) as HTMLElement & { editor: Editor }).editor
const write = (name: string, text: string) =>
    act(() => void editor(name).chain().focus("end").insertContent(text).run())
const press = (name: string) => fireEvent.click(screen.getByRole("button", { name, hidden: true }))
const saved = () => send.mock.calls[0][0].body

describe("Editing a suggestion", () => {
    it("keeps mentions and links to items when the text around them changes", async () => {
        const close = open({
            title: "Slow page",
            description: `Ask ${mention} about ${link}.`,
            comment: `See ${link}`,
        })
        write("Description", " Soon")
        fireEvent.change(screen.getByLabelText("Title"), { target: { value: "Slow start page" } })
        press("Save")
        await waitFor(() => expect(close).toHaveBeenCalledOnce())
        expect(saved()).toEqual({
            title: "Slow start page",
            description: `Ask ${mention} about ${link}. Soon`,
            comment: `See ${link}`,
        })
    })

    it("mentions a member of the suggestion's project who is picked after @", async () => {
        open({ description: "Ask" })
        write("Description", " @an")
        fireEvent.keyDown(editor("Description").view.dom, { key: "Enter" })
        press("Save")
        await waitFor(() => expect(send).toHaveBeenCalledOnce())
        expect(saved()?.description).toBe("Ask " + mention)
    })

    it("puts an uploaded picture in the text", async () => {
        vi.mocked(uploadDraft).mockResolvedValue(file)
        open({ description: "Broken" })
        fireEvent.change(document.querySelector('input[type="file"]')!, {
            target: { files: [new File(["x"], "shot.png", { type: "image/png" })] },
        })
        await waitFor(() =>
            expect(document.querySelector<HTMLInputElement>('[name="description"]')!.value).toMatch(
                `](file:${file})`,
            ),
        )
        press("Save")
        await waitFor(() => expect(send).toHaveBeenCalledOnce())
        expect(saved()?.description).toContain(`](file:${file})`)
    })

    it("saves with Ctrl+Enter and leaves the selected text alone", async () => {
        open({ title: "Slow page", description: "Slow page" })
        fireEvent.change(screen.getByLabelText("Title"), { target: { value: "Other" } })
        act(() => void editor("Description").chain().focus().selectAll().run())
        fireEvent.keyDown(editor("Description").view.dom, { key: "Enter", ctrlKey: true })
        await waitFor(() => expect(send).toHaveBeenCalledOnce())
        expect(saved()).toEqual({ title: "Other", description: "Slow page" })
    })

    it("asks before Escape in the editor closes it with changes", async () => {
        const close = open({ description: "Slow page" })
        write("Description", " today")
        fireEvent.keyDown(editor("Description").view.dom, { key: "Escape" })
        expect(await screen.findByText("Close without saving?")).toBeTruthy()
        expect(close).not.toHaveBeenCalled()
    })

    it("closes at once without changes, and asks first with them", async () => {
        const close = open({ title: "Slow page" })
        press("Cancel")
        expect(close).toHaveBeenCalledOnce()
        fireEvent.change(screen.getByLabelText("Title"), { target: { value: "Other" } })
        press("Cancel")
        fireEvent.click(await screen.findByText("Keep editing"))
        expect(close).toHaveBeenCalledOnce()
        press("Close")
        fireEvent.click(await screen.findByText("Discard changes"))
        expect(close).toHaveBeenCalledTimes(2)
        expect(send).not.toHaveBeenCalled()
    })

    it("stays open with the reason when kam refuses", async () => {
        send.mockRejectedValue(new Error("This suggestion can no longer be changed."))
        const close = open({ title: "Slow page" })
        fireEvent.change(screen.getByLabelText("Title"), { target: { value: "Other" } })
        press("Save")
        expect(await screen.findByText("This suggestion can no longer be changed.")).toBeTruthy()
        expect(close).not.toHaveBeenCalled()
    })

    it("writes the comment in a box whose height can be changed, as in the item panel", async () => {
        open({ description: "Slow page", comment: "Done" })
        const grips = screen.getAllByRole("separator", { hidden: true })
        expect(grips.map((grip) => grip.getAttribute("aria-label"))).toEqual(["Height of comment"])
        fireEvent.keyDown(grips[0], { key: "ArrowDown" })
        expect(grips[0].getAttribute("aria-valuenow")).toBe("84")
        write("Comment", " now")
        press("Save")
        await waitFor(() => expect(send).toHaveBeenCalledOnce())
        expect(saved()).toEqual({ description: "Slow page", comment: "Done now" })
    })

    it("does not send an empty comment", () => {
        open({ comment: "Done" })
        act(() => void editor("Comment").commands.clearContent(true))
        press("Save")
        expect(screen.getByText("Write a comment before posting.")).toBeTruthy()
        expect(send).not.toHaveBeenCalled()
    })
})
