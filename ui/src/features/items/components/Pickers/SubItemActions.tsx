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
import { Plus } from "@kam/ui/icons"
import { useId, useState } from "react"
import { addDialogSize } from "../ItemPanel/styles"
import { rowKey, type Row } from "./rows"

type SubItemAction = { title: string }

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
    const [error, setError] = useState("")
    const key = (row: Row) => rowKey(row, projectKey)
    const parent = items.find((row) => row.id === id)
    const here = parent ? key(parent) : "this item"
    function done() {
        setCreating(false)
        setTitle("")
    }
    function submit(action: SubItemAction) {
        if (!busy) save(action, done, setError)
    }
    return (
        <div className="flex flex-wrap gap-1">
            <Dialog
                open={creating}
                onOpenChange={(open) => {
                    setCreating(open)
                    setTitle("")
                    setError("")
                }}
            >
                <DialogTrigger render={<Button variant="ghost" size="xs" />} disabled={busy}>
                    <Plus size={14} />
                    Add sub-item
                </DialogTrigger>
                <DialogContent size={addDialogSize} className="z-100" overlayClassName="z-90">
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
                            <Button
                                type="button"
                                variant="secondary"
                                onClick={() => setCreating(false)}
                            >
                                Cancel
                            </Button>
                            <Button type="submit" disabled={busy || !title.trim()}>
                                Create sub-item
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>
        </div>
    )
}
