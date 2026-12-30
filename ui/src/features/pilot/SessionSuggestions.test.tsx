import type { Field, ShownAction } from "@kam/api"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeAll, describe, expect, it, vi } from "vitest"
import { pilotKeys } from "../../shared/api/hooks/pilot"
import { Suggestions } from "./SessionSuggestions"

const field = (name: string, old: string, value: string, optional = false) => ({
    name,
    old,
    new: value,
    optional,
})

const relation = (kind: NonNullable<Field["relation"]>, from: string, to: string) => ({
    ...field("relation", from && "i1", to && "i2"),
    relation: kind,
    oldText: from,
    newText: to,
})

const suggestion = (change: Partial<ShownAction>): ShownAction => ({
    call: "r1",
    request: null,
    id: "s1",
    kind: "update_item",
    direct: false,
    needs: [],
    item: "ATL-7",
    new: false,
    project: "ATL",
    projectName: "kam",
    status: "open",
    title: "Fix the sign-in page",
    fields: [field("priority", "low", "high"), field("description", "", "Read the logs.", true)],
    ...change,
})

function show(rows: ShownAction[]) {
    const client = new QueryClient({
        defaultOptions: { queries: { staleTime: Infinity, retry: false } },
    })
    client.setQueryData(pilotKeys.actions("kam", "c1"), rows)
    return render(
        <QueryClientProvider client={client}>
            <Suggestions workspace="kam" chat="c1" calls={["r1"]} />
        </QueryClientProvider>,
    )
}

describe("Pilot's suggestions", () => {
    // jsdom lays nothing out, so thumbnails never load.
    beforeAll(() =>
        vi.stubGlobal(
            "IntersectionObserver",
            class {
                observe() {}
                disconnect() {}
            },
        ),
    )

    it("shows the changes of one request, with what Pilot left out unticked", () => {
        show([suggestion({}), suggestion({ id: "s2", call: "other", title: "Elsewhere" })])
        const card = screen.getByRole("region", { name: "Suggestions" })
        expect(within(card).getByRole("heading").textContent).toBe("Suggested changes")
        expect(within(card).getAllByRole("listitem", { name: "ATL-7" })).toHaveLength(1)
        expect(screen.queryByText("Elsewhere")).toBeNull()
        const [priority, description] = within(card).getAllByRole("checkbox")
        expect((priority as HTMLInputElement).checked).toBe(true)
        expect((description as HTMLInputElement).checked).toBe(false)
        expect(within(card).getByText("Nothing is saved until you apply it.")).toBeTruthy()
    })

    it("ticks a value on and off, and Apply needs one", async () => {
        show([suggestion({ fields: [field("priority", "low", "high"), field("state", "a", "b")] })])
        const apply = screen.getByRole("button", { name: "Apply: ATL-7" })
        for (const box of screen.getAllByRole("checkbox")) await userEvent.click(box)
        expect((apply as HTMLButtonElement).disabled).toBe(true)
        await userEvent.click(screen.getAllByRole("checkbox")[0])
        expect((apply as HTMLButtonElement).disabled).toBe(false)
    })

    it("offers to apply all when there are several, and says what became of the others", () => {
        show([
            suggestion({}),
            suggestion({ id: "s2", item: "ATL-8" }),
            suggestion({ id: "s3", item: "ATL-9", status: "dismissed" }),
        ])
        expect(screen.getByRole("button", { name: "Apply all 2" })).toBeTruthy()
        const dismissed = screen.getByRole("listitem", { name: "ATL-9" })
        expect(within(dismissed).getByText("Dismissed")).toBeTruthy()
        expect(within(dismissed).queryByRole("button")).toBeNull()
    })

    it("lists the files to attach with their pictures, and unticking one leaves it out", async () => {
        const picture = {
            ...field("file", "", "f1"),
            newText: "screen.png",
            file: { chat: "c1", mediaType: "image/png", size: 2048 },
        }
        const log = {
            ...field("file", "", "f2"),
            newText: "export.log",
            file: { project: "ATL", item: "i7", mediaType: "text/plain", size: 40 },
        }
        show([suggestion({ fields: [field("priority", "low", "high"), picture, log] })])
        const card = screen.getByRole("region", { name: "Suggestions" })
        expect(within(card).getByText("screen.png")).toBeTruthy()
        expect(within(card).getByText("2 KB")).toBeTruthy()
        expect(within(card).getByTitle("export.log")).toBeTruthy()
        const boxes = within(card).getAllByRole("checkbox") as HTMLInputElement[]
        expect(boxes.map((box) => box.checked)).toEqual([true, true, true])
        await userEvent.click(within(card).getByRole("checkbox", { name: /screen\.png/ }))
        expect(boxes.map((box) => box.checked)).toEqual([true, false, true])
    })

    it("names each relation with the other work item, and says which are removed", () => {
        show([
            suggestion({
                fields: [
                    relation("blocked_by", "", "ATL-12"),
                    relation("related", "", "OPS-3"),
                    relation("blocks", "ATL-9", ""),
                    relation("duplicate_of", "", "ATL-3"),
                ],
            }),
        ])
        const card = screen.getByRole("region", { name: "Suggestions" })
        const lines = within(card)
            .getAllByRole("checkbox")
            .map((box) => box.closest("li")!.textContent)
        expect(lines).toEqual([
            "Blocked by ATL-12",
            "Related to OPS-3",
            "Remove link: Blocks ATL-9",
            "Duplicate of ATL-3 (closes it with the Duplicate label)",
        ])
    })

    it("opens the editor in a dialog, and Cancel goes back to the card", async () => {
        show([suggestion({})])
        await userEvent.click(screen.getByRole("button", { name: "Edit: ATL-7" }))
        const dialog = screen.getByRole("dialog", { hidden: true })
        expect(within(dialog).getByText("Edit suggestion for ATL-7")).toBeTruthy()
        expect(
            within(dialog).getByRole("textbox", { name: "Description", hidden: true }).textContent,
        ).toBe("Read the logs.")
        await userEvent.click(within(dialog).getByRole("button", { name: "Cancel", hidden: true }))
        expect(screen.queryByRole("dialog", { hidden: true })).toBeNull()
        expect(screen.getByRole("button", { name: "Apply: ATL-7" })).toBeTruthy()
    })
})
