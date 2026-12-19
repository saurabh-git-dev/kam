import { Button } from "@kam/ui"
import { Check, CopyPlus, Undo2, X } from "@kam/ui/icons"
import type { ReactNode } from "react"
import { useState } from "react"
import { useBoard } from "../../hooks/useBoardContext"
import { ViewDialogs, type ViewDialog } from "./ViewDialogs"

// On a phone the buttons show only their icons; the name stays for screen readers and as the tooltip.
function Label({ children }: { children: ReactNode }) {
    return <span className="max-[721px]:sr-only">{children}</span>
}

/**
 * In edit mode, at the end of the view bar: keep the board's filters and columns in the view or in a new one, go back
 * to the saved view, or leave edit mode. A view the reader may not edit only saves as a new one.
 */
export function ViewEditBar() {
    const { views, write } = useBoard()
    const [dialog, setDialog] = useState<ViewDialog | null>(null)
    if (!views.editing || !views.active) return null
    const canSave = views.active.canEdit
    return (
        <div
            role="group"
            aria-label="Edit view"
            className="ml-auto flex shrink-0 items-center gap-1"
        >
            <span className="mr-1 text-xs font-medium text-primary max-[721px]:hidden">
                Editing
                {!canSave && views.active.projectDefault && (
                    <span className="font-normal text-muted">
                        {" "}
                        · only managers change the default
                    </span>
                )}
            </span>
            <Button
                size="sm"
                variant="ghost"
                title="Reset"
                disabled={write.isPending || !views.changed}
                onClick={views.reset}
            >
                <Undo2 size={14} />
                <Label>Reset</Label>
            </Button>
            <Button
                size="sm"
                variant={canSave ? "ghost" : "default"}
                title="Save as new view"
                disabled={write.isPending}
                onClick={() => setDialog({ kind: "saveAs" })}
            >
                <CopyPlus size={14} />
                <Label>Save as new view</Label>
            </Button>
            {canSave && (
                <Button
                    size="sm"
                    title="Save"
                    disabled={write.isPending || !views.changed}
                    onClick={views.save}
                >
                    <Check size={14} />
                    <Label>Save</Label>
                </Button>
            )}
            <Button size="sm" variant="ghost" title="Done editing" onClick={views.stopEditing}>
                <X size={14} />
                <Label>Done</Label>
            </Button>
            <ViewDialogs dialog={dialog} close={() => setDialog(null)} />
        </div>
    )
}
