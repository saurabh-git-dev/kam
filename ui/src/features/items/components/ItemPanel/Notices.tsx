import { useRef } from "react"
import { showLinked } from "../../../../shared/components/linked"
import { describeChange, type LiveChange } from "../../../board/liveChanges"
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

/** How far down a finger moves to put the notice away. */
const swipeAway = 24

/** Brings the person to a change: its field in the overview, or the Activities tab when it has none there. */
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

/**
 * What others changed that the person has not read yet: a pulsing arc of light over the bottom of the panel, above
 * the comment box, with one line that leads there. It takes no room and goes by itself once they are read; a swipe
 * down or Escape puts it away.
 */
export function Notices({
    notices,
    firstUnread,
    dismiss,
    read,
    split,
}: {
    notices: LiveChange[]
    /** The unread comment to go to first, or 0. */
    firstUnread: number
    dismiss: () => void
    /** Marks what is told as read, except comments. */
    read: () => void
    /** The comment box is in a column of its own, beside the overview. */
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
            {latest && (
                <span
                    aria-hidden
                    className="absolute inset-x-0 bottom-0 h-24 animate-pulse overflow-hidden animation-duration-[3s] motion-reduce:animate-none"
                >
                    <span className="absolute top-8 left-1/2 aspect-square w-[180%] -translate-x-1/2 rounded-full border-t-2 border-primary/70 shadow-[inset_0_24px_36px_-12px_color-mix(in_srgb,var(--primary)_45%,transparent),0_-6px_28px_color-mix(in_srgb,var(--primary)_40%,transparent)]" />
                </span>
            )}
            {/* There before it has words, so that a screen reader reads them when they come. */}
            <div
                role="status"
                className="absolute inset-x-0 bottom-3 flex justify-center px-4 max-[721px]:bottom-4"
            >
                {latest && (
                    <button
                        type="button"
                        className="pointer-events-auto max-w-full touch-none truncate rounded-full border border-primary/50 bg-popover px-4 py-1.5 text-xs font-medium text-(--link) shadow-md hover:bg-muted max-[721px]:py-2.5"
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
