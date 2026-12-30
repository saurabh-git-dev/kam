import { ArrowDown, ArrowUp } from "@kam/ui/icons"
import { useRef } from "react"
import { showLinked } from "../../../../shared/components/CopyLink"
import { describeChange, type LiveChange } from "../../../board/liveChanges"
import type { Arrived } from "../../hooks/useHeldPlace"
import { usePanel } from "./context"
import { tabId } from "./Tabs"

/** The name of the control in the overview that shows each kind of change. The others are in the Activities tab. */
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
    "pointer-events-auto max-w-full truncate rounded-full border border-line bg-popover px-4 py-1.5 text-xs font-medium text-(--link) shadow-md hover:bg-muted max-[721px]:py-2.5"

function useShowChange() {
    const { current, setTab } = usePanel()
    return (change: LiveChange) => {
        const overview = document.getElementById("panel-" + tabId("Overview"))
        const field = overview?.querySelector<HTMLElement>(`[name="${controls[change.field]}"]`)
        if (!overview || !field) return setTab("Activities")
        // Beside the tabs the overview is always there; else it is one of them.
        if (overview.hidden) setTab("Overview")
        else if (current === "Overview") return showLinked(field, overview)
        requestAnimationFrame(() => showLinked(field, overview))
    }
}

export function Notices({
    notices,
    firstUnread,
    dismiss,
    read,
    arrived,
    showArrived,
    split,
}: {
    notices: LiveChange[]
    firstUnread: number
    dismiss: () => void
    /** Marks what is told as read, except comments. */
    read: () => void
    /** Comments that came while the reader was elsewhere in the list. They are told before anything else. */
    arrived?: Arrived
    showArrived: () => void
    split: boolean
}) {
    const { setTab } = usePanel()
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
        setTab("Comments")
        location.hash = "comment-" + firstUnread
    }
    return (
        <div
            className={
                "pointer-events-none z-10 h-0 " +
                // Taken out of the grid, so that it takes no place from the tab it lies over.
                (split
                    ? "relative w-full shrink-0"
                    : "absolute inset-x-0 bottom-0 row-start-2 row-end-3")
            }
        >
            {(latest || arrived) && (
                // Only light, with no edge: a line would cross the words below it.
                <span
                    aria-hidden
                    className="absolute inset-x-0 bottom-0 h-20 animate-pulse bg-[radial-gradient(ellipse_65%_100%_at_50%_100%,color-mix(in_srgb,var(--primary)_50%,transparent),color-mix(in_srgb,var(--primary)_18%,transparent)_45%,transparent)] animation-duration-[3s] motion-reduce:animate-none"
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
