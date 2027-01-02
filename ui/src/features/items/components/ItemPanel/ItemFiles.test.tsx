import { screen } from "@testing-library/react"
import { describe, expect, it } from "vitest"
import { ItemFiles } from "./ItemFiles"
import { detailOf, renderPanel } from "./testing"

const file = (id: string, fileName: string, commentId = 0) =>
    ({
        id,
        fileName,
        commentId,
        standalone: commentId === 0,
        mediaType: "application/zip",
        sizeBytes: 1,
    }) as never

describe("The files and links in the side column", () => {
    it("lists the item's own files and its links, not a comment's files or images in the text", () => {
        renderPanel(<ItemFiles description="![shot](/files/inline-1)" />, {
            detail: detailOf({
                attachments: [
                    file("own-1", "notes.zip"),
                    file("c-1", "reply.png", 7),
                    file("inline-1", "shot.png"),
                ],
                links: [
                    {
                        id: "l1",
                        url: "https://example.com/a",
                        title: null,
                        addedBy: "Ada",
                        createdAt: "2026-12-20T10:00:00Z",
                    },
                    {
                        id: "l2",
                        url: "https://x.test",
                        title: "Spec",
                        addedBy: "Ada",
                        createdAt: "2026-12-20T10:00:00Z",
                    },
                ],
            }),
        })
        const names = screen.getAllByRole("listitem").map((row) => row.textContent)
        expect(names).toEqual(["notes.zip", "https://example.com/a", "Spec"])
        expect(screen.getByRole("button", { name: "Attach a file or link" })).toBeTruthy()
    })

    it("offers only to attach while there are none, and says so to who may only read", () => {
        const { container, unmount } = renderPanel(<ItemFiles description="" />, {
            detail: detailOf({ attachments: [], links: [] }),
        })
        expect(container.textContent).toBe("Attach a file or link")
        unmount()
        renderPanel(<ItemFiles description="" />, {
            canEdit: false,
            detail: detailOf({ attachments: [], links: [] }),
        })
        expect(screen.getByText("No files or links")).toBeTruthy()
    })
})
