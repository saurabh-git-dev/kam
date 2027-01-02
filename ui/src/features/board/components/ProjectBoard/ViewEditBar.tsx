import { Button } from "@kam/ui"
import { Check, CopyPlus, Undo2, X } from "@kam/ui/icons"
import type { ReactNode } from "react"
import { useState } from "react"
import { useBoard } from "../../hooks/useBoard"
import { ColumnsButton } from "./ColumnEditor"
import { FilterChips } from "./FilterChips"
import { FilterMenu } from "./FilterMenu"
import { ViewDialogs, type ViewDialog } from "./ViewDialogs"

function Label({ children }: { children: ReactNode }) {
    return <span className="max-md:sr-only">{children}</span>
}

/** Takes the views row while the view is edited or differs from what is saved, with the tools that change a view. */
export function ViewEditBar() {
    const { views, write, unreadOnly } = useBoard()
    const [dialog, setDialog] = useState<ViewDialog | null>(null)
    if (!views.active) return null
    const canSave = views.active.canEdit
    return (
        <div
            role="group"
            aria-label={"Editing " + views.active.name}
            className="flex min-w-0 flex-1 items-center gap-1 self-stretch"
        >
            <span className="min-w-0 truncate text-sm text-ink-soft">
                Editing <b className="font-semibold text-ink">{views.active.name}</b>
                {!canSave && views.active.projectDefault && (
                    <span className="max-xl:hidden"> · only managers change the default</span>
                )}
            </span>
            {/* The filters being changed stay in sight. */}
            <FilterChips />
            <span className="flex-1" />
            {!unreadOnly && <FilterMenu />}
            <ColumnsButton />
            <span aria-hidden className="mx-1 h-5 w-px bg-line-strong" />
            {canSave && (
                // Raised on the bar's tint rather than filled, so the top bar's New item stays the one filled button.
                <Button
                    size="sm"
                    variant="secondary"
                    className="text-primary-text"
                    title="Save"
                    disabled={write.isPending || !views.unsaved}
                    onClick={() => {
                        views.save()
                        views.stopEditing()
                    }}
                >
                    <Check size={14} />
                    <Label>Save</Label>
                </Button>
            )}
            <Button
                size="sm"
                variant={canSave ? "ghost" : "secondary"}
                title="Save as new view"
                disabled={write.isPending}
                onClick={() => setDialog({ kind: "saveAs" })}
            >
                <CopyPlus size={14} />
                <Label>Save as new view</Label>
            </Button>
            <Button
                size="sm"
                variant="ghost"
                title="Reset"
                disabled={write.isPending || !views.unsaved}
                onClick={views.reset}
            >
                <Undo2 size={14} />
                <Label>Reset</Label>
            </Button>
            <Button
                size="sm"
                variant="ghost"
                title="Cancel: put the saved view back"
                onClick={() => {
                    if (views.changed) views.reset()
                    views.stopEditing()
                }}
            >
                <X size={14} />
                <Label>Cancel</Label>
            </Button>
            <ViewDialogs dialog={dialog} close={() => setDialog(null)} />
        </div>
    )
}
