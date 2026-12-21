import { Eye } from "@kam/ui/icons"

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
