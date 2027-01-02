import { Button } from "@kam/ui"
import { tokens } from "../../../settings/components/PilotSettings/providers"

/** How much of the model's window the chat fills. It turns amber where the model has the chat summarised. */
export function ContextMeter({
    used,
    estimated,
    window,
    compactAt,
}: {
    used: number
    estimated: boolean
    window: number | null | undefined
    compactAt?: number
}) {
    if (!used || !window) return null
    const part = Math.min(used / window, 1)
    const words =
        `${estimated ? "About " : ""}${tokens(used)} of ${tokens(window)} in this chat` +
        (compactAt ? `. Summarised at ${tokens(compactAt)}` : "")
    return (
        <span
            role="meter"
            aria-label="Context used"
            aria-valuenow={Math.round(part * 100)}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuetext={words}
            title={words}
            className="flex items-center gap-1 text-[13px] text-ink-faint"
        >
            <svg viewBox="0 0 20 20" className="size-4 -rotate-90" aria-hidden>
                <circle cx="10" cy="10" r="8" fill="none" strokeWidth="3" className="stroke-line" />
                <circle
                    cx="10"
                    cy="10"
                    r="8"
                    fill="none"
                    strokeWidth="3"
                    strokeDasharray={`${part * 50.27} 50.27`}
                    className={
                        compactAt && used >= compactAt ? "stroke-amber-500" : "stroke-primary"
                    }
                />
            </svg>
            {part > 0 && part < 0.01 ? "<1" : Math.round(part * 100)}%
        </span>
    )
}

/** Shown when the chat is over the window of the model picked for it, or over where that model summarises. */
export function CompactOffer({
    over,
    busy,
    onCompact,
}: {
    over: boolean
    busy: boolean
    onCompact: () => void
}) {
    return (
        <div
            role="status"
            className="mb-1.5 flex items-center gap-2 rounded-lg border bg-panel px-3 py-2 text-sm"
        >
            <span className="flex-1">
                {over
                    ? "This chat is longer than the new model can read. Summarise it to go on."
                    : "This chat fills most of the new model's window. Summarise it to leave room for answers."}
            </span>
            <Button size="sm" variant="outline" disabled={busy} onClick={onCompact}>
                Summarise the chat
            </Button>
        </div>
    )
}
