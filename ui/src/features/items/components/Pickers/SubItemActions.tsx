import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
    Input,
} from "@kam/ui"
import { Link2, Plus, Search } from "@kam/ui/icons"
import { useId, useState } from "react"
import { found, inProject, rowKey, type Row } from "./rows"
import { caption, list, option, search } from "./styles"

type SubItemAction = { title: string } | { childId: string }

/** The items that may become a sub-item: not the item or one above it, nor one that is in another project or can't change. */
function candidates(items: Row[], projectKey: string, id: string) {
    const byId = new Map(items.map((row) => [row.id, row]))
    const excluded = new Set<string>()
    let cursor: string | null = id
    while (cursor && !excluded.has(cursor)) {
        excluded.add(cursor)
        cursor = byId.get(cursor)?.parentId ?? null
    }
    return items.filter(
        (row) =>
            inProject(row, projectKey) &&
            row.writable !== false &&
            !row.archivedAt &&
            !row.parentRestricted &&
            row.parentId !== id &&
            !excluded.has(row.id),
    )
}

export function SubItemActions({
    id,
    items,
    projectKey,
    busy,
    save,
}: {
    id: string
    items: Row[]
    projectKey: string
    busy: boolean
    save: (action: SubItemAction, done: () => void, fail: (message: string) => void) => void
}) {
    const titleId = useId()
    const [mode, setMode] = useState<"create" | "link" | null>(null)
    const [query, setQuery] = useState("")
    const [move, setMove] = useState<Row | null>(null)
    const [error, setError] = useState("")
    const key = (row: Row) => rowKey(row, projectKey)
    const parent = items.find((row) => row.id === id)
    const previous = items.find((row) => row.id === move?.parentId)
    const options =
        mode === "link"
            ? candidates(items, projectKey, id).filter((row) => found(row, projectKey, query))
            : []
    function reset(next: typeof mode) {
        setMode(next)
        setQuery("")
        setMove(null)
        setError("")
    }
    function submit(action: SubItemAction) {
        if (!busy) save(action, () => reset(null), setError)
    }
    const here = parent ? key(parent) : "this item"
    let description = "Add a sub-item to " + here + "."
    if (move)
        description =
            "Move " +
            key(move) +
            " from " +
            (previous ? key(previous) : "its current parent") +
            " to " +
            here +
            "?"
    return (
        <div className="flex flex-wrap gap-1.5">
            {(["create", "link"] as const).map((kind) => {
                const create = kind === "create"
                let title = move ? "Move sub-item?" : "Link existing item"
                if (create) title = "Create sub-item"
                return (
                    <Dialog
                        key={kind}
                        open={mode === kind}
                        onOpenChange={(open) => reset(open ? kind : null)}
                    >
                        <DialogTrigger
                            render={<Button variant="outline" size="xs" />}
                            disabled={busy}
                        >
                            {create ? <Plus size={14} /> : <Link2 size={14} />}
                            {create ? "Create new" : "Link existing"}
                        </DialogTrigger>
                        <DialogContent size="sm" className="z-100 gap-3" overlayClassName="z-90">
                            <DialogHeader>
                                <DialogTitle>{title}</DialogTitle>
                                <DialogDescription>{description}</DialogDescription>
                            </DialogHeader>
                            {create && (
                                <form
                                    className="contents"
                                    onSubmit={(e) => {
                                        e.preventDefault()
                                        if (query.trim()) submit({ title: query.trim() })
                                    }}
                                >
                                    <DialogBody>
                                        <div>
                                            <label htmlFor={titleId}>Sub-item title</label>
                                            <Input
                                                id={titleId}
                                                autoFocus
                                                required
                                                maxLength={250}
                                                value={query}
                                                onChange={(e) => setQuery(e.target.value)}
                                            />
                                        </div>
                                        {error && <p role="alert">{error}</p>}
                                    </DialogBody>
                                    <DialogFooter>
                                        <Button type="submit" disabled={busy || !query.trim()}>
                                            Create sub-item
                                        </Button>
                                    </DialogFooter>
                                </form>
                            )}
                            {!create && move && (
                                <>
                                    <DialogBody>
                                        <p className="wrap-break-word">{move.title}</p>
                                        {error && <p role="alert">{error}</p>}
                                    </DialogBody>
                                    <DialogFooter>
                                        <Button variant="outline" onClick={() => setMove(null)}>
                                            Back
                                        </Button>
                                        <Button
                                            disabled={busy}
                                            onClick={() => submit({ childId: move.id })}
                                        >
                                            Move sub-item
                                        </Button>
                                    </DialogFooter>
                                </>
                            )}
                            {!create && !move && (
                                <DialogBody>
                                    <label className={search}>
                                        <Search size={15} />
                                        <input
                                            autoFocus
                                            type="search"
                                            aria-label="Find sub-item"
                                            placeholder="Search by title or ID"
                                            value={query}
                                            onChange={(e) => setQuery(e.target.value)}
                                        />
                                    </label>
                                    <div className={list}>
                                        {options.map((row) => (
                                            <button
                                                key={row.id}
                                                className={option}
                                                disabled={busy}
                                                onClick={() =>
                                                    row.parentId
                                                        ? setMove(row)
                                                        : submit({ childId: row.id })
                                                }
                                            >
                                                <span className="shrink-0 text-xs text-muted">
                                                    {key(row)}
                                                </span>
                                                <span className="truncate">{row.title}</span>
                                                {row.parentId && (
                                                    <span className="ml-auto shrink-0 text-xs text-muted">
                                                        Has parent
                                                    </span>
                                                )}
                                            </button>
                                        ))}
                                        {!options.length && (
                                            <p className={caption}>
                                                No eligible items found in accessible projects.
                                            </p>
                                        )}
                                    </div>
                                    {error && <p role="alert">{error}</p>}
                                </DialogBody>
                            )}
                        </DialogContent>
                    </Dialog>
                )
            })}
        </div>
    )
}
