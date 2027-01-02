import { Tooltip, TooltipContent, TooltipTrigger, cn } from "@kam/ui"
import { useState, type KeyboardEvent } from "react"
import { useItemPanelEdit } from "../../hooks/useItemPanelEdit"
import { usePanel } from "./context"
import { TitleEditor, headingLook } from "./TitleEditor"

const editable =
    "cursor-text decoration-line-strong decoration-dashed decoration-1 underline-offset-4 outline-none hover:underline focus-visible:underline"

/** The title, at the top of the main column, where it stays while the feed scrolls: two lines at most once the feed is scrolled. Someone who may edit changes it in place. */
export function Title({ short = false }: { short?: boolean }) {
    const { detail, items, id, canEdit } = usePanel()
    const { update } = useItemPanelEdit()
    const [editing, setEditing] = useState(false)
    // The new title, shown while it is saved.
    const [saving, setSaving] = useState<string>()
    const [failed, setFailed] = useState<{ text: string; error: Error }>()
    // Read when the pointer comes, so the tooltip shows only while the two lines cut the title.
    const [cut, setCut] = useState(false)
    const title = saving ?? detail?.title ?? items.find((row) => row.id === id)?.title
    if (!title) return null
    const mayEdit = !!detail && canEdit
    const edit = () => {
        setFailed(undefined)
        setEditing(true)
    }
    const save = (next: string) => {
        setEditing(false)
        setSaving(next)
        update(
            { title: next },
            () => setSaving(undefined),
            (error) => {
                setSaving(undefined)
                setFailed({ text: next, error })
                setEditing(true)
            },
        )
    }
    const keys = (event: KeyboardEvent<HTMLHeadingElement>) => {
        if (event.key !== "Enter" && event.key !== "F2") return
        event.preventDefault()
        edit()
    }
    if (editing && detail)
        return (
            <div className="flex flex-none px-4 pt-3 pb-1 max-md:px-3">
                <TitleEditor
                    title={detail.title}
                    draft={failed?.text}
                    failure={failed?.error}
                    save={save}
                    leave={() => setEditing(false)}
                />
            </div>
        )
    const tip = cut ? title : mayEdit ? "Edit title" : undefined
    return (
        <div className="flex flex-none items-start px-4 pt-3 pb-1 max-md:px-3">
            <Tooltip delay={400}>
                <TooltipTrigger
                    render={
                        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- a click, Enter or F2 on the heading edits it in place
                        <h2
                            id="item-heading"
                            // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- as above
                            tabIndex={mayEdit ? 0 : undefined}
                            aria-describedby={mayEdit ? "item-title-edit" : undefined}
                            onClick={mayEdit ? edit : undefined}
                            onKeyDown={mayEdit ? keys : undefined}
                            className={cn(
                                headingLook,
                                short && "line-clamp-2",
                                mayEdit && editable,
                            )}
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
                {tip && <TooltipContent>{tip}</TooltipContent>}
            </Tooltip>
            {mayEdit && (
                <span id="item-title-edit" hidden>
                    Edit title: Enter or F2
                </span>
            )}
        </div>
    )
}
