import { fireEvent, screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { detailOf, renderPanel } from "./testing"
import { RelatedItems } from "./RelatedItems"
import { relationLabel, type Relation } from "./relationKinds"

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

describe("The related items in the side column", () => {
    it("removes a relationship, as a change that touches other items", async () => {
        const remove = vi.spyOn(itemsApi, "removeRelation").mockResolvedValue(undefined as never)
        renderPanel(<RelatedItems />, linked)
        expect(screen.getByRole("heading", { name: "Blocked by" })).toBeTruthy()
        await userEvent.click(
            screen.getByRole("button", { name: "Remove relationship with ATL-3" }),
        )
        await waitFor(() =>
            expect(remove).toHaveBeenCalledWith({ key: "ATL", item: "i1", relation: "r1" }),
        )
    })

    it("says that a duplicate is unlinked by reopening it", () => {
        renderPanel(<RelatedItems />, {
            ...(linked as object),
            detail: detailOf({
                relations: [relation({ kind: "duplicate", directed: true, locked: true })],
            }),
        })
        expect(screen.getByText("Reopen the duplicate to unlink")).toBeTruthy()
        expect(screen.queryByRole("button", { name: /Remove relationship/ })).toBeNull()
        expect(screen.queryByRole("button", { name: /Edit relationship/ })).toBeNull()
    })

    it("adds a relation in a dialog, once an item is chosen", async () => {
        const [setEditing, setKind, setOtherId] = [vi.fn(), vi.fn(), vi.fn()]
        renderPanel(<RelatedItems />, {
            ...(linked as object),
            relationEditor: {
                editing: "new",
                setEditing,
                kind: "related",
                setKind,
                otherId: "",
                setOtherId,
                manage: vi.fn(),
            },
        } as never)
        const dialog = within(await screen.findByRole("dialog", { hidden: true }))
        expect(dialog.getByText("Add relation", { selector: "h2" })).toBeTruthy()
        const add = dialog.getByRole("button", { hidden: true, name: "Add relation" })
        expect((add as HTMLButtonElement).disabled).toBe(true)
        fireEvent.click(dialog.getByRole("radio", { hidden: true, name: "Blocks" }))
        expect(setKind).toHaveBeenCalledWith("blocks")
        fireEvent.click(dialog.getByRole("option", { hidden: true, name: /Deploy/ }))
        expect(setOtherId).toHaveBeenCalledWith("i3")
        await userEvent.click(dialog.getByRole("button", { hidden: true, name: "Cancel" }))
        expect(setEditing).toHaveBeenCalledWith(null)
    })
})
