import { Button } from "@kam/ui"
import { Eye, X } from "@kam/ui/icons"
import { describeChange, type LiveChange } from "../../../board/liveChanges"
import { usePanel } from "./context"

/** What others changed while the item was open: the latest change, which leads to it, and how many more. */
export function Notices({ notices, dismiss }: { notices: LiveChange[]; dismiss: () => void }) {
    const { unreadComments, setTab } = usePanel()
    if (!notices.length) return null
    const latest = notices[notices.length - 1]
    return (
        <div
            role="status"
            className="flex shrink-0 items-center gap-2 border-b bg-panel px-4 py-2 text-sm text-accent"
        >
            <button
                type="button"
                className="min-w-0 truncate text-left hover:underline"
                onClick={() => {
                    dismiss()
                    if (latest.field === "comment")
                        location.hash =
                            "comment-" +
                            (unreadComments.length ? Math.min(...unreadComments) : latest.id)
                    else setTab("Activities")
                }}
            >
                {describeChange(latest)}
                {notices.length > 1 && " and " + (notices.length - 1) + " more"}
            </button>
            <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                className="ml-auto text-muted"
                aria-label="Dismiss"
                onClick={dismiss}
            >
                <X size={14} aria-hidden />
            </Button>
        </div>
    )
}

/** Someone whose role only reads here is told so once, at the top, instead of finding every control turned off. */
export function ReadOnlyNote({ readOnly }: { readOnly?: string }) {
    if (!readOnly) return null
    return (
        <p
            role="status"
            className="flex shrink-0 items-center gap-2 border-b bg-soft px-4 py-2 text-sm"
        >
            <Eye size={15} className="shrink-0 text-muted" aria-hidden />
            You are a {readOnly} in this project: you can read, not change.
        </p>
    )
}
