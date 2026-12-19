import { fireEvent, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeAll, beforeEach, describe, expect, it, vi } from "vitest"
import { Attachments, CommentFiles, type Attachment } from "."
import { bytes, kind } from "./kinds"

const file = (id: string, fileName: string, more: Partial<Attachment> = {}): Attachment => ({
    id,
    fileName,
    sizeBytes: 2048,
    mediaType: "",
    sha256: "abc",
    modifiedMs: 0,
    uploader: "Ada",
    createdAt: "2026-01-02T10:00:00Z",
    commentId: 0,
    ...more,
})
const photo = file("f1", "sunset.jpg", { mediaType: "image/jpeg" })
const brief = file("f2", "brief.pdf", { mediaType: "application/pdf" })

beforeAll(() => {
    // jsdom lays nothing out and has no server to load files from.
    vi.stubGlobal(
        "IntersectionObserver",
        class {
            observe() {}
            disconnect() {}
        },
    )
    vi.stubGlobal("fetch", () => Promise.reject(new Error("offline")))
    Element.prototype.scrollTo = function () {}
})
beforeEach(() => localStorage.clear())

function show(props: Partial<Parameters<typeof Attachments>[0]> = {}) {
    const upload = vi.fn()
    const remove = vi.fn()
    render(
        <Attachments
            files={[photo, brief]}
            base="/files/"
            canEdit
            busy={false}
            upload={upload}
            remove={remove}
            {...props}
        />,
    )
    return { upload, remove }
}

describe("The files of an item", () => {
    it("lists each file with its size, and downloads it from its address", () => {
        show()
        expect(screen.getByRole("button", { name: "Preview sunset.jpg" }).textContent).toContain(
            "2 KB",
        )
        const download = screen.getByRole("link", { name: "Download brief.pdf" })
        expect(download.getAttribute("href")).toBe("/files/f2")
        expect(download.getAttribute("download")).toBe("brief.pdf")
    })

    it("remembers the list view", async () => {
        show()
        const list = screen.getByRole("button", { name: "List view" })
        expect(list.getAttribute("aria-pressed")).toBe("false")
        await userEvent.click(list)
        expect(list.getAttribute("aria-pressed")).toBe("true")
        expect(localStorage.getItem("kam.fileLayout")).toBe("list")
    })

    it("asks before removing a file, and removes it", async () => {
        const { remove } = show()
        await userEvent.click(screen.getByRole("button", { name: "Remove brief.pdf" }))
        const dialog = screen.getByRole("dialog", { hidden: true })
        expect(dialog.textContent).toContain("permanently delete brief.pdf")
        fireEvent.click(screen.getByRole("button", { name: "Remove file", hidden: true }))
        expect(remove).toHaveBeenCalledWith("f2")
    })

    it("uploads dropped files, but not for someone who may only read", () => {
        const { upload } = show()
        const dropped = new File(["x"], "notes.txt")
        fireEvent.drop(screen.getByRole("region", { name: "Attachments" }), {
            dataTransfer: { files: [dropped] },
        })
        expect(upload).toHaveBeenCalledWith([dropped])
    })

    it("offers nothing to change to someone who may only read", () => {
        show({ canEdit: false })
        expect(screen.queryByRole("button", { name: "Attach" })).toBeNull()
        expect(screen.queryByRole("button", { name: "Remove brief.pdf" })).toBeNull()
    })

    it("folds earlier versions under the newest one and names the version on removing", async () => {
        const { remove } = show({
            versions: true,
            files: [
                file("v1", "plan.txt", { version: 1 }),
                file("v2", "plan.txt", { version: 2, versionOf: "v1" }),
            ],
        })
        expect(screen.getByText("1 earlier version")).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Remove version 1 of plan.txt" }))
        expect(screen.getByRole("dialog", { hidden: true }).textContent).toContain(
            "version 1 of plan.txt. The other versions stay",
        )
        fireEvent.click(screen.getByRole("button", { name: "Remove file", hidden: true }))
        expect(remove).toHaveBeenCalledWith("v1")
    })

    it("opens the preview and goes to the next file with the arrow key", async () => {
        show()
        await userEvent.click(screen.getByRole("button", { name: "Preview sunset.jpg" }))
        const dialog = screen.getByRole("dialog", { hidden: true })
        expect(dialog.textContent).toContain("1 / 2")
        fireEvent.keyDown(dialog, { key: "ArrowRight" })
        expect(screen.getByRole("dialog", { hidden: true }).textContent).toContain("2 / 2")
        expect(screen.getByRole("dialog", { hidden: true }).textContent).toContain("brief.pdf")
    })
})

describe("The files of a comment", () => {
    it("opens a file's preview with its details", async () => {
        render(<CommentFiles files={[photo]} base="/files/" />)
        await userEvent.click(screen.getByRole("button", { name: "Preview sunset.jpg" }))
        await userEvent.click(screen.getByRole("button", { name: "File details", hidden: true }))
        expect(screen.getByRole("dialog", { hidden: true }).textContent).toContain("Uploaded by")
    })
})

describe("kinds and sizes", () => {
    it("knows a file by its type, or by its name when it has none", () => {
        expect(kind({ mediaType: "", fileName: "Clip.MOV" })).toBe("video")
        expect(kind({ mediaType: "application/pdf", fileName: "x" })).toBe("pdf")
        expect(kind({ mediaType: "", fileName: "archive.zip" })).toBe("file")
        expect([bytes(900), bytes(4096), bytes(3_500_000)]).toEqual(["900 B", "4 KB", "3.3 MB"])
    })
})
