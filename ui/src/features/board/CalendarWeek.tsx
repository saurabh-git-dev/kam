import type { DragEvent, KeyboardEvent, ReactNode } from "react"
import { Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { dayAt, type Item } from "../items/boardDisplay"
import { countedDay as dayName } from "../../shared/lib/dates"
import { ScheduleItem, weekday, type Schedule } from "./ScheduleItem"

const LANES = 4
export type Span = { item: Item; from: number; to: number }
export const fullName = (day: number) =>
    dayName(day, { weekday: "long", day: "numeric", month: "long" })

// Bars take the first free line of the week, longer ones first.
export function placeWeek(items: Span[], first: number) {
    const free: number[] = []
    return items
        .filter(({ from, to }) => from < first + 7 && to >= first)
        .map((one) => ({ ...one, start: Math.max(one.from, first) }))
        .toSorted((a, b) => a.start - b.start || b.to - a.to)
        .map((one) => {
            let lane = free.findIndex((until) => until < one.start)
            if (lane < 0) lane = free.length
            free[lane] = one.to
            return { ...one, lane }
        })
}

type Handlers = {
    onDragOver: (event: DragEvent<HTMLElement>) => void
    onDrop: (event: DragEvent<HTMLElement>) => void
}

/** One week of the month: its days, the bars of the items in it, and "+n more" where they don't fit. */
export function CalendarWeek({
    week,
    dated,
    month,
    now,
    over,
    schedule,
    dropTarget,
    draggable,
    onKeyDown,
    list,
}: {
    week: number
    dated: Span[]
    /** The first and last day of the month shown. */
    month: { first: number; last: number }
    now: number
    /** The day a dragged item is over. */
    over: number | undefined
    schedule: Schedule
    dropTarget: Handlers
    draggable: (item: Item) => object
    onKeyDown: (event: KeyboardEvent, item: Item) => void
    list: (rows: Item[]) => ReactNode
}) {
    const placed = placeWeek(dated, week)
    const lanes = Math.min(LANES, Math.max(0, ...placed.map((one) => one.lane + 1)))
    const days = Array.from({ length: 7 }, (_, i) => week + i)
    return (
        <div
            className="grid min-h-29.5 grid-cols-7 border-b border-line"
            style={{
                gridTemplateRows: `28px repeat(${lanes}, 25px) minmax(25px, 1fr)`.replace(
                    "repeat(0, 25px) ",
                    "",
                ),
            }}
            {...dropTarget}
        >
            {days.map((day, i) => (
                <div
                    key={day}
                    aria-current={day === now ? "date" : undefined}
                    className={
                        "border-r border-line px-1.5 py-1 text-xs" +
                        (over === day
                            ? " bg-primary/16"
                            : weekday(day) % 6
                              ? ""
                              : " bg-(--weekend)") +
                        (day < month.first || day > month.last ? " text-muted-foreground" : "")
                    }
                    style={{ gridColumn: i + 1, gridRow: "1 / -1" }}
                >
                    <time
                        dateTime={dayAt(day)}
                        aria-label={fullName(day)}
                        className={
                            "inline-grid h-5.25 min-w-5.25 place-items-center rounded-[11px] px-1" +
                            (day === now ? " bg-primary font-semibold text-primary-foreground" : "")
                        }
                    >
                        {Number(dayAt(day).slice(8))}
                    </time>
                </div>
            ))}
            {placed
                .filter((one) => one.lane < LANES)
                .map(({ item, from, to, lane }) => (
                    <ScheduleItem
                        key={item.id}
                        item={item}
                        schedule={schedule}
                        place="week"
                        before={from < week}
                        after={to > week + 6}
                        className={(from < week ? "" : "ml-1") + (to > week + 6 ? "" : " mr-1.25")}
                        style={{
                            gridColumn: `${Math.max(from - week, 0) + 1} / ${Math.min(to - week, 6) + 2}`,
                            gridRow: lane + 2,
                        }}
                        onKeyDown={(event) => onKeyDown(event, item)}
                        {...draggable(item)}
                    />
                ))}
            {days.map((day, i) => {
                const here = placed.filter(({ from, to }) => from <= day && to >= day)
                const more = here.filter((one) => one.lane >= LANES).length
                if (!more) return null
                return (
                    <Popover key={"more" + day}>
                        <PopoverTrigger
                            className="z-1 mx-1 h-5.5 rounded-[5px] px-1.5 text-left text-xs text-muted-foreground hover:bg-muted hover:text-foreground"
                            aria-label={`${more} more on ${fullName(day)}`}
                            style={{ gridColumn: i + 1, gridRow: LANES + 2 }}
                        >
                            +{more} more
                        </PopoverTrigger>
                        <PopoverContent className="max-h-[60dvh] w-80 overflow-auto p-3">
                            <h3 className="font-semibold">{fullName(day)}</h3>
                            {list(here.map((one) => one.item))}
                        </PopoverContent>
                    </Popover>
                )
            })}
        </div>
    )
}
