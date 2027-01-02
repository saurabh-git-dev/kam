import { cn } from "@kam/ui"
import { CircleAlert } from "@kam/ui/icons"
import { useMemo } from "react"
import { SwapMark, type SwapCue } from "./SwapMark"

/** A cue for the sad mark each time a new error comes. */
export function useSadCue(error?: Error | null) {
    return useMemo<SwapCue | undefined>(
        () => (error ? { kind: "save-failed", mood: "sad", waits: true } : undefined),
        [error],
    )
}

/** A save that failed, in words after an alert icon; for a moment the icon turns into the sad mark. */
export function SaveError({ error, className }: { error?: Error | null; className?: string }) {
    const cue = useSadCue(error)
    if (!error) return null
    return (
        <p role="alert" className={cn("flex items-center gap-1.5", className)}>
            <SwapMark size={18} float cue={cue}>
                <CircleAlert size={14} aria-hidden />
            </SwapMark>
            {error.message}
        </p>
    )
}
