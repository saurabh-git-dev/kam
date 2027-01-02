import { ArrowDown, ArrowUp } from "@kam/ui/icons"
import { useRef } from "react"
import { showLinked } from "../../../../shared/components/CopyLink"
import { describeChange, type LiveChange } from "../../../board/liveChanges"
import type { Arrived } from "../../hooks/useHeldPlace"
import { usePanel } from "./context"
import { showsComments } from "../../feedFilters"

/** The name of the control in the side column that shows each kind of change. The others are in the feed. */
const controls: Record<string, string> = {
    state: "state",
    priority: "priority",
    assignee: "assignee",
    "also assigned": "assignee",
    label: "label",
    cycle: "cycle",
    module: "module",
    "start date": "startDate",
    "due date": "dueDate",
}

const swipeAway = 24
const pill =
    "pointer-events-auto max-w-full truncate rounded-full border border-line bg-panel px-4 py-1.5 text-xs font-medium text-primary-text shadow-md hover:bg-hover max-[721px]:py-2.5"

function useShowChange() {
    const { filter, setFilter } = usePanel()
    return (change: LiveChange) => {
        const side = document.querySelector<HTMLElement>("[data-item-side]")
        const field = side?.querySelector<HTMLElement>(`[name="${controls[change.field]}"]`)
        if (side && field) return showLinked(field, side)
        if (filter !== "All" && filter !== "Activity") setFilter("Activity")
    }
}

export function Notices({
    notices,
    firstUnread,
    dismiss,
    read,
    arrived,
    showArrived,
}: {
    notices: LiveChange[]
    firstUnread: number
    dismiss: () => void
    /** Marks what is told as read, except comments. */
    read: () => void
    /** Comments that came while the reader was elsewhere in the list. They are told before anything else. */
    arrived?: Arrived
    showArrived: () => void
}) {
    const { filter, setFilter } = usePanel()
    const showChange = useShowChange()
    const from = useRef<number>(undefined)
    const swiped = useRef(false)
    const latest = notices.at(-1)
    const text = notices.length === 1 ? describeChange(notices[0]) : notices.length + " updates"
    function open() {
        if (swiped.current || !latest) return
        read()
        dismiss()
        if (!notices.some((change) => change.field === "comment")) return showChange(latest)
        if (!showsComments(filter)) setFilter("Comments")
        location.hash = "comment-" + firstUnread
    }
    return (
        <div
            className={
                // It lies over the end of the feed and takes no place from it.
                "pointer-events-none relative z-10 h-0 w-full shrink-0"
            }
        >
            {(latest || arrived) && (
                // Only light, with no edge: a line would cross the words below it.
                <span
                    aria-hidden
                    className="absolute inset-x-0 bottom-0 h-20 animate-pulse bg-[radial-gradient(ellipse_65%_100%_at_50%_100%,color-mix(in_srgb,var(--k-primary)_50%,transparent),color-mix(in_srgb,var(--k-primary)_18%,transparent)_45%,transparent)] animation-duration-[3s] motion-reduce:animate-none"
                />
            )}
            {/* There before it has words, so that a screen reader reads them when they come. */}
            <div
                role="status"
                className="absolute inset-x-0 bottom-3 flex justify-center px-4 max-[721px]:bottom-4"
            >
                {arrived && (
                    <button
                        type="button"
                        className={pill + " inline-flex items-center gap-1"}
                        onClick={showArrived}
                    >
                        {arrived.ids.length === 1
                            ? "1 new comment"
                            : arrived.ids.length + " new comments"}
                        {arrived.side === "above" ? <ArrowUp size={14} /> : <ArrowDown size={14} />}
                    </button>
                )}
                {latest && !arrived && (
                    <button
                        type="button"
                        className={pill + " touch-none"}
                        onPointerDown={(event) => {
                            from.current = event.clientY
                            swiped.current = false
                            event.currentTarget.setPointerCapture(event.pointerId)
                        }}
                        onPointerMove={(event) => {
                            if (from.current === undefined) return
                            if (event.clientY - from.current < swipeAway) return
                            from.current = undefined
                            swiped.current = true
                            dismiss()
                        }}
                        onPointerUp={() => {
                            from.current = undefined
                        }}
                        onClick={open}
                    >
                        {text}
                    </button>
                )}
            </div>
        </div>
    )
}
