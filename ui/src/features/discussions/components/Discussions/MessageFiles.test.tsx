import type { MessageFile } from "@kam/api"
import { screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { MessageRow } from "./MessageRow"
import { messageOf, show } from "./testing"

const fileOf = (name: string, change: Partial<MessageFile> = {}): MessageFile => ({
    name,
    size: 2048,
    mediaType: "application/zip",
    state: "stored",
    url: "/api/v1/discussions/channels/c1/files/" + name,
    ...change,
})
const row = (files: MessageFile[], text = "See these", url = "https://chat.example/m1") =>
    show(<MessageRow message={messageOf("1", text, { files, url })} source="slack" />)

beforeEach(() => {
    // The viewer scrolls its stage, which jsdom cannot.
    Element.prototype.scrollTo = () => {}
    vi.stubGlobal(
        "IntersectionObserver",
        class {
            observe() {}
            disconnect() {}
        },
    )
})
afterEach(() => vi.unstubAllGlobals())

describe("The files of a message", () => {
    it("opens every stored file in the viewer, a picture, a video and any other alike", async () => {
        row([
            fileOf("screen.png", { mediaType: "image/png" }),
            fileOf("demo.mp4", { mediaType: "video/mp4" }),
            fileOf("logs.zip"),
        ])
        // No stored file is only a row to download.
        expect(screen.queryByRole("list", { name: "Files" })).toBeNull()
        for (const name of ["screen.png", "demo.mp4", "logs.zip"])
            expect(await screen.findByRole("button", { name: "Preview " + name })).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Preview demo.mp4" }))
        const viewer = within(await screen.findByRole("dialog", { hidden: true }))
        expect(viewer.getByText("2 / 3")).toBeTruthy()
        expect(
            viewer.getByRole("link", { hidden: true, name: "Download" }).getAttribute("href"),
        ).toBe("/api/v1/discussions/channels/c1/files/demo.mp4")
    })

    it("says that a file is being fetched, with nothing to open yet", async () => {
        row([fileOf("screen.png", { mediaType: "image/png", state: "waiting", url: "" })], "")
        expect(await screen.findByText("screen.png")).toBeTruthy()
        expect(screen.getByText("2 KB · Being fetched")).toBeTruthy()
        expect(screen.queryByRole("button", { name: /Preview/ })).toBeNull()
        expect(screen.queryByRole("link", { name: /Download|Open in/ })).toBeNull()
    })

    it.each([
        ["too_large", "Too large to keep"],
        ["gone", "No longer in the chat service"],
        ["failed", "Could not be fetched"],
        ["off", "Files were not kept here"],
        ["secret", "Not kept: it seems to contain a password or key"],
    ] as const)("names a file that is not kept (%s), why, and where it is", async (state, why) => {
        row([fileOf("big.mov", { state, size: 0, url: "" })])
        const line = (await screen.findByText("big.mov")).closest("li") as HTMLElement
        expect(within(line).getByText(why)).toBeTruthy()
        expect(line.className).toContain("border-dashed")
        expect(within(line).getByRole("link", { name: "Open in Slack" }).getAttribute("href")).toBe(
            "https://chat.example/m1",
        )
        expect(within(line).queryByRole("link", { name: /Download/ })).toBeNull()
    })
})
