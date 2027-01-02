import { Button } from "@kam/ui"
import { ErrorText } from "../../../../shared/components/ErrorText"

// SaveBar saves one tab's edits; until then it says they are unsaved.
export function SaveBar({
    dirty,
    busy,
    saved,
    error,
    onSave,
}: {
    dirty: boolean
    busy: boolean
    saved: boolean
    error: Error | null
    onSave: () => void
}) {
    return (
        <div className="grid gap-1 border-t pt-3">
            <div className="flex flex-wrap items-center gap-3">
                <Button disabled={!dirty || busy} onClick={onSave}>
                    {busy ? "Saving…" : "Save"}
                </Button>
                {dirty && !busy && <span className="text-xs text-ink-faint">Unsaved changes</span>}
                {!dirty && saved && (
                    <span role="status" className="text-xs text-ink-faint">
                        Saved.
                    </span>
                )}
            </div>
            <ErrorText error={error} className="text-rose-500" />
        </div>
    )
}
