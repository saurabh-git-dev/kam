import { keepPreviousData, useQuery } from "@tanstack/react-query"
import { useEffect, useState } from "react"
import { relationItemsOptions } from "../../../shared/api/hooks/items"
import { referenceState, type ExternalItem, type RelatedItem } from "../boardDisplay"
import { usePanel, type ItemTab } from "../components/ItemPanel/context"
import {
    relationKey,
    type Relation,
    type RelationKind,
} from "../components/ItemPanel/relationKinds"

/** The items this one is linked with that the board knows: its parent, its sub-items and the hidden ones. */
export function useItemPanelLinks() {
    const { items, references, restrictedRefs, id, states, detail } = usePanel()
    const linkedRows: RelatedItem[] = [...items, ...references]
    const planning = items.find((one) => one.id === id)
    const children = linkedRows.filter((row) => row.parentId === id)
    return {
        linkedRows,
        planning,
        parent: linkedRows.find((row) => row.id === planning?.parentId),
        children,
        completedChildren: children.filter(
            (child) => referenceState(child, states)?.stateGroup === "completed",
        ).length,
        relations: detail?.relations ?? [],
        restrictedParent: restrictedRefs.find((r) => r.direction === "Parent"),
        restrictedChildren: restrictedRefs.filter((r) => r.direction === "Sub-item"),
        restrictedBlocks: restrictedRefs.filter(
            (r) => r.direction === "Blocks" || r.direction === "Blocked by",
        ),
    }
}

/** Items of other projects come a page at a time, for what was typed in a picker. */
export function useRelationSearch(enabled: boolean) {
    const { workspace, projectKey, references, id } = usePanel()
    const { linkedRows } = useItemPanelLinks()
    const [search, setSearch] = useState("")
    const [searched, setSearched] = useState("")
    useEffect(() => {
        const timer = window.setTimeout(() => setSearched(search.trim()), 250)
        return () => window.clearTimeout(timer)
    }, [search])
    const candidates = useQuery({
        ...relationItemsOptions(workspace, projectKey, searched),
        enabled,
        select: (rows) => rows as unknown as ExternalItem[],
        placeholderData: keepPreviousData,
    })
    // What was found stays, so an item that was chosen is still there after the next search.
    const [found] = useState(() => new Map<string, ExternalItem>())
    for (const row of candidates.data ?? []) found.set(row.id, row)
    const rows: RelatedItem[] = [
        ...linkedRows,
        ...[...found.values()].filter((row) => !references.some((one) => one.id === row.id)),
    ]
    /** A sub-item, which can be in another project. */
    function childAt(childId: string) {
        const key =
            rows.find((row) => row.id === childId)?.projectKey ??
            references.find((row) => row.id === childId)?.projectKey ??
            projectKey
        return { key, item: childId }
    }
    return {
        setSearch,
        failed: candidates.isError,
        rows,
        choices: rows.filter((row) => row.writable !== false && row.id !== id && !row.archivedAt),
        childAt,
    }
}

export type RelationSearch = ReturnType<typeof useRelationSearch>

/** Which relation is being added or changed. Opening it shows the Relations tab and brings the place into view. */
export function useRelationEditor(relations: Relation[], setTab: (tab: ItemTab) => void) {
    const [editing, setEditing] = useState<string | null>(null)
    const [kind, setKind] = useState<RelationKind>("blocks")
    const [otherId, setOtherId] = useState("")
    function manage(target = "panel-Relations", editor: string | null = null) {
        const existing = relations.find((row) => row.id === editor)
        setKind(existing ? relationKey(existing) : "blocks")
        setOtherId(existing?.otherId ?? "")
        setEditing(editor)
        setTab("Relations")
        requestAnimationFrame(() => {
            const node = document.getElementById(target)
            node?.scrollIntoView({ block: "nearest" })
            node?.focus({ preventScroll: true })
        })
    }
    return { editing, setEditing, kind, setKind, otherId, setOtherId, manage }
}
export type RelationEditor = ReturnType<typeof useRelationEditor>
