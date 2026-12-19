import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import { beforeAll, describe, expect, it, vi } from "vitest"
import { TextEditor } from "../TextEditor"

const old = "3f2a9c1e-5b7d-4e8f-9a0b-1c2d3e4f5a6b"
const edited = "7c1d2e3f-4a5b-4c6d-8e9f-0a1b2c3d4e5f"
const saved = () => (document.querySelector('input[name="text"]') as HTMLInputElement).value

beforeAll(() => {
    // jsdom draws nothing and opens no dialogs. The picture comes from a fake server.
    Range.prototype.getBoundingClientRect = () => new DOMRect()
    Range.prototype.getClientRects = () => [] as unknown as DOMRectList
    document.elementFromPoint = () => null
    HTMLElement.prototype.showPopover = function () {}
    HTMLDialogElement.prototype.showModal = function () {
        this.open = true
    }
    HTMLDialogElement.prototype.close = function () {
        this.open = false
    }
    const draw = new Proxy({}, { get: () => () => {}, set: () => true })
    HTMLCanvasElement.prototype.getContext = (() => draw) as never
    HTMLCanvasElement.prototype.toBlob = function (done) {
        done(new Blob(["png"], { type: "image/png" }))
    }
    vi.stubGlobal("createImageBitmap", async () => ({ width: 400, height: 200, close() {} }))
    vi.stubGlobal("fetch", async (url: string) =>
        url === "/api/v1/files/" + old ? new Response("png") : Promise.reject(Error()),
    )
})

describe("the picture editor", () => {
    it("saves the edited picture as a new version of the old file, in the same place", async () => {
        const upload = vi.fn(async (_file: File, _replaces?: string) => edited)
        render(
            <QueryClientProvider client={new QueryClient()}>
                <TextEditor
                    label="Comment"
                    name="text"
                    upload={upload}
                    defaultValue={"Before ![shot.png](file:" + old + ") after"}
                />
            </QueryClientProvider>,
        )
        fireEvent.click(await screen.findByRole("button", { name: "Edit shot.png" }))
        const width = await screen.findByRole("spinbutton", { name: "Width" })
        expect(screen.getByRole("button", { name: "Save" })).toHaveProperty("disabled", true)
        fireEvent.change(width, { target: { value: "100" } })
        fireEvent.keyDown(width, { key: "Enter" })
        expect(screen.getByRole("spinbutton", { name: "Height" })).toHaveProperty("value", "50")

        fireEvent.click(screen.getByRole("button", { name: "Save" }))
        await waitFor(() => expect(saved()).toBe("Before ![shot.png](file:" + edited + ") after"))
        const [picture, replaces] = upload.mock.calls[0]
        expect(replaces).toBe(old)
        expect(picture.name).toBe("shot.png")
        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("offers the pencil on a picture once its upload has arrived", async () => {
        render(
            <QueryClientProvider client={new QueryClient()}>
                <TextEditor label="Comment" name="text" upload={async () => old} />
            </QueryClientProvider>,
        )
        const shot = new File(["png"], "shot.png", { type: "image/png" })
        fireEvent.change(screen.getByLabelText("Files in comment"), { target: { files: [shot] } })
        await screen.findByRole("button", { name: "Edit shot.png" })
    })

    it("does not offer the pencil on drawings", async () => {
        render(
            <QueryClientProvider client={new QueryClient()}>
                <TextEditor
                    label="Comment"
                    name="text"
                    upload={async () => edited}
                    defaultValue={"![Drawing.excalidraw.png](file:" + old + ")"}
                />
            </QueryClientProvider>,
        )
        await screen.findByRole("button", { name: "Take Drawing.excalidraw.png out of the text" })
        expect(screen.queryByRole("button", { name: "Edit Drawing.excalidraw.png" })).toBeNull()
    })
})
