import type { BulkEditPropertiesInput } from "@kam/api"
import { useEffect, useState } from "react"
import { itemsApi } from "../../../shared/api/hooks/items"
import { confirm } from "../../../shared/lib/confirm"
import { sendMove } from "../../items/BlockedWork"
import type { Item } from "../../items/boardDisplay"
import type { BoardPage } from "./useBoardPage"

type Undo = { text: string; run: () => Promise<unknown> }

/** Calls one change per group of items that had the same value, such as a status, to put each group back. */
async function eachGroup(
    items: Item[],
    value: (item: Item) => string,
    run: (ids: string[], value: string) => Promise<unknown>,
) {
    const groups = new Map<string, string[]>()
    for (const item of items) groups.set(value(item), [...(groups.get(value(item)) ?? []), item.id])
    for (const [was, group] of groups) await run(group, was)
}

const ids = (items: Item[]) => items.map((item) => item.id)
const plural = (n: number) => n + (n === 1 ? " item" : " items")

/**
 * Changes of the selected items, each with a way back for a few seconds. When filters hide some selected items,
 * a change asks whether to include them.
 */
export function useBulkChange({ data, view, selection, write, projectKey }: BoardPage) {
    const [undo, setUndo] = useState<Undo | null>(null)
    useEffect(() => {
        if (!undo) return
        const timer = window.setTimeout(() => setUndo(null), 8000)
        return () => window.clearTimeout(timer)
    }, [undo])
    const key = projectKey
    const selected = data.items.filter((item) => selection?.has(item.id))
    const shown = new Set(view.visibleItems.map((item) => item.id))
    const hidden = selected.filter((item) => !shown.has(item.id))
    // Each change runs on the items it is given and says how to put them back.
    function change(
        what: string,
        run: (items: Item[]) => Promise<unknown>,
        back: (items: Item[]) => () => Promise<unknown>,
    ) {
        const go = (items: Item[]) => {
            const before = items.map((item) => ({ ...item }))
            write.mutate(() => run(items), {
                onSuccess: () =>
                    setUndo({ text: what + " of " + plural(items.length), run: back(before) }),
            })
        }
        if (!hidden.length) return go(selected)
        confirm(
            {
                title: "Change " + plural(selected.length) + "?",
                about: "Filters hide " + plural(hidden.length) + " of the selected ones.",
                action: "Change all " + selected.length,
                other: {
                    action: "Only the shown ones",
                    go: () => go(selected.filter((item) => shown.has(item.id))),
                },
            },
            () => go(selected),
        )
    }
    const move = (itemIds: string[], stateId: string) =>
        sendMove((anyway) => itemsApi.bulkMove({ key, body: { itemIds, stateId, anyway } }))
    const properties = (itemIds: string[], body: Omit<BulkEditPropertiesInput, "itemIds">) =>
        itemsApi.bulkEditProperties({ key, body: { itemIds, ...body } })
    // A person or a label goes onto every item, or off all of them when every item has it.
    function toggle(
        what: string,
        has: (item: Item) => boolean,
        set: (item: Item, on: boolean) => Promise<unknown>,
    ) {
        const on = !selected.every(has)
        change(
            what,
            async (items) => {
                for (const item of items) if (has(item) !== on) await set(item, on)
            },
            (items) => async () => {
                for (const item of items) if (has(item) !== on) await set(item, !on)
            },
        )
    }
    const plan = (item: Item, part: { cycleId?: string | null; moduleId?: string | null }) =>
        itemsApi.planItem({
            key,
            item: item.id,
            body: {
                cycleId: item.cycleId ?? undefined,
                moduleId: item.moduleId ?? undefined,
                ...part,
            },
        })
    return {
        selected,
        hidden,
        undo,
        runUndo: () => {
            if (!undo) return
            write.mutate(undo.run)
            setUndo(null)
        },
        status: (stateId: string) =>
            change(
                "Status",
                (items) => move(ids(items), stateId),
                (items) => () => eachGroup(items, (item) => item.stateId, move),
            ),
        priority: (priority: string) =>
            change(
                "Priority",
                (items) =>
                    properties(ids(items), {
                        priority: priority as BulkEditPropertiesInput["priority"],
                    }),
                (items) => () =>
                    eachGroup(
                        items,
                        (item) => item.priority,
                        (itemIds, was) =>
                            properties(itemIds, {
                                priority: was as BulkEditPropertiesInput["priority"],
                            }),
                    ),
            ),
        due: (dueDate: string) =>
            change(
                "Due date",
                (items) => properties(ids(items), { dueDate }),
                (items) => () =>
                    eachGroup(
                        items,
                        (item) => item.dueDate,
                        (itemIds, was) => properties(itemIds, { dueDate: was }),
                    ),
            ),
        assignee: (personId: string) =>
            toggle(
                "Assignees",
                (item) => item.assigneeIds.includes(personId),
                (item, on) =>
                    itemsApi.setItemAssignee({
                        key,
                        item: item.id,
                        body: { personId, selected: on },
                    }),
            ),
        label: (labelId: string) =>
            toggle(
                "Labels",
                (item) => item.labelIds.includes(labelId),
                (item, on) =>
                    itemsApi.setLabel({ key, item: item.id, body: { labelId, selected: on } }),
            ),
        cycle: (cycleId: string | null) =>
            change(
                "Cycle",
                async (items) => {
                    for (const item of items) await plan(item, { cycleId })
                },
                (items) => async () => {
                    for (const item of items) await plan(item, {})
                },
            ),
        module: (moduleId: string | null) =>
            change(
                "Module",
                async (items) => {
                    for (const item of items) await plan(item, { moduleId })
                },
                (items) => async () => {
                    for (const item of items) await plan(item, {})
                },
            ),
        archive: (archived: boolean) =>
            change(
                archived ? "Archived" : "Restored",
                (items) => itemsApi.archiveItems({ key, body: { itemIds: ids(items), archived } }),
                (items) => () =>
                    itemsApi.archiveItems({
                        key,
                        body: { itemIds: ids(items), archived: !archived },
                    }),
            ),
    }
}

export type BulkChange = ReturnType<typeof useBulkChange>
