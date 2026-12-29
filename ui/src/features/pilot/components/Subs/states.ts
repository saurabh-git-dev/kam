import type { SessionFacts } from "@kam/api"
import { Check, CircleAlert, Clock, RefreshCw, Square, TriangleAlert } from "@kam/ui/icons"

export type State = SessionFacts["state"]

/** How each state reads and looks. Colour never says it alone: every mark has its words. */
export const states: Record<State, { label: string; Icon: typeof Check; color: string }> = {
    working: { label: "Working", Icon: RefreshCw, color: "text-(--link)" },
    done: { label: "Done", Icon: Check, color: "text-emerald-600 dark:text-emerald-400" },
    empty: {
        label: "Ended without an answer",
        Icon: TriangleAlert,
        color: "text-amber-600 dark:text-amber-400",
    },
    failed: { label: "Failed", Icon: CircleAlert, color: "text-destructive" },
    stopped: { label: "Stopped", Icon: Square, color: "text-muted" },
    timed_out: {
        label: "Ran out of time",
        Icon: Clock,
        color: "text-amber-600 dark:text-amber-400",
    },
    interrupted: {
        label: "Interrupted by a restart",
        Icon: CircleAlert,
        color: "text-destructive",
    },
}

/** The states a person should look at. */
export const needsAttention = (state: State) =>
    state === "failed" || state === "empty" || state === "interrupted" || state === "timed_out"

/** The worst state among several: one that needs attention, else working, else none. */
export function worst(all: State[]): State | undefined {
    return all.find(needsAttention) ?? (all.includes("working") ? "working" : undefined)
}

export const kinds: Record<SessionFacts["kind"], string> = {
    session: "Session",
    sub: "Sub session",
    collector: "Collector",
}

/** How long something took, such as 38 s or 4 min 5 s. */
export function took(ms: number) {
    const seconds = Math.max(0, Math.round(ms / 1000))
    if (seconds < 60) return seconds + " s"
    return Math.floor(seconds / 60) + " min " + (seconds % 60) + " s"
}

/** How long its last answer ran, or has run so far. */
export const ranFor = (sub: SessionFacts, now = Date.now()) =>
    took((sub.endedAt ? new Date(sub.endedAt).getTime() : now) - new Date(sub.startedAt).getTime())

/** The start of a result as one plain line: a card has no room for headings, bold or tables. */
const plain = (text: string) =>
    text
        .replace(/[*_`#|]+/g, " ")
        .replace(/\s+/g, " ")
        .trim()

/** The one line under a card's task: what it does now, what it found, or why it has nothing. */
export function lineOf(sub: SessionFacts) {
    const notes = sub.notes ? ` It kept ${sub.notes} ${sub.notes === 1 ? "note" : "notes"}.` : ""
    switch (sub.state) {
        case "working":
            return sub.lastStep || "Starting…"
        case "done":
            return plain(sub.resultStart)
        case "empty":
            return "It looked things up and wrote nothing." + notes
        case "timed_out":
            return "Its time ran out before it had an answer." + notes
        case "interrupted":
            return "It stopped when the app restarted."
        case "stopped":
            return plain(sub.resultStart) || "Stopped before it had an answer." + notes
        case "failed":
            return (sub.failure || "It could not finish.") + notes
    }
}
