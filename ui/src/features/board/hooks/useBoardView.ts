import { useEffect, useState } from "react"
import type { RestrictedRef } from "../../items/CardDetails"
import { fieldMatches } from "../../items/Fields"
import {
    groupItems,
    sortItems,
    viewColumns,
    type Display,
    type Item,
    type RelatedItem,
} from "../../items/boardDisplay"
import { olderLeft, type BoardRequest } from "../boardRequest"
import type { Board } from "./useBoardData"

/** A filter on something that is gone goes away too. "none" stands for items without one. */
const known = (value: string | undefined, list: { id: string }[], none = true) =>
    (none && value === "none") || list.some((one) => one.id === value) ? value! : ""
/** Whether an item has one of the chosen ids, or none at all when "none" is chosen; nothing chosen lets all through. */
const hasAny = (chosen: string[], ids: string[]) =>
    !chosen.length || chosen.some((id) => (id === "none" ? !ids.length : ids.includes(id)))
const matches = (filter: string, value: string | null) =>
    !filter || (filter === "none" ? !value : filter === value)

/** What the board shows of its answer: the items that match the filters, in their groups, and what links them. */
export function boardView({
    data,
    display,
    request,
    projectKey,
    search,
    onlyMine,
    priority,
    now,
    only,
}: {
    data: Board
    display: Display
    request: BoardRequest
    projectKey: string
    search: string
    onlyMine: boolean
    priority: string
    now: number
    /** Shows these items and no others, whatever the filters, also archived ones: the Unread filter. */
    only?: ReadonlySet<string>
}) {
    const { states, labels, people, cycles, modules, items: allItems } = data
    // Archived work is loaded only for cycles and modules, so their progress doesn't change. The board leaves it out.
    const items = allItems.filter((item) => !item.archivedAt)
    const left = request.range || only ? {} : (data.older ?? {})
    const isSnoozed = (item: Item) => Date.parse(item.snoozedUntil ?? "") > now
    const blockedLabel = labels.find((label) => label.defaultKey === "blocked")?.id ?? ""
    const isBlocked = (item: Item) =>
        !!item.blockerIds?.length || item.labelIds.includes(blockedLabel)
    // People who can take work, and those who can't any more, such as deleted accounts, while an item still has them.
    const assignable = people.filter(
        (one) =>
            !one.bot && (one.assignable || items.some((item) => item.assigneeIds.includes(one.id))),
    )
    const labelFilters = (display.labels ?? []).filter((id) => known(id, labels))
    const assigneeFilters = (display.assignees ?? []).filter((id) => known(id, assignable))
    const stateFilter = known(display.state, states, false)
    const cycleFilter = known(display.cycle, cycles)
    const moduleFilter = known(display.module, modules)
    const fields = data.fields.filter((field) => !field.archived)
    const fieldFilters = fields.flatMap((field) => {
        const is = display.fieldFilters?.[field.id]
        return is ? [{ id: field.id, is }] : []
    })
    const shownFields = fields.filter((field) => display.fields?.includes(field.id))
    // A view with its own columns hides a status by hiding its column; otherwise cancelled ones hide by choice.
    const ownColumns = !only && display.group === "state" && !!display.columns?.length
    const hiddenStates = new Set(
        ownColumns
            ? [
                  ...display.columns!.filter((c) => c.hidden).flatMap((c) => c.states),
                  ...(display.removed ?? []),
              ]
            : [],
    )
    const shownStates = states.filter((s) =>
        ownColumns
            ? !hiddenStates.has(s.id)
            : !!only || display.showCancelled || s.stateGroup !== "cancelled",
    )
    // Several statuses can be picked; an older display picked one.
    const pickedStates = new Set(
        (display.states ?? []).filter((id) => states.some((s) => s.id === id)),
    )
    if (!pickedStates.size && stateFilter) pickedStates.add(stateFilter)
    const hiddenCancelled = items.filter((i) => !shownStates.some((s) => s.id === i.stateId)).length
    const olderTotal = olderLeft(
        left,
        shownStates.map((state) => state.id),
    )
    const filtered = !!(
        request.search ||
        labelFilters.length ||
        assigneeFilters.length ||
        request.state ||
        pickedStates.size > 0 ||
        request.cycle ||
        request.module ||
        request.priority ||
        request.mine
    )
    const matching = items.filter(
        (item) =>
            // A chosen status shows even when it is a hidden one.
            (pickedStates.size
                ? pickedStates.has(item.stateId)
                : shownStates.some((s) => s.id === item.stateId)) &&
            hasAny(labelFilters, item.labelIds) &&
            hasAny(assigneeFilters, item.assigneeIds) &&
            matches(cycleFilter, item.cycleId) &&
            matches(moduleFilter, item.moduleId) &&
            (display.snooze === "all" || isSnoozed(item) === (display.snooze === "snoozed")) &&
            (!onlyMine || item.assignedToMe) &&
            (!priority || priority === item.priority) &&
            fieldFilters.every(({ id, is }) => fieldMatches(data.fieldValues[item.id]?.[id], is)) &&
            (projectKey + "-" + item.number + " " + item.title)
                .toLowerCase()
                .includes(search.trim().toLowerCase()),
    )
    const visibleItems = sortItems(
        only ? allItems.filter((item) => only.has(item.id)) : matching,
        display.sort,
    )
    const columns = ownColumns
        ? viewColumns(visibleItems, display.columns!, states, display.sort, display.removed)
        : groupItems(visibleItems, display.group, {
              states: shownStates,
              people: assignable,
              labels,
          })

    const restrictedByItem = new Map<string, RestrictedRef[]>()
    for (const ref of data.restrictedRelations ?? []) {
        const group = restrictedByItem.get(ref.itemId) ?? []
        group.push(ref)
        restrictedByItem.set(ref.itemId, group)
    }
    const references = data.references ?? []
    const related = data.related ?? []
    const linkedRows: RelatedItem[] = [...allItems, ...related, ...references]
    const byId = new Map(linkedRows.map((row) => [row.id, row]))
    const childrenByParent = new Map<string, RelatedItem[]>()
    for (const row of linkedRows) {
        if (row.archivedAt || !row.parentId) continue
        const children = childrenByParent.get(row.parentId) ?? []
        children.push(row)
        childrenByParent.set(row.parentId, children)
    }
    return {
        allItems,
        items,
        left,
        isSnoozed,
        isBlocked,
        labelFilters,
        assignable,
        assigneeFilters,
        stateFilter,
        pickedStates,
        ownColumns,
        cycleFilter,
        moduleFilter,
        fields,
        fieldFilters,
        shownFields,
        backlog: states.find((state) => state.stateGroup === "backlog")!,
        shownStates,
        hiddenCancelled,
        olderTotal,
        filtered,
        visibleItems,
        columns,
        byState: columns.some((column) => column.states),
        restrictedByItem,
        references,
        related,
        byId,
        childrenByParent,
    }
}

/** The time the board was last drawn for snoozes: it is drawn again when the next snooze ends. */
export function useSnoozeClock(items: Item[] | undefined) {
    const [clock, setClock] = useState(() => Date.now())
    useEffect(() => {
        const current = Date.now()
        let next = Infinity
        for (const item of items ?? []) {
            const expiration = Date.parse(item.snoozedUntil ?? "")
            if (expiration > current) next = Math.min(next, expiration)
        }
        if (next === Infinity) return
        const timer = window.setTimeout(
            () => setClock(Date.now()),
            Math.min(next - current, 2_147_000_000),
        )
        return () => window.clearTimeout(timer)
    }, [items, clock])
    // oxlint-disable-next-line react/purity -- a redraw for another reason shows the time it happens
    return Math.max(clock, Date.now())
}
