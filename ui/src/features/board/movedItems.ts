import type { Column } from "../items/boardDisplay"

/** Where each item stands: the ids of the columns that hold it, several for an item with two assignees or labels. */
export function places(columns: Column[]) {
    const at = new Map<string, string[]>()
    for (const column of columns)
        for (const item of column.items) at.set(item.id, [...(at.get(item.id) ?? []), column.id])
    return at
}

/** The items whose columns changed between two placements. A new item and a gone one did not move. */
export function movedBetween(before: Map<string, string[]>, after: Map<string, string[]>) {
    const moved: string[] = []
    for (const [id, now] of after) {
        const was = before.get(id)
        if (was && was.join() !== now.join()) moved.push(id)
    }
    return moved
}

/** The same columns, under the same ids: a new grouping or view is no move of its items. */
export const sameColumns = (a: Column[], b: Column[]) =>
    a.map((column) => column.id).join() === b.map((column) => column.id).join()

/** An item kept where it was: its columns then, and its place in each. */
export type Held = { columns: string[]; index: Record<string, number> }

export function heldAt(id: string, columns: Column[], wasIn: string[]): Held {
    return {
        columns: wasIn,
        index: Object.fromEntries(
            wasIn.map((columnId) => [
                columnId,
                columns
                    .find((column) => column.id === columnId)
                    ?.items.findIndex((item) => item.id === id) ?? 0,
            ]),
        ),
    }
}

/**
 * The columns as the person sees them: an item held in place stays in its old columns, and moved items put on top
 * come first in their new one, the latest first.
 */
export function landColumns(
    columns: Column[],
    { top, held }: { top: ReadonlyMap<string, number>; held: ReadonlyMap<string, Held> },
): Column[] {
    if (!top.size && !held.size) return columns
    const byId = new Map(columns.flatMap((column) => column.items.map((item) => [item.id, item])))
    return columns.map((column) => {
        let items = column.items.filter(
            (item) => held.get(item.id)?.columns.includes(column.id) ?? true,
        )
        for (const [id, hold] of held) {
            const item = byId.get(id)
            if (!item || !hold.columns.includes(column.id) || items.includes(item)) continue
            items = items.toSpliced(Math.min(hold.index[column.id] ?? 0, items.length), 0, item)
        }
        const first = items
            .filter((item) => top.has(item.id))
            .toSorted((a, b) => top.get(b.id)! - top.get(a.id)!)
        if (first.length) items = [...first, ...items.filter((item) => !top.has(item.id))]
        return { ...column, items }
    })
}
