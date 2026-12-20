import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Header } from "./Header"
import type { Layout } from "./HeaderActions"
import { detailOf, renderPanel } from "./testing"

vi.mock("../../../pilot/Summaries", () => ({ ItemSummary: () => null }))
const copy = vi.hoisted(() => vi.fn())
vi.mock("../../../../shared/lib/copy", () => ({ copy }))

const layout = (change: Partial<Layout> = {}): Layout => ({
    split: false,
    canSplit: true,
    toggleSplit: vi.fn(),
    ...change,
})

afterEach(() => vi.restoreAllMocks())

describe("The header of an open item", () => {
    it("renames the item with the title and dates it has", async () => {
        const edit = vi.spyOn(itemsApi, "editItem").mockResolvedValue(undefined as never)
        renderPanel(<Header layout={layout()} />, {
            detail: detailOf({}, { priority: "high", dueDate: "2026-12-24" }),
        })
        expect(screen.getByRole("heading", { name: "Fix the sign-in page" })).toBeTruthy()
        await userEvent.click(screen.getByRole("button", { name: "Rename item" }))
        const title = screen.getByRole("textbox", { name: "Title" })
        await userEvent.clear(title)
        await userEvent.type(title, "  Fix the sign-up page ")
        await userEvent.click(screen.getByRole("button", { name: "Save" }))
        await waitFor(() =>
            expect(edit).toHaveBeenCalledWith({
                key: "ATL",
                item: "i1",
                body: {
                    title: "Fix the sign-up page",
                    priority: "high",
                    startDate: "",
                    dueDate: "2026-12-24",
                },
            }),
        )
        await waitFor(() => expect(screen.queryByRole("textbox", { name: "Title" })).toBeNull())
    })

    it("watches the item and says when it is watched", async () => {
        const watch = vi.spyOn(itemsApi, "watchItem").mockResolvedValue(undefined as never)
        renderPanel(<Header layout={layout()} />)
        const button = screen.getByRole("button", { name: "Watch" })
        expect(button.getAttribute("aria-pressed")).toBe("false")
        await userEvent.click(button)
        await waitFor(() =>
            expect(watch).toHaveBeenCalledWith({
                key: "ATL",
                item: "i1",
                body: { watching: true },
            }),
        )
    })

    it("hides changes from someone who may only read", () => {
        renderPanel(<Header layout={layout()} />, { canEdit: false })
        expect(screen.queryByRole("button", { name: "Rename item" })).toBeNull()
        expect(screen.queryByRole("button", { name: "Archive" })).toBeNull()
        expect(screen.getByRole("button", { name: "Copy item link" })).toBeTruthy()
    })

    it("leads with the link to copy, says it was copied, and offers it to copy by hand when it fails", async () => {
        Object.assign(HTMLElement.prototype, { showPopover: vi.fn(), hidePopover: vi.fn() })
        renderPanel(<Header layout={layout()} />, {
            items: [{ id: "i1", number: 7, title: "Fix the sign-in page" }] as never,
        })
        const buttons = screen.getAllByRole("button")
        expect(buttons[0].getAttribute("aria-label")).toBe("Copy item link")
        expect(buttons[1].getAttribute("aria-label")).toBe("Copy ATL-7")
        copy.mockResolvedValueOnce(undefined)
        await userEvent.click(buttons[0])
        expect(copy).toHaveBeenCalledWith(expect.stringContaining("ATL-7"))
        expect(await screen.findByText("Link copied")).toBeTruthy()
        expect(screen.queryByRole("textbox", { name: "Item link" })).toBeNull()
        copy.mockRejectedValueOnce(new Error("blocked"))
        await userEvent.click(buttons[0])
        expect(await screen.findByRole("textbox", { name: "Item link" })).toBeTruthy()
    })

    it("has no display options", () => {
        renderPanel(<Header layout={layout()} />)
        expect(screen.queryByRole("button", { name: "Display" })).toBeNull()
    })

    it("offers the split view only when the window is wide enough", async () => {
        const toggleSplit = vi.fn()
        const { unmount } = renderPanel(<Header layout={layout({ toggleSplit })} />)
        await userEvent.click(screen.getByRole("button", { name: "Split view" }))
        expect(toggleSplit).toHaveBeenCalled()
        unmount()
        renderPanel(<Header layout={layout({ canSplit: false })} />)
        expect(screen.queryByRole("button", { name: "Split view" })).toBeNull()
    })

    it("closes the panel", async () => {
        const close = vi.fn()
        renderPanel(<Header layout={layout()} />, { close })
        await userEvent.click(screen.getByRole("button", { name: "Close" }))
        expect(close).toHaveBeenCalled()
    })
})
