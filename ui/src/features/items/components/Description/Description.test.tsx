import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Refused } from "../../../../shared/lib/request"
import { Description } from "."
import { Conflict, saveDescription } from "./save"

afterEach(() => vi.restoreAllMocks())

function show(canEdit: boolean, text = "") {
    const client = new QueryClient()
    return render(
        <QueryClientProvider client={client}>
            <Description
                itemURL="/api/projects/ATL/items/i1"
                text={text}
                canEdit={canEdit}
                canAttach={false}
                people={[]}
                saved={vi.fn()}
                refresh={vi.fn()}
            />
        </QueryClientProvider>,
    )
}

describe("The description of an item", () => {
    it("says there is none to someone who can't write it", () => {
        show(false)
        expect(screen.getByText("No description")).toBeTruthy()
        expect(screen.queryByRole("button", { name: "Add a description…" })).toBeNull()
    })

    it("offers to add one to someone who can", () => {
        show(true)
        expect(screen.getByRole("button", { name: "Add a description…" })).toBeTruthy()
    })
})

describe("Saving a description", () => {
    it("hands back their text when someone else saved first", async () => {
        vi.spyOn(itemsApi, "saveDescription").mockRejectedValue(
            new Refused(409, "Changed", { current: "Their text" } as never),
        )
        const failure = await saveDescription("/api/projects/ATL/items/i1", "Mine", "Old").catch(
            (error: unknown) => error,
        )
        expect(failure).toBeInstanceOf(Conflict)
        expect((failure as Conflict).current).toBe("Their text")
    })

    it("says the draft is kept when kam could not be reached", async () => {
        vi.spyOn(itemsApi, "saveDescription").mockRejectedValue(new TypeError("offline"))
        await expect(saveDescription("/api/projects/ATL/items/i1", "Mine", "Old")).rejects.toThrow(
            "Not saved: kam could not be reached. Your draft is kept in this browser.",
        )
    })

    it("names the files the text shows", async () => {
        const save = vi.spyOn(itemsApi, "saveDescription").mockResolvedValue()
        const id = "0b9e7c2a-5d1f-4a8e-9c3b-2f6d8e1a4b7c"
        await saveDescription("/api/projects/ATL/items/i1", `![a](file:${id}) [a](file:${id})`, "")
        expect(save.mock.calls[0][0].body.files).toEqual([id])
    })
})
