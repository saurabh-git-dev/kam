import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { wikiApi } from "../api/hooks/wiki"
import { isSvg, kind, Thumb, Viewer } from "./Attachments"
import { maxSvg } from "./safeSvg"
import { TextFile } from "./TextFile"

const { copy } = vi.hoisted(() => ({ copy: vi.fn(async () => {}) }))
vi.mock("../lib/copy", () => ({ copy }))

const src = "/api/v1/files/s1"
const source =
    '<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"><script>alert(1)</script><polygon points="0,0 9,0 9,9"/></svg>'
const file = {
    id: "s1",
    fileName: "logo.svg",
    sizeBytes: source.length,
    mediaType: "text/plain",
    sha256: "",
    modifiedMs: 0,
    uploader: "Ada",
    createdAt: "2026-01-02T10:00:00Z",
}

let see: () => void
const fetched = vi.fn<typeof fetch>()
beforeEach(() => {
    const watching: (() => void)[] = []
    see = () => act(() => watching.forEach((one) => one()))
    vi.stubGlobal(
        "IntersectionObserver",
        class {
            constructor(tell: (entries: { isIntersecting: boolean }[]) => void) {
                watching.push(() => tell([{ isIntersecting: true }]))
            }
            observe() {}
            disconnect() {}
        },
    )
    fetched.mockReset().mockImplementation(async () => new Response(source))
    vi.stubGlobal("fetch", fetched)
    Element.prototype.scrollTo = function () {}
    HTMLElement.prototype.showPopover = function () {}
})

function show(what: React.ReactNode) {
    return render(<QueryClientProvider client={new QueryClient()}>{what}</QueryClientProvider>)
}
const pictures = () => [...document.querySelectorAll("img")].map((one) => one.getAttribute("src"))
function expectSafe() {
    expect(pictures()).toHaveLength(1)
    const picture = decodeURIComponent(pictures()[0]!)
    expect(picture).toMatch(/^data:image\/svg\+xml;charset=utf-8,<svg/)
    expect(picture).toContain("<polygon")
    expect(picture).not.toMatch(/script|onload|alert/)
    expect(document.querySelector("script, polygon")).toBeNull()
}

describe("an attached SVG file", () => {
    it("is known by its name and a type that fits", () => {
        const known = [
            "a.SVG text/xml",
            "a.svg image/svg+xml",
            "a.svg image/png",
            "a.txt text/plain",
        ]
        expect(
            known.filter((one) => {
                const [fileName, mediaType] = one.split(" ")
                return isSvg({ fileName, mediaType })
            }),
        ).toEqual(known.slice(0, 2))
        expect(kind(file)).toBe("image")
    })

    it("shows as a cleaned thumbnail, read only once it is in view", async () => {
        show(<Thumb file={file} src={src} report={() => {}} layout="grid" />)
        expect(fetched).not.toHaveBeenCalled()
        see()
        await waitFor(expectSafe)
        expect(fetched).toHaveBeenCalledTimes(1)
    })

    it("keeps its icon when it is refused, and says so", async () => {
        const report = vi.fn()
        fetched.mockImplementation(async () => new Response("<!DOCTYPE svg>" + source))
        show(<Thumb file={file} src={src} report={report} layout="grid" />)
        see()
        // The second call asks whether the file is lost.
        await waitFor(() => expect(fetched).toHaveBeenCalledTimes(2))
        expect(pictures()).toEqual([])
        expect(document.querySelector("svg.lucide")).toBeTruthy()
        expect(report.mock.calls).toEqual([["This SVG can’t be shown safely"]])
    })

    it("shows in a text once it is in view, and as a card when it is too large", async () => {
        const stored = vi.spyOn(wikiApi, "textFiles")
        stored.mockResolvedValue({ items: [file] } as never)
        const { unmount } = show(<TextFile id="s1" name="logo.svg" />)
        await screen.findByRole("button", { name: "Open logo.svg" })
        expect(fetched).not.toHaveBeenCalled()
        see()
        await waitFor(expectSafe)
        unmount()

        fetched.mockClear()
        stored.mockResolvedValue({ items: [{ ...file, id: "s2", sizeBytes: maxSvg + 1 }] } as never)
        show(<TextFile id="s2" name="logo.svg" />)
        await screen.findByRole("button", { name: "Open logo.svg" })
        see()
        const link = await screen.findByRole("link", { name: "Download logo.svg" })
        expect(link.getAttribute("href")).toBe("/api/v1/files/s2")
        expect(link.textContent).toContain("This SVG can’t be shown safely")
        expect(fetched).not.toHaveBeenCalled()
        expect(pictures()).toEqual([])
    })

    it("does not call a file unsafe that could not be read", async () => {
        const report = vi.fn()
        fetched.mockImplementation(async () => new Response(null, { status: 502 }))
        show(<Thumb file={file} src={src} report={report} layout="grid" />)
        see()
        await waitFor(() => expect(fetched).toHaveBeenCalledTimes(2))
        expect(report).not.toHaveBeenCalled()
    })

    it("says in the preview that it is refused", async () => {
        fetched.mockImplementation(async () => new Response("<!DOCTYPE svg>" + source))
        show(
            <Viewer
                file={file}
                src={src}
                count={1}
                index={0}
                move={() => {}}
                close={() => {}}
                meta=""
                report={() => {}}
            />,
        )
        expect(await screen.findByText("This SVG can’t be shown safely")).toBeTruthy()
        expect(pictures()).toEqual([])
    })

    it("has its source in the preview, and downloads as it was", async () => {
        show(
            <Viewer
                file={file}
                src={src}
                count={1}
                index={0}
                move={() => {}}
                close={() => {}}
                meta=""
                report={() => {}}
            />,
        )
        const open = await screen.findByRole("button", { name: "Show source", hidden: true })
        expectSafe()
        fireEvent.click(open)
        expect(document.querySelector("pre")!.textContent).toBe(source)
        expectSafe()
        fireEvent.click(screen.getByRole("button", { name: "Copy source", hidden: true }))
        await waitFor(() => expect(copy).toHaveBeenCalledWith(source))
        const download = screen.getByRole("link", { name: "Download", hidden: true })
        expect(download.getAttribute("href")).toBe(src)
        expect(download.getAttribute("download")).toBe("logo.svg")
    })
})
