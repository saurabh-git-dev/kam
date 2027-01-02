import { Button, Picker, type ListOption } from "@kam/ui"
import { ChevronDown } from "@kam/ui/icons"
import { useState, type ReactNode } from "react"
import { inProject, rowKey, type Row } from "./rows"
import { none, valueLook } from "../ItemPanel/PropertyRow"

/** The items that may become the parent: not the item, nor anything under it, nor one that is in another project or can't change. */
function candidates(
    items: Row[],
    projectKey: string,
    id: string,
    parentId: string | null | undefined,
) {
    const children = new Map<string, string[]>()
    for (const row of items) {
        if (!row.parentId) continue
        const under = children.get(row.parentId) ?? []
        under.push(row.id)
        children.set(row.parentId, under)
    }
    const excluded = new Set([id])
    for (const ancestor of excluded)
        for (const child of children.get(ancestor) ?? []) excluded.add(child)
    return items.filter(
        (row) =>
            !excluded.has(row.id) &&
            inProject(row, projectKey) &&
            row.writable !== false &&
            !row.archivedAt &&
            row.id !== parentId,
    )
}

export function ParentPicker({
    id,
    items,
    projectKey,
    canEdit,
    busy,
    parentLink,
    save,
}: {
    id: string
    items: Row[]
    projectKey: string
    canEdit: boolean
    busy: boolean
    parentLink: ReactNode
    save: (id: string, done: () => void, fail: (message: string) => void) => void
}) {
    const [error, setError] = useState("")
    const parentId = items.find((row) => row.id === id)?.parentId
    const parent = items.find((row) => row.id === parentId)
    const title = parent ? "Change parent" : "Link parent"
    const options: ListOption[] = candidates(items, projectKey, id, parentId).map((row) => ({
        value: row.id,
        label: row.title,
        keywords: rowKey(row, projectKey),
        icon: <span className="shrink-0 text-xs text-ink-faint">{rowKey(row, projectKey)}</span>,
    }))
    if (parentId) options.unshift({ value: "", label: "Unlink parent" })
    return (
        <>
            <div className="flex min-w-0 items-center gap-1">
                {parentLink}
                {!canEdit && !parentLink && <span className={valueLook}>{none}</span>}
                {canEdit && (
                    <Picker
                        label={title}
                        options={options}
                        search
                        wide
                        disabled={busy}
                        emptyText="No matching items"
                        onOpenChange={() => setError("")}
                        onChange={(next) => {
                            if (!busy) save(next, () => {}, setError)
                        }}
                        trigger={
                            parent ? (
                                <Button variant="ghost" size="xs" aria-label={title} title={title}>
                                    <ChevronDown size={13} />
                                </Button>
                            ) : (
                                <button
                                    type="button"
                                    className={valueLook}
                                    aria-label={title}
                                    title={title}
                                >
                                    {none}
                                </button>
                            )
                        }
                    />
                )}
            </div>
            {error && <p role="alert">{error}</p>}
        </>
    )
}
