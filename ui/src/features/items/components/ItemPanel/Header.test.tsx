import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Header } from "./Header"
import { renderPanel } from "./testing"
import { Title } from "./Title"

vi.mock("../../../pilot/Summaries", () => ({ ItemSummary: () => null }))
const copy = vi.hoisted(() => vi.fn())
vi.mock("../../../../shared/lib/copy", () => ({ copy }))

afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
})

// The panel's phone width. The menu stays a dropdown, whose rows jsdom can show.
const onPhone = () =>
    vi.stubGlobal("matchMedia", (query: string) =>
        Object.assign(new EventTarget(), { matches: query.includes("767") }),
    )

describe("The header and title of an open item", () => {
    it("watches the item and says when it is watched", async () => {
        const watch = vi.spyOn(itemsApi, "watchItem").mockResolvedValue(undefined as never)
        renderPanel(<Header />)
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
        renderPanel(
            <>
                <Title />
                <Header />
            </>,
            { canEdit: false },
        )
        expect(screen.queryByRole("button", { name: "Archive" })).toBeNull()
        expect(screen.getByRole("button", { name: "Copy item link" })).toBeTruthy()
    })

    it("leads with the project and key, copies the link, and offers it to copy by hand when it fails", async () => {
        Object.assign(HTMLElement.prototype, { showPopover: vi.fn(), hidePopover: vi.fn() })
        renderPanel(<Header />, {
            items: [{ id: "i1", number: 7, title: "Fix the sign-in page" }] as never,
        })
        const crumbs = screen.getByRole("navigation", { name: "Where the item is" })
        expect(crumbs.textContent).toBe("ATLATL-7")
        expect(screen.getAllByRole("button")[0].getAttribute("aria-label")).toBe("Copy ATL-7")
        const link = screen.getByRole("button", { name: "Copy item link" })
        copy.mockResolvedValueOnce(undefined)
        await userEvent.click(link)
        expect(copy).toHaveBeenCalledWith(expect.stringContaining("ATL-7"))
        expect(await screen.findByText("Link copied")).toBeTruthy()
        expect(screen.queryByRole("textbox", { name: "Item link" })).toBeNull()
        copy.mockRejectedValueOnce(new Error("blocked"))
        await userEvent.click(link)
        expect(await screen.findByRole("textbox", { name: "Item link" })).toBeTruthy()
    })

    it("puts watching and the link in More on a phone", async () => {
        onPhone()
        const watch = vi.spyOn(itemsApi, "watchItem").mockResolvedValue(undefined as never)
        renderPanel(<Header />)
        expect(screen.queryByRole("button", { name: "Watch" })).toBeNull()
        expect(screen.queryByRole("button", { name: "Copy item link" })).toBeNull()
        await userEvent.click(screen.getByRole("button", { name: "More" }))
        await userEvent.click(await screen.findByRole("menuitem", { name: "Watch", hidden: true }))
        await waitFor(() =>
            expect(watch).toHaveBeenCalledWith({
                key: "ATL",
                item: "i1",
                body: { watching: true },
            }),
        )
    })

    it("has no display options", () => {
        renderPanel(<Header />)
        expect(screen.queryByRole("button", { name: "Display" })).toBeNull()
    })

    it("closes the panel", async () => {
        const close = vi.fn()
        renderPanel(<Header />, { close })
        await userEvent.click(screen.getByRole("button", { name: "Close" }))
        expect(close).toHaveBeenCalled()
    })
})
