import { Button, cn } from "@kam/ui"
import { useEffect, useRef, useState } from "react"
import type { CSSProperties, DragEvent, KeyboardEvent } from "react"
import { ChevronLeft, ChevronRight } from "@kam/ui/icons"
import { changeDays, dayAt, dayNumber, itemDays } from "../items/boardDisplay"
import type { Item } from "../items/boardDisplay"
import { isClosed, today, countedDay as dayName } from "../../shared/lib/dates"
import { scrollWhileDragging } from "./dragScroll"
import { CalendarWeek, fullName, type Span } from "./CalendarWeek"
import {
    ScheduleItem,
    datesText,
    scheduleBar,
    scheduleButton,
    useKeepFocus,
    usePhone,
    weekOf,
    type Schedule,
} from "./ScheduleItem"

const narrowList = cn("max-2xl:grid-cols-[minmax(0,1fr)]")

const dayUnder = (event: DragEvent, row: HTMLElement, week: number) => {
    const box = row.getBoundingClientRect()
    return week + Math.max(0, Math.min(6, Math.floor(((event.clientX - box.left) / box.width) * 7)))
}

export function CalendarView({ schedule }: { schedule: Schedule }) {
    const { items, canMove, setDates } = schedule
    const now = dayNumber(today())
    const [month, setMonth] = useState(() => today().slice(0, 7))
    const [over, setOver] = useState<number>()
    const moving = useRef<{ item: Item; grabbed?: number }>(undefined)
    const surface = useRef<HTMLDivElement>(null)
    const area = useRef<HTMLDivElement>(null)
    const keepFocus = useKeepFocus(items, area)
    const narrow = usePhone()

    const monthAfter = (by: number) => {
        const [year, number] = month.split("-").map(Number)
        return new Date(Date.UTC(year, number - 1 + by, 1)).toISOString().slice(0, 7)
    }
    const first = dayNumber(month + "-01")
    const last = dayNumber(monthAfter(1) + "-01") - 1
    const start = weekOf(first)
    const weeks = Array.from({ length: Math.ceil((last - start + 1) / 7) }, (_, i) => start + i * 7)
    const { onRange } = schedule
    const end = start + Math.ceil((last - start + 1) / 7) * 7 - 1
    useEffect(() => onRange(dayAt(start), dayAt(end)), [onRange, start, end])
    const dated: Span[] = items.flatMap((item) => {
        const days = itemDays(item)
        return days ? [{ item, ...days }] : []
    })
    const closed = (item: Item) =>
        isClosed(schedule.states.find((one) => one.id === item.stateId)?.stateGroup)
    // Done work without dates goes last and quiet, so what is still to do leads the list.
    const undated = items
        .filter((item) => !itemDays(item))
        .toSorted((a, b) => Number(closed(a)) - Number(closed(b)))

    function onKeyDown(event: KeyboardEvent, item: Item) {
        const by = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[event.key]
        if (!by || !event.altKey || !canMove) return
        event.preventDefault()
        const dates = changeDays(item, by)
        if (!setDates(item, dates)) return
        keepFocus(item.id, dates)
        const { from, to } = itemDays(dates)!
        if (from > last || to < first) setMonth(dayAt(from).slice(0, 7))
    }
    const draggable = (item: Item, week?: number) => ({
        draggable: canMove,
        onDragStart: (event: DragEvent<HTMLElement>) => {
            event.dataTransfer.setData("text/plain", item.id)
            event.dataTransfer.effectAllowed = "move"
            const row = event.currentTarget.parentElement!
            moving.current = {
                item,
                grabbed: week === undefined ? undefined : dayUnder(event, row, week),
            }
            if (surface.current) scrollWhileDragging(surface.current)
        },
        onDragEnd: () => {
            moving.current = undefined
            setOver(undefined)
        },
    })
    const dropTarget = (week: number) => ({
        onDragOver: (event: DragEvent<HTMLElement>) => {
            if (!moving.current) return
            event.preventDefault()
            const day = dayUnder(event, event.currentTarget, week)
            if (day !== over) setOver(day)
        },
        onDrop: (event: DragEvent<HTMLElement>) => {
            const held = moving.current
            setOver(undefined)
            moving.current = undefined
            if (!held) return
            event.preventDefault()
            const day = dayUnder(event, event.currentTarget, week)
            if (held.grabbed === undefined)
                setDates(held.item, { startDate: "", dueDate: dayAt(day) })
            else if (day !== held.grabbed)
                setDates(held.item, changeDays(held.item, day - held.grabbed))
        },
    })
    const list = (rows: Item[]) => (
        <ul className={"grid gap-1.25 " + narrowList}>
            {rows.map((item) => (
                <li key={item.id}>
                    <ScheduleItem item={item} schedule={schedule}>
                        <small className="pr-2 whitespace-nowrap text-ink-faint">
                            {datesText(item)}
                        </small>
                    </ScheduleItem>
                </li>
            ))}
        </ul>
    )

    function daysList() {
        const days = new Map<number, Item[]>()
        for (const { item, from, to } of dated) {
            if (to < first || from > last) continue
            const day = Math.min(to, last + 1)
            days.set(day, [...(days.get(day) ?? []), item])
        }
        if (now >= first && now <= last && !days.has(now)) days.set(now, [])
        return (
            <div className={"grid gap-3.5 p-3 " + narrowList}>
                {!days.size && <p className="text-ink-faint">Nothing in this month.</p>}
                {[...days]
                    .toSorted(([a], [b]) => a - b)
                    .map(([day, rows]) => (
                        <section key={day} aria-current={day === now ? "date" : undefined}>
                            <h3
                                className={
                                    "mb-1.5 font-semibold" +
                                    (day === now ? " text-primary-text" : "")
                                }
                            >
                                {day > last
                                    ? "Due after this month"
                                    : (day === now ? "Today · " : "") + fullName(day)}
                            </h3>
                            {rows.length ? (
                                list(rows)
                            ) : (
                                <p className="text-ink-faint">Nothing is due.</p>
                            )}
                        </section>
                    ))}
            </div>
        )
    }

    return (
        <>
            <div className={scheduleBar}>
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Previous month"
                    onClick={() => setMonth(monthAfter(-1))}
                >
                    <ChevronLeft size={16} />
                </Button>
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Next month"
                    onClick={() => setMonth(monthAfter(1))}
                >
                    <ChevronRight size={16} />
                </Button>
                <h2 aria-live="polite" className="mr-auto ml-1.5 text-sm font-semibold">
                    {dayName(first, { month: "long", year: "numeric" })}
                </h2>
                <button className={scheduleButton} onClick={() => setMonth(today().slice(0, 7))}>
                    Today
                </button>
            </div>
            <div
                className="flex min-h-0 flex-1 max-[721px]:block max-[721px]:overflow-auto"
                ref={area}
            >
                {narrow ? (
                    daysList()
                ) : (
                    <div className="min-w-0 flex-1 overflow-auto" ref={surface}>
                        <div
                            className="sticky top-0 z-2 grid grid-cols-7 border-b border-line bg-bg text-xs text-ink-faint"
                            aria-hidden
                        >
                            {Array.from({ length: 7 }, (_, i) => (
                                <span key={i} className="px-2.5 py-1.5">
                                    {dayName(start + i, { weekday: "short" })}
                                </span>
                            ))}
                        </div>
                        {weeks.map((week) => (
                            <CalendarWeek
                                key={week}
                                week={week}
                                dated={dated}
                                month={{ first, last }}
                                now={now}
                                over={over}
                                schedule={schedule}
                                dropTarget={dropTarget(week)}
                                draggable={(item) => draggable(item, week)}
                                onKeyDown={onKeyDown}
                                list={list}
                            />
                        ))}
                    </div>
                )}
                {undated.length > 0 && (
                    <aside
                        className="w-55 overflow-auto border-l border-line px-3 py-2.5 max-[721px]:w-auto max-[721px]:border-t max-[721px]:border-l-0"
                        aria-label="Without dates"
                    >
                        <h3 className="mb-2 font-semibold">
                            Without dates{" "}
                            <span className="font-normal text-ink-faint">{undated.length}</span>
                        </h3>
                        {canMove && !narrow && (
                            <p className="mb-2 text-xs text-ink-faint">
                                Drag one to the day it is due.
                            </p>
                        )}
                        <ul className={"grid gap-1.25 " + narrowList}>
                            {undated.map((item) => (
                                <li key={item.id}>
                                    <ScheduleItem
                                        item={item}
                                        schedule={schedule}
                                        style={
                                            closed(item)
                                                ? ({ "--tone": "var(--k-line)" } as CSSProperties)
                                                : undefined
                                        }
                                        {...draggable(item)}
                                    />
                                </li>
                            ))}
                        </ul>
                    </aside>
                )}
            </div>
        </>
    )
}
