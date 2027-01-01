import { fireEvent, render, screen } from "@testing-library/react"
import { afterEach, expect, it, vi } from "vitest"
import { Question } from "./Message"

afterEach(() => vi.unstubAllGlobals())

const preview = () => screen.getByRole("dialog", { hidden: true }).textContent

function question() {
    Element.prototype.scrollTo = () => {}
    vi.stubGlobal(
        "IntersectionObserver",
        class {
            observe() {}
            disconnect() {}
        },
    )
    render(
        <Question
            text="Look at these"
            chat="c1"
            files={[
                { id: "f1", name: "error.log", mediaType: "text/plain", size: 42 },
                { id: "f2", name: "firmware.bin", mediaType: "application/octet-stream", size: 9 },
                {
                    id: "00000000-0000-0000-0000-000000000000",
                    name: "build.zip",
                    mediaType: "application/zip",
                    size: 120_000_000,
                    missing: true,
                },
            ]}
        />,
    )
}

it("downloads a file of a question only by its icon, and names one kam does not have without either", () => {
    question()
    const links = screen.getAllByRole("link")
    expect(links.map((link) => link.getAttribute("aria-label"))).toEqual([
        "Download error.log",
        "Download firmware.bin",
    ])
    expect(links[0]?.getAttribute("href")).toBe("/api/v1/pilot/sessions/c1/files/f1")
    expect(screen.getByText("build.zip")).toBeTruthy()
    expect(screen.getByText("Not in kam")).toBeTruthy()
    expect(screen.queryByRole("button", { name: "Preview build.zip" })).toBeNull()
})

it("opens a file of a question in the preview, which says when there is none and goes on to the next file", () => {
    vi.stubGlobal(
        "fetch",
        vi.fn(() => Promise.resolve(new Response("boom", { status: 200 }))),
    )
    question()
    fireEvent.click(screen.getByRole("button", { name: "Preview firmware.bin" }))
    expect(preview()).toContain("firmware.bin")
    expect(preview()).toContain("2 / 2")
    expect(preview()).toContain("No preview for this file")
    fireEvent.click(screen.getByRole("button", { name: "Next file", hidden: true }))
    expect(preview()).toContain("1 / 2")
    expect(preview()).toContain("error.log")
})
