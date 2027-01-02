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
    Picker,
} from "@kam/ui"
import { Link2, Plus } from "@kam/ui/icons"
import { useId, useState } from "react"
import { inProject, rowKey, type Row } from "./rows"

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
    const [creating, setCreating] = useState(false)
    const [title, setTitle] = useState("")
    const [move, setMove] = useState<Row | null>(null)
    const [error, setError] = useState("")
    const key = (row: Row) => rowKey(row, projectKey)
    const parent = items.find((row) => row.id === id)
    const previous = items.find((row) => row.id === move?.parentId)
    const here = parent ? key(parent) : "this item"
    const rows = candidates(items, projectKey, id)
    function done() {
        setCreating(false)
        setTitle("")
        setMove(null)
    }
    function submit(action: SubItemAction) {
        if (!busy) save(action, done, setError)
    }
    function link(childId: string) {
        const row = rows.find((one) => one.id === childId)
        if (row?.parentId) setMove(row)
        else submit({ childId })
    }
    return (
        <div className="flex flex-wrap gap-1.5">
            <Dialog
                open={creating}
                onOpenChange={(open) => {
                    setCreating(open)
                    setTitle("")
                    setError("")
                }}
            >
                <DialogTrigger render={<Button variant="outline" size="xs" />} disabled={busy}>
                    <Plus size={14} />
                    Create new
                </DialogTrigger>
                <DialogContent size="sm" className="z-100" overlayClassName="z-90">
                    <DialogHeader>
                        <DialogTitle>Create sub-item</DialogTitle>
                        <DialogDescription>{"Add a sub-item to " + here + "."}</DialogDescription>
                    </DialogHeader>
                    <form
                        className="contents"
                        onSubmit={(e) => {
                            e.preventDefault()
                            if (title.trim()) submit({ title: title.trim() })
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
                                    value={title}
                                    onChange={(e) => setTitle(e.target.value)}
                                />
                            </div>
                            {error && <p role="alert">{error}</p>}
                        </DialogBody>
                        <DialogFooter>
                            <Button type="submit" disabled={busy || !title.trim()}>
                                Create sub-item
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>
            <Picker
                label="Find sub-item"
                search
                wide
                disabled={busy}
                emptyText="No eligible items found in accessible projects."
                options={rows.map((row) => ({
                    value: row.id,
                    label: row.title,
                    keywords: key(row),
                    icon: <span className="shrink-0 text-xs text-ink-faint">{key(row)}</span>,
                    hint: row.parentId ? "Has parent" : undefined,
                }))}
                onOpenChange={() => setError("")}
                onChange={link}
                trigger={
                    <Button variant="outline" size="xs">
                        <Link2 size={14} />
                        Link existing
                    </Button>
                }
            />
            <Dialog open={!!move} onOpenChange={(open) => !open && setMove(null)}>
                <DialogContent size="sm" className="z-100" overlayClassName="z-90">
                    <DialogHeader>
                        <DialogTitle>Move sub-item?</DialogTitle>
                        <DialogDescription>
                            {move &&
                                "Move " +
                                    key(move) +
                                    " from " +
                                    (previous ? key(previous) : "its current parent") +
                                    " to " +
                                    here +
                                    "?"}
                        </DialogDescription>
                    </DialogHeader>
                    <DialogBody>
                        <p className="wrap-break-word">{move?.title}</p>
                        {error && <p role="alert">{error}</p>}
                    </DialogBody>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setMove(null)}>
                            Back
                        </Button>
                        <Button
                            disabled={busy}
                            onClick={() => move && submit({ childId: move.id })}
                        >
                            Move sub-item
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
            {error && !creating && !move && <p role="alert">{error}</p>}
        </div>
    )
}
