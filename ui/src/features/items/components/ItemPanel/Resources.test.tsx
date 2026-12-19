import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Links, Resources } from "./Resources"
import { detailOf, renderPanel } from "./testing"

const withLink = detailOf({
    links: [{ id: "l1", title: "Design notes", url: "https://notes.example.com/sign-in" }],
} as never)

afterEach(() => vi.restoreAllMocks())

describe("Links of an open item", () => {
    it("saves a new link with its title and address, then closes the form", async () => {
        const save = vi.spyOn(itemsApi, "saveItemLink").mockResolvedValue(undefined as never)
        renderPanel(<Links />)
        await userEvent.click(screen.getByRole("button", { name: "Add link" }))
        await userEvent.type(screen.getByLabelText("Link title"), "Spec")
        await userEvent.type(screen.getByLabelText("URL"), "https://example.com/spec")
        await userEvent.click(screen.getByRole("button", { name: "Save link" }))
        await waitFor(() =>
            expect(save).toHaveBeenCalledWith({
                key: "ATL",
                item: "i1",
                body: { title: "Spec", url: "https://example.com/spec" },
            }),
        )
        await waitFor(() => expect(screen.queryByLabelText("Link title")).toBeNull())
    })

    it("shows each link with its host and removes it", async () => {
        const remove = vi.spyOn(itemsApi, "removeItemLink").mockResolvedValue(undefined as never)
        renderPanel(<Links />, { detail: withLink })
        const link = screen.getByRole("link", { name: /Design notes/ })
        expect(link.getAttribute("href")).toBe("https://notes.example.com/sign-in")
        expect(link.textContent).toContain("notes.example.com")
        await userEvent.click(screen.getByRole("button", { name: "Remove Design notes" }))
        await waitFor(() =>
            expect(remove).toHaveBeenCalledWith({ key: "ATL", item: "i1", link: "l1" }),
        )
    })

    it("offers no changes to someone who may only read", () => {
        renderPanel(<Links />, { detail: withLink, canEdit: false })
        expect(screen.queryByRole("button", { name: "Add link" })).toBeNull()
        expect(screen.queryByRole("button", { name: "Remove Design notes" })).toBeNull()
    })
})

describe("The Attachments tab", () => {
    it("says when files exist but storage is not set up", () => {
        renderPanel(<Resources />, {
            canEdit: false,
            detail: detailOf({
                attachmentsEnabled: false,
                attachments: [{ id: "f1", fileName: "a.png" }],
            } as never),
        })
        expect(screen.getByRole("status").textContent).toBe(
            "Attachments are unavailable until storage is configured.",
        )
        expect(screen.queryByRole("region", { name: "Links" })).toBeNull()
    })
})
