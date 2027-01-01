import { render, screen } from "@testing-library/react"
import { afterEach, expect, it, vi } from "vitest"
import { Question } from "./Message"

afterEach(() => vi.unstubAllGlobals())

it("links the files of a question, and names one kam does not have without a link", () => {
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
    const links = screen.getAllByRole("link")
    expect(links).toHaveLength(1)
    expect(links[0]?.getAttribute("href")).toBe("/api/v1/pilot/sessions/c1/files/f1")
    expect(screen.getByText("build.zip")).toBeTruthy()
    expect(screen.getByText("Not in kam")).toBeTruthy()
})
