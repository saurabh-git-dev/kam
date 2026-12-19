import type { KeyboardEvent, PointerEvent as ReactPointerEvent } from "react"
import { itemDays, type Dates, type Item } from "../items/boardDisplay"
import type { Schedule } from "./ScheduleItem"
import { TimelineBar } from "./TimelineBar"
import type { Scale } from "./TimelineScale"
import { ROW, type Part, type Row } from "./timelineRows"
import { cn } from "@kam/ui"

// The name stays at the left edge while the chart scrolls. It covers the row's own border too, so lines that pass
// below do not show there.
const name = cn(
    "sticky left-0 z-4 -mb-px flex w-(--names) shrink-0 items-center gap-1.75 border-r border-b border-r-line border-b-[color-mix(in_srgb,var(--border)_60%,var(--background))] px-3",
)
const row = cn("relative flex border-b border-[color-mix(in_srgb,var(--border)_60%,transparent)]")

/** The rows of the timeline: a heading per group, and per item its name and its track. */
export function TimelineItems({
    rows,
    schedule,
    narrow,
    total,
    onTrack,
    bars,
}: {
    rows: Row[]
    schedule: Schedule
    narrow: boolean
    /** How wide the chart is. */
    total: number
    /** A pointer went down on the track of an item. */
    onTrack: (event: ReactPointerEvent<HTMLElement>, row: Row, item: Item) => void
    /** What the bars need: the days, the dates being dragged, and what moves and opens them. */
    bars: {
        scale: Scale
        datesOf: (item: Item) => Dates
        early: Map<string, Set<string>>
        movingRow: string | undefined
        grab: (event: ReactPointerEvent, row: Row, item: Item, part: Part) => void
        open: (item: Item) => void
        onKeyDown: (event: KeyboardEvent, item: Item) => void
    }
}) {
    const { projectKey, canMove, openItem } = schedule
    return rows.map((one) => {
        const { item, column } = one
        if (!item)
            return (
                <div
                    key={one.key}
                    className={row + " bg-(--board) font-semibold"}
                    style={{ height: ROW }}
                >
                    <h3 className={name + " bg-(--board)"}>
                        <span className="truncate">{column.name}</span>
                        <small className="text-muted-foreground">{column.items.length}</small>
                    </h3>
                </div>
            )
        return (
            <div key={one.key} className={row + " group/row"} style={{ height: ROW }}>
                <div className={name + " bg-background group-hover/row:bg-muted"}>
                    {schedule.selectItem(item)}
                    <button
                        className="min-w-0 flex-1 truncate text-left hover:underline"
                        onClick={() => openItem(item.id)}
                        title={item.title}
                    >
                        <small className="text-muted-foreground">
                            {projectKey}-{item.number}
                        </small>{" "}
                        {item.title}
                    </button>
                    {!narrow && schedule.details(item)}
                </div>
                <div
                    className={
                        "relative shrink-0" +
                        (canMove && !itemDays(item) ? " cursor-crosshair" : "")
                    }
                    style={{ width: total }}
                    onPointerDown={(event) => onTrack(event, one, item)}
                >
                    <TimelineBar
                        item={item}
                        dates={bars.datesOf(item)}
                        scale={bars.scale}
                        schedule={schedule}
                        blockers={bars.early.get(item.id)}
                        moving={bars.movingRow === one.key}
                        grab={(event, part) => bars.grab(event, one, item, part)}
                        onOpen={() => bars.open(item)}
                        onKeyDown={(event) => bars.onKeyDown(event, item)}
                    />
                </div>
            </div>
        )
    })
}
