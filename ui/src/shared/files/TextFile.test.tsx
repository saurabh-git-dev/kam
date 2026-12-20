import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { fireEvent, render, screen } from "@testing-library/react"
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest"
import { wikiApi } from "../api/hooks/wiki"
import { TextFile } from "./TextFile"

const stored = (id: string, fileName: string, mediaType: string) => ({
    id,
    fileName,
    mediaType,
    sizeBytes: 5000,
    sha256: "",
    modifiedMs: 0,
    uploader: "Ada",
    createdAt: "2026-01-02T10:00:00Z",
})

beforeAll(() => {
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
afterEach(() => vi.restoreAllMocks())

function show(id: string, name: string, still = false) {
    render(
        <QueryClientProvider client={new QueryClient()}>
            <TextFile id={id} name={name} still={still} />
        </QueryClientProvider>,
    )
}

describe("a file in text", () => {
    it("says when the file is gone", async () => {
        vi.spyOn(wikiApi, "textFiles").mockResolvedValue({ items: [] } as never)
        show("gone", "old.png")
        expect(await screen.findByText("File unavailable")).toBeTruthy()
    })

    it("opens a picture in the preview", async () => {
        vi.spyOn(wikiApi, "textFiles").mockResolvedValue({
            items: [stored("p1", "sunset.jpg", "image/jpeg")],
        } as never)
        show("p1", "sunset.jpg")
        fireEvent.click(await screen.findByRole("button", { name: "Open sunset.jpg" }))
        expect(screen.getByRole("dialog", { hidden: true }).textContent).toContain("sunset.jpg")
    })

    it("downloads another kind of file from its card", async () => {
        vi.spyOn(wikiApi, "textFiles").mockResolvedValue({
            items: [stored("z1", "data.zip", "application/zip")],
        } as never)
        show("z1", "data.zip")
        const link = await screen.findByRole("link", { name: "Download data.zip" })
        expect(link.getAttribute("href")).toBe("/api/v1/files/z1")
        expect(link.textContent).toContain("5 KB")
    })
})
