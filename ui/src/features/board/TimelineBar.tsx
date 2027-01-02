import type { KeyboardEvent, PointerEvent as ReactPointerEvent } from "react"
import { TriangleAlert } from "@kam/ui/icons"
import { itemDays } from "../items/boardDisplay"
import type { Dates, Item } from "../items/boardDisplay"
import { ScheduleItem, datesText, type Schedule } from "./ScheduleItem"
import type { Scale } from "./TimelineScale"
import type { Part } from "./timelineRows"
import { cn } from "@kam/ui"

const none = cn("sticky left-[calc(var(--names)+10px)] h-full text-xs text-ink-faint")
const edge = cn(
    "absolute inset-y-0 w-2.25 cursor-ew-resize rounded-lg hover:bg-[color-mix(in_srgb,var(--tone)_70%,transparent)]",
)

export function TimelineBar({
    item,
    dates,
    scale,
    schedule,
    blockers,
    moving,
    grab,
    onOpen,
    onKeyDown,
}: {
    item: Item
    dates: Dates
    scale: Scale
    schedule: Schedule
    /** The keys of the blockers that are due after it starts. */
    blockers: Set<string> | undefined
    moving: boolean
    grab: (event: ReactPointerEvent, part: Part) => void
    onOpen: () => void
    onKeyDown: (event: KeyboardEvent) => void
}) {
    const { first, last, x } = scale
    const { canMove, openItem } = schedule
    const days = itemDays(dates)
    if (!days && canMove)
        return (
            // Shown on the row under the pointer or the focus, not on every row without dates at once.
            <span
                className={
                    none +
                    " pointer-events-none inline-flex items-center opacity-0 group-focus-within/row:opacity-100 group-hover/row:opacity-100"
                }
            >
                No dates · click or drag here to set them
            </span>
        )
    if (!days || days.to < first || days.from > last)
        return (
            <button className={none + " hover:underline"} onClick={() => openItem(item.id)}>
                {datesText(dates)}
            </button>
        )
    const from = Math.max(days.from, first)
    const long = Math.max(8, x(Math.min(days.to, last) + 1) - x(from) - 2)
    const note = blockers ? "Starts before " + [...blockers].join(" and ") + " is due" : ""
    return (
        <ScheduleItem
            item={item}
            // The checkbox stands beside the name.
            schedule={{ ...schedule, selectItem: () => null }}
            note={note}
            mark={
                note && (
                    <TriangleAlert size={13} className="ml-1 shrink-0 text-(--late)" aria-hidden />
                )
            }
            place="track"
            grab={canMove}
            short={long < 32}
            className={
                (note ? "outline-2 outline-(--late)" : "") +
                (moving ? " z-3 shadow-[0_2px_10px_#0004]" : " z-2")
            }
            style={{ left: x(from), width: long }}
            onPointerDown={(event) => grab(event, "all")}
            onOpen={onOpen}
            onKeyDown={onKeyDown}
        >
            {canMove && (
                <>
                    <span
                        className={edge + " -left-2"}
                        onPointerDown={(event) => grab(event, "start")}
                    />
                    <span
                        className={edge + " -right-1.5"}
                        onPointerDown={(event) => grab(event, "due")}
                    />
                </>
            )}
            {moving && (
                <span className="pointer-events-none absolute left-[calc(100%+10px)] rounded-[5px] bg-panel px-1.75 py-0.5 whitespace-nowrap text-ink shadow-[0_1px_6px_#0004]">
                    {datesText(dates)}
                </span>
            )}
        </ScheduleItem>
    )
}
