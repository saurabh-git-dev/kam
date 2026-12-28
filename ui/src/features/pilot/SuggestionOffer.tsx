import { Button } from "@kam/ui"
import type { Action } from "./hooks/useSuggestions"

// Offer is what kam proposes when a card could not do what was pressed. Asking Pilot again comes from the chat itself.
export function Offer({
    offer,
    isNew,
    busy,
    act,
    forget,
}: {
    offer?: string
    isNew: boolean
    busy: boolean
    act: (action: Action) => void
    forget: () => void
}) {
    if (offer === "show_current")
        return (
            <div className="flex flex-wrap gap-2">
                <Button size="sm" variant="outline" disabled={busy} onClick={() => act("refresh")}>
                    Show current values
                </Button>
            </div>
        )
    if (offer === "undo_anyway")
        return (
            <div className="flex flex-wrap gap-2">
                <Button size="sm" disabled={busy} onClick={() => act("undo_anyway")}>
                    {isNew ? "Yes, archive" : "Yes, set back"}
                </Button>
                <Button size="sm" variant="ghost" disabled={busy} onClick={forget}>
                    No
                </Button>
            </div>
        )
    return null
}
