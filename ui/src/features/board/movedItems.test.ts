import { describe, expect, it } from "vitest"
import type { Column, Item } from "../items/boardDisplay"
import { heldAt, landColumns, movedBetween, places } from "./movedItems"

const item = (id: string) => ({ id }) as Item
const column = (id: string, ids: string[]): Column => ({
    id,
    name: id,
    value: id,
    items: ids.map(item),
})
const ids = (columns: Column[]) => columns.map((one) => one.items.map((i) => i.id))

describe("moved items", () => {
    it("finds the items whose columns changed, not new ones", () => {
        const before = places([column("todo", ["a", "b"]), column("done", [])])
        const after = places([column("todo", ["b"]), column("done", ["a", "c"])])
        expect(movedBetween(before, after)).toEqual(["a"])
    })

    it("counts an item in each column it belongs to", () => {
        expect(places([column("ann", ["a"]), column("bo", ["a"])]).get("a")).toEqual(["ann", "bo"])
    })

    it("keeps a held item in its old place, and puts moved ones on top", () => {
        const before = [column("todo", ["a", "b", "c"]), column("done", ["d"])]
        const after = [column("todo", ["a", "c"]), column("done", ["d", "b"])]
        const held = new Map([["b", heldAt("b", before, ["todo"])]])
        expect(ids(landColumns(after, { top: new Map(), held }))).toEqual([["a", "b", "c"], ["d"]])
        const top = new Map([["b", 1]])
        expect(ids(landColumns(after, { top, held: new Map() }))).toEqual([
            ["a", "c"],
            ["b", "d"],
        ])
    })
})
