import { Button, Input, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Pencil } from "@kam/ui/icons"
import { useState } from "react"
import { useItemPanelEdit } from "../../hooks/useItemPanelEdit"
import { usePanel } from "./context"

const headingLook =
    "min-w-0 flex-1 font-heading text-xl leading-snug font-extrabold wrap-anywhere text-ink"

/** The title, at the top of the main column, where it stays while the feed scrolls: two lines at most once the feed is scrolled. */
export function Title({ short = false }: { short?: boolean }) {
    const { detail, items, id, canEdit, busy } = usePanel()
    const { update } = useItemPanelEdit()
    const [renaming, setRenaming] = useState(false)
    // Read when the pointer comes, so the tooltip shows only while the two lines cut the title.
    const [cut, setCut] = useState(false)
    const title = detail?.title ?? items.find((row) => row.id === id)?.title
    if (!title) return null
    if (renaming && detail)
        return (
            <form
                className="flex flex-none gap-2 px-4 pt-3 pb-1 max-md:px-3"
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
        <div className="group/title flex flex-none items-start gap-1 px-4 pt-3 pb-1 max-md:px-3">
            <Tooltip delay={400}>
                <TooltipTrigger
                    render={
                        <h2
                            id="item-heading"
                            className={short ? headingLook + " line-clamp-2" : headingLook}
                            onPointerEnter={(e) =>
                                setCut(
                                    e.currentTarget.scrollHeight > e.currentTarget.clientHeight + 1,
                                )
                            }
                        >
                            {title}
                        </h2>
                    }
                />
                {short && cut && <TooltipContent>{title}</TooltipContent>}
            </Tooltip>
            {detail && canEdit && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    className="opacity-0 group-hover/title:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100"
                    aria-label="Rename item"
                    onClick={() => setRenaming(true)}
                >
                    <Pencil size={14} />
                </Button>
            )}
        </div>
    )
}
