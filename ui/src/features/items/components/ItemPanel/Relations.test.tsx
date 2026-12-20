import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { panelDefaults, detailOf, renderPanel } from "./testing"
import { RelatedItems } from "./RelatedItems"
import { relationLabel, type Relation } from "./relationKinds"
import { RelationSummary } from "./RelationSummary"

const row = (id: string, number: number, title: string, parentId: string | null = null) => ({
    id,
    number,
    title,
    parentId,
    stateId: "todo",
    archivedAt: null,
    labelIds: [],
    priority: "none",
    assigneeIds: [],
})
const relation = (change: Partial<Relation>) =>
    ({
        id: "r1",
        kind: "blocks",
        outgoing: true,
        directed: false,
        otherId: "i3",
        otherKey: "ATL",
        number: 3,
        title: "Deploy",
        canEditOther: true,
        locked: false,
        ...change,
    }) as Relation

const linked = {
    items: [
        row("i1", 7, "Fix the sign-in page", "i2"),
        row("i2", 2, "Sign-in"),
        row("i3", 3, "Deploy"),
    ],
    detail: detailOf({ relations: [relation({ outgoing: false })] }),
} as never

afterEach(() => vi.restoreAllMocks())

describe("Relation labels", () => {
    it("reads a relation from this item's side", () => {
        expect(relationLabel(relation({}))).toBe("Blocks")
        expect(relationLabel(relation({ outgoing: false }))).toBe("Blocked by")
        expect(relationLabel(relation({ kind: "implements", outgoing: false }))).toBe(
            "Implemented by",
        )
        expect(
            relationLabel(relation({ kind: "duplicate", directed: true, outgoing: false })),
        ).toBe("Has duplicate")
        expect(relationLabel(relation({ kind: "duplicate", directed: true }))).toBe("Duplicate of")
    })
})

describe("The relations in the overview", () => {
    it("shows chips, named for screen readers, and rows when opened", async () => {
        renderPanel(<RelationSummary />, linked)
        expect(screen.getByRole("link", { name: /Parent Sign-in/ })).toBeTruthy()
        expect(screen.getByRole("link", { name: /Blocked by Deploy/ })).toBeTruthy()
        const toggle = screen.getByRole("button", { name: "Relations" })
        expect(toggle.getAttribute("aria-expanded")).toBe("false")
        await userEvent.click(toggle)
        expect(screen.getByRole("button", { name: "Manage Parent ATL-2" })).toBeTruthy()
        expect(screen.getByRole("button", { name: "Manage Blocked by ATL-3" })).toBeTruthy()
    })

    it("opens the relation in the Relations tab to change it", async () => {
        const defaults = panelDefaults()
        const manage = vi.fn()
        renderPanel(<RelationSummary />, {
            ...(linked as object),
            relationEditor: { ...defaults.relationEditor, manage },
        })
        await userEvent.click(screen.getByRole("button", { name: "Relations" }))
        expect(manage).not.toHaveBeenCalled()
        await userEvent.click(screen.getByRole("button", { name: "Manage Blocked by ATL-3" }))
        expect(manage).toHaveBeenCalledWith("relation-kind", "r1")
        await userEvent.click(screen.getByRole("button", { name: "Manage Parent ATL-2" }))
        expect(manage).toHaveBeenLastCalledWith("relation-parent")
    })

    it("is left out when there is nothing to show or to add", () => {
        const { container } = renderPanel(<RelationSummary />, { canEdit: false })
        expect(container.innerHTML).toBe("")
    })
})

describe("The related items in the Relations tab", () => {
    const search = { setSearch: vi.fn(), failed: false, rows: [], choices: [], childAt: vi.fn() }

    it("removes a relationship, as a change that touches other items", async () => {
        const remove = vi.spyOn(itemsApi, "removeRelation").mockResolvedValue(undefined as never)
        renderPanel(<RelatedItems search={search} />, linked)
        expect(screen.getByText("Blocked by", { selector: "span" })).toBeTruthy()
        await userEvent.click(
            screen.getByRole("button", { name: "Remove relationship with ATL-3" }),
        )
        await waitFor(() =>
            expect(remove).toHaveBeenCalledWith({ key: "ATL", item: "i1", relation: "r1" }),
        )
    })

    it("says that a duplicate is unlinked by reopening it", () => {
        renderPanel(<RelatedItems search={search} />, {
            ...(linked as object),
            detail: detailOf({
                relations: [relation({ kind: "duplicate", directed: true, locked: true })],
            }),
        })
        expect(screen.getByText("Reopen the duplicate to unlink")).toBeTruthy()
        expect(screen.queryByRole("button", { name: /Remove relationship/ })).toBeNull()
        expect(screen.queryByRole("button", { name: /Edit relationship/ })).toBeNull()
    })
})
