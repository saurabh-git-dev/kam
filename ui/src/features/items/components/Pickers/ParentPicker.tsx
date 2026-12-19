import {
    Button,
    Dialog,
    DialogContent,
    DialogDescription,
    DialogTitle,
    DialogTrigger,
} from "@kam/ui"
import { ChevronDown, Search } from "@kam/ui/icons"
import { useState, type ReactNode } from "react"
import { RelationIcon } from "../../RelationIcon"
import { found, rowKey, type Row } from "./rows"
import { caption, list, option, search } from "./styles"

/** The items that may become the parent: not the item, nor anything under it, nor one that can't change. */
function candidates(items: Row[], id: string, parentId: string | null | undefined) {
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
            row.writable !== false &&
            !row.archivedAt &&
            row.id !== parentId,
    )
}

/** The parent of an item, and a dialog to link, change or unlink it. */
export function ParentPicker({
    id,
    items,
    projectKey,
    canEdit,
    busy,
    parentLink,
    save,
    onSearch,
}: {
    id: string
    items: Row[]
    projectKey: string
    canEdit: boolean
    busy: boolean
    parentLink: ReactNode
    save: (id: string, done: () => void, fail: (message: string) => void) => void
    /** Told what is typed, so items of other projects can be searched. */
    onSearch?: (text: string) => void
}) {
    const [open, setOpen] = useState(false)
    const [query, setText] = useState("")
    const setQuery = (text: string) => {
        setText(text)
        onSearch?.(text)
    }
    const [error, setError] = useState("")
    const parentId = items.find((row) => row.id === id)?.parentId
    const parent = items.find((row) => row.id === parentId)
    const matches = open
        ? candidates(items, id, parentId).filter((row) => found(row, projectKey, query))
        : []
    function choose(next: string) {
        if (!busy) save(next, () => setOpen(false), setError)
    }
    const title = parent ? "Change parent" : "Link parent"
    return (
        <>
            <h4 className="flex items-center gap-2 text-sm font-medium">
                <RelationIcon label="Parent" size={15} />
                Parent
            </h4>
            <div className="flex min-w-0 items-center gap-1">
                {parentLink}
                {!canEdit && !parentLink && <span className="text-muted">None</span>}
                {canEdit && (
                    <Dialog
                        open={open}
                        onOpenChange={(v) => {
                            setOpen(v)
                            setQuery("")
                            setError("")
                        }}
                    >
                        <DialogTrigger
                            className="inline-flex min-h-6.5 max-w-full shrink-0 items-center gap-1.25 rounded-md px-1.25 py-0.75 text-[13px] text-muted hover:bg-soft hover:text-foreground aria-expanded:bg-soft aria-expanded:text-foreground"
                            aria-label={title}
                        >
                            {parent ? "Change" : "Link parent"}
                            <ChevronDown size={13} />
                        </DialogTrigger>
                        <DialogContent className="z-80 gap-2 sm:max-w-md" overlayClassName="z-70">
                            <DialogTitle>{title}</DialogTitle>
                            <DialogDescription className="sr-only">
                                Choose a parent for this work item.
                            </DialogDescription>
                            <label className={search}>
                                <Search size={15} />
                                <input
                                    autoFocus
                                    aria-label="Find parent"
                                    type="search"
                                    placeholder="Search by title or ID"
                                    value={query}
                                    onChange={(e) => setQuery(e.target.value)}
                                />
                            </label>
                            <div className={list}>
                                {matches.map((row) => (
                                    <button
                                        className={option}
                                        key={row.id}
                                        disabled={busy}
                                        onClick={() => choose(row.id)}
                                    >
                                        <span className="shrink-0 text-xs text-muted">
                                            {rowKey(row, projectKey)}
                                        </span>
                                        <span className="truncate">{row.title}</span>
                                    </button>
                                ))}
                                {!matches.length && <p className={caption}>No matching items</p>}
                            </div>
                            {parentId && (
                                <Button
                                    variant="outline"
                                    disabled={busy}
                                    onClick={() => choose("")}
                                >
                                    Unlink parent
                                </Button>
                            )}
                            {error && <p role="alert">{error}</p>}
                        </DialogContent>
                    </Dialog>
                )}
            </div>
        </>
    )
}
