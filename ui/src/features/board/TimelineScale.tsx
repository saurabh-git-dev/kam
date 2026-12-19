import { dayAt } from "../items/boardDisplay"
import { countedDay as dayName } from "../../shared/lib/dates"
import { weekOf, weekday } from "./ScheduleItem"
import { starts, type Zoom } from "./timelineRows"
import { cn } from "@kam/ui"

const date = (day: number) => String(Number(dayAt(day).slice(8)))
const mark = cn(
    "absolute h-5.5 overflow-clip border-l border-line pl-1.25 leading-5.5 whitespace-nowrap",
)

/** The days of the timeline: where each day stands, and the months and years it spans. */
export type Scale = {
    zoom: Zoom
    first: number
    last: number
    now: number
    width: number
    total: number
    x: (day: number) => number
}

const monthsOf = ({ first, last }: Scale) => starts(first, last, "month")

/** The head of the timeline: months or years above, and weeks, days or months below. */
export function TimelineHead({ scale }: { scale: Scale }) {
    const { zoom, first, last, now, total, x } = scale
    const months = monthsOf(scale)
    const large = zoom === "quarter" ? starts(first, last, "year") : months
    const every = (days: number, from: number) =>
        Array.from({ length: Math.floor((last - from) / days) + 1 }, (_, i) => from + i * days)
    const small: [number, string][] =
        zoom === "quarter"
            ? months.map((day) => [day, dayName(day, { month: "short" })])
            : zoom === "week"
              ? every(1, first).map((day) => [
                    day,
                    dayName(day, { weekday: "narrow" }) + " " + date(day),
                ])
              : every(7, weekOf(first)).map((day) => [day, date(day)])
    // Clip, not hidden, so that the name inside can stick to the left edge of the chart.
    const place = (day: number, next = last + 1) => {
        const from = Math.max(day, first)
        return { left: x(from), width: x(next) - x(from) }
    }
    return (
        <div className="sticky top-0 z-5 flex h-11 border-b border-line bg-background">
            <div className="sticky left-0 z-4 flex w-(--names) shrink-0 items-center gap-1.75 border-r border-line bg-background px-3 text-muted">
                Work item
            </div>
            <div className="relative shrink-0 text-[11px]" style={{ width: total }} aria-hidden>
                {large.map((day, i) => (
                    <span
                        key={day}
                        className={mark + " top-0 font-semibold text-foreground"}
                        style={place(day, large[i + 1])}
                    >
                        {/* Stays at the left edge of the chart while any part of the month is in view. */}
                        <span className="sticky left-[calc(var(--names)+5px)] inline-block">
                            {dayName(
                                day,
                                zoom === "quarter"
                                    ? { year: "numeric" }
                                    : { month: "long", year: "numeric" },
                            )}
                        </span>
                    </span>
                ))}
                {small.map(([day, text], i) => {
                    const next = small[i + 1]?.[0]
                    return (
                        <span
                            key={day}
                            className={
                                mark +
                                " top-5.5" +
                                (now >= day && now < (next ?? last + 1)
                                    ? " font-bold text-(--link)"
                                    : " text-muted-foreground")
                            }
                            style={place(day, next)}
                        >
                            {text}
                        </span>
                    )
                })}
            </div>
        </div>
    )
}

/** Behind the rows: weekends, a line at each month and one at today. */
export function TimelineBack({ scale, names }: { scale: Scale; names: number }) {
    const { zoom, first, now, width, total, x } = scale
    return (
        <div
            className="pointer-events-none absolute inset-y-0 *:pointer-events-none *:absolute *:inset-y-0"
            style={{
                left: names,
                width: total,
                ...(zoom !== "quarter" && {
                    backgroundImage: `linear-gradient(90deg, var(--weekend) ${2 * width}px, transparent ${2 * width}px)`,
                    backgroundSize: 7 * width + "px 100%",
                    backgroundPositionX: (6 - weekday(first)) * width,
                }),
            }}
            aria-hidden
        >
            {monthsOf(scale)
                .filter((day) => day >= first)
                .map((day) => (
                    <span key={day} className="w-px bg-border" style={{ left: x(day) }} />
                ))}
            <span className="z-1 w-0.5 bg-primary" style={{ left: x(now) + width / 2 - 1 }} />
        </div>
    )
}
