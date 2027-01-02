import { Button, Input } from "@kam/ui"
import { Pencil } from "@kam/ui/icons"
import { useState } from "react"
import { useItemPanelEdit } from "../../hooks/useItemPanelEdit"
import { usePanel } from "./context"

const heading = "line-clamp-3 min-w-0 flex-1 text-lg font-semibold wrap-anywhere text-ink"

/** The title, at the top of the main column, where it stays while the feed scrolls. */
export function Title() {
    const { detail, items, id, canEdit, busy } = usePanel()
    const { update } = useItemPanelEdit()
    const [renaming, setRenaming] = useState(false)
    const title = detail?.title ?? items.find((row) => row.id === id)?.title
    if (!title) return null
    if (renaming && detail)
        return (
            <form
                className="flex flex-none gap-2 border-b border-line px-5 py-3"
                onSubmit={(e) => {
                    e.preventDefault()
                    const next = new FormData(e.currentTarget).get("title")
                    update({ title: String(next).trim() }, () => setRenaming(false))
                }}
            >
                <Input
                    required
                    aria-label="Title"
                    name="title"
                    autoFocus
                    defaultValue={detail.title}
                    maxLength={250}
                    className="min-w-0 flex-1"
                />
                <Button type="submit" disabled={busy} size="sm">
                    Save
                </Button>
                <Button
                    variant="outline"
                    size="sm"
                    type="button"
                    onClick={() => setRenaming(false)}
                >
                    Cancel
                </Button>
            </form>
        )
    return (
        <div className="flex flex-none items-start gap-1 border-b border-line px-5 py-3">
            <h2 id="item-heading" className={heading} title={title}>
                {title}
            </h2>
            {detail && canEdit && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Rename item"
                    onClick={() => setRenaming(true)}
                >
                    <Pencil size={14} />
                </Button>
            )}
        </div>
    )
}
