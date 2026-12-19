import { useEffect, useLayoutEffect, useRef, useState } from "react"
import type { CSSProperties, KeyboardEvent, PointerEvent as ReactPointerEvent } from "react"
import { TriangleAlert } from "@kam/ui/icons"
import { changeDays, dayAt, dayNumber, itemDays } from "../items/boardDisplay"
import type { Dates, Item } from "../items/boardDisplay"
import { today } from "../../shared/lib/dates"
import { scheduleBar, scheduleButton, useKeepFocus, usePhone, type Schedule } from "./ScheduleItem"
import { TimelineBack, TimelineHead, type Scale } from "./TimelineScale"
import { TimelineItems } from "./TimelineItems"
import {
    sameDays,
    saveZoom,
    savedZoom,
    timelineLinks,
    timelineRows,
    zooms,
    type Part,
    type Row,
    type Zoom,
} from "./timelineRows"

export function TimelineView({ schedule }: { schedule: Schedule }) {
    const { items, columns, grouped, states, projectKey, canMove, openItem, setDates } = schedule
    const [zoom, setZoom] = useState(savedZoom)
    // Items without dates get rows too, so that their dates can be set there.
    const [undatedShown, setUndatedShown] = useState(true)
    const [draft, setDraft] = useState<{ id: string; row: string; dates: Dates }>()
    const narrow = usePhone()
    const names = narrow ? 130 : 270
    const { width, before } = zooms[zoom]
    const now = dayNumber(today())
    const scroller = useRef<HTMLDivElement>(null)
    const keepFocus = useKeepFocus(items, scroller)
    // The timeline loads half a year back and a year ahead, and more on request.
    const [span, setSpan] = useState({ before: 182, after: 365 })
    const { onRange } = schedule
    useEffect(
        () => onRange(dayAt(now - span.before), dayAt(now + span.after)),
        [onRange, now, span],
    )

    const datesOf = (item: Item): Dates => (draft?.id === item.id ? draft.dates : item)
    const undated = items.filter((item) => !itemDays(item)).length

    // The days to draw follow the items, except for dates that are years away.
    const all = items.flatMap((item) => itemDays(item) ?? [])
    const clip = (day: number) => Math.max(now - 730, Math.min(now + 1095, day))
    const first = all.reduce((day, { from }) => Math.min(day, clip(from)), now) - before
    const last = Math.max(
        all.reduce((day, { to }) => Math.max(day, clip(to)), now) + before * 2,
        first + Math.ceil(2600 / width),
    )
    const x = (day: number) => (day - first) * width
    const total = x(last + 1)
    const scale: Scale = { zoom, first, last, now, width, total, x }

    const toToday = () => {
        const area = scroller.current
        if (area) area.scrollLeft = x(now) - (area.clientWidth - names) / 4
    }
    // Starts with today near the left. Later the same day stays in the middle when the zoom or the first day changes.
    const view = useRef<{ first: number; width: number }>(undefined)
    useLayoutEffect(() => {
        const area = scroller.current
        if (!area) return
        const old = view.current
        view.current = { first, width }
        if (!old) return toToday()
        const half = (area.clientWidth - names) / 2
        area.scrollLeft = (old.first + (area.scrollLeft + half) / old.width - first) * width - half
        // oxlint-disable-next-line react-hooks/exhaustive-deps -- only a new zoom or first day moves the view, not a resize of the names
    }, [first, width])

    const { rows, height } = timelineRows(columns, grouped, undatedShown)
    const { early, links } = timelineLinks({ rows, datesOf, states, projectKey, x })

    const dragged = useRef(false)
    const listening = useRef<AbortController>(undefined)
    useEffect(() => () => listening.current?.abort(), [])
    /** Scrolls when the pointer is near the left or right edge. */
    function scrollAtEdge(area: HTMLElement, clientX: number) {
        const box = area.getBoundingClientRect()
        if (clientX > box.right - 40) area.scrollLeft += 14
        else if (clientX < box.left + names + 40) area.scrollLeft -= 14
    }
    /** Follows the pointer until it is let go. Escape stops without a change. */
    function follow(move: (clientX: number) => void, done: () => void) {
        listening.current?.abort()
        const stop = (listening.current = new AbortController())
        const on = { signal: stop.signal }
        const end = () => {
            stop.abort()
            setDraft(undefined)
        }
        window.addEventListener("pointermove", ({ clientX }) => move(clientX), on)
        window.addEventListener(
            "pointerup",
            () => {
                done()
                end()
            },
            on,
        )
        window.addEventListener("pointercancel", end, on)
        window.addEventListener("keydown", (pressed) => pressed.key === "Escape" && end(), on)
    }
    // A finger scrolls the timeline. Only a mouse or a pen moves a bar.
    function grab(event: ReactPointerEvent, row: Row, item: Item, part: Part) {
        event.stopPropagation()
        dragged.current = false
        const area = scroller.current
        if (event.button || event.pointerType === "touch" || !canMove || !area) return
        const startX = event.clientX
        const startScroll = area.scrollLeft
        let dates: Dates = item
        follow(
            (clientX) => {
                if (!dragged.current && Math.abs(clientX - startX) < 4) return
                dragged.current = true
                scrollAtEdge(area, clientX)
                const by = Math.round((clientX - startX + area.scrollLeft - startScroll) / width)
                dates = changeDays(item, by, part)
                setDraft({ id: item.id, row: row.key, dates })
            },
            () => {
                if (dragged.current && !sameDays(item, dates)) setDates(item, dates)
            },
        )
    }
    // On the row of an item without dates, a mouse or a pen sets them: a click gives a due date, a drag a start and a due date.
    function setOn(event: ReactPointerEvent<HTMLElement>, row: Row, item: Item) {
        const area = scroller.current
        const track = event.currentTarget
        if (event.button || event.pointerType === "touch" || !canMove || !area || itemDays(item))
            return
        event.preventDefault()
        const dayUnder = (clientX: number) =>
            Math.max(
                first,
                Math.min(
                    last,
                    first + Math.floor((clientX - track.getBoundingClientRect().left) / width),
                ),
            )
        const start = dayUnder(event.clientX)
        let dates: Dates = { startDate: "", dueDate: dayAt(start) }
        setDraft({ id: item.id, row: row.key, dates })
        follow(
            (clientX) => {
                scrollAtEdge(area, clientX)
                const day = dayUnder(clientX)
                const [from, to] = [Math.min(start, day), Math.max(start, day)]
                dates =
                    from === to
                        ? { startDate: "", dueDate: dayAt(to) }
                        : { startDate: dayAt(from), dueDate: dayAt(to) }
                setDraft({ id: item.id, row: row.key, dates })
            },
            () => setDates(item, dates),
        )
    }
    function onKeyDown(event: KeyboardEvent, item: Item) {
        const by = { ArrowLeft: -1, ArrowRight: 1 }[event.key]
        if (!by || !event.altKey || !canMove) return
        event.preventDefault()
        const dates = changeDays(item, by, event.shiftKey ? "due" : "all")
        if (!sameDays(item, dates) && setDates(item, dates)) keepFocus(item.id, dates)
    }

    return (
        <>
            <div className={scheduleBar}>
                <div className="flex gap-1" role="group" aria-label="Zoom">
                    {(Object.keys(zooms) as Zoom[]).map((one) => (
                        <button
                            key={one}
                            className={scheduleButton}
                            aria-pressed={zoom === one}
                            onClick={() => {
                                setZoom(one)
                                saveZoom(one)
                            }}
                        >
                            {zooms[one].name}
                        </button>
                    ))}
                </div>
                <button
                    className={scheduleButton}
                    onClick={() =>
                        setSpan((current) => ({ ...current, before: current.before + 182 }))
                    }
                    title={"Loads dated work from " + dayAt(now - span.before - 182)}
                >
                    Earlier
                </button>
                <button className={scheduleButton} onClick={toToday}>
                    Today
                </button>
                <button
                    className={scheduleButton}
                    onClick={() =>
                        setSpan((current) => ({ ...current, after: current.after + 365 }))
                    }
                    title={"Loads dated work until " + dayAt(now + span.after + 365)}
                >
                    Later
                </button>
                {undated > 0 && (
                    <button
                        className={scheduleButton}
                        aria-pressed={undatedShown}
                        onClick={() => setUndatedShown(!undatedShown)}
                    >
                        Without dates ({undated})
                    </button>
                )}
                {early.size > 0 && (
                    <span className="ml-auto inline-flex items-center gap-1.25 text-xs text-(--late)">
                        <TriangleAlert size={14} aria-hidden />
                        {early.size === 1
                            ? "1 item starts before its blocker is due"
                            : early.size + " items start before their blocker is due"}
                    </span>
                )}
            </div>
            {undated > 0 && undated === items.length && !undatedShown && (
                <p className="my-3 text-sm text-muted">
                    No item here has dates. Show them with “Without dates”, or open one and set a
                    start or due date.
                </p>
            )}
            <div
                className="min-h-0 flex-1 overflow-auto overscroll-x-contain"
                ref={scroller}
                style={{ "--names": names + "px" } as CSSProperties}
            >
                <div style={{ width: names + total }}>
                    <TimelineHead scale={scale} />
                    <div className="relative">
                        <TimelineBack scale={scale} names={names} />
                        <TimelineItems
                            rows={rows}
                            schedule={schedule}
                            narrow={narrow}
                            total={total}
                            onTrack={setOn}
                            bars={{
                                scale,
                                datesOf,
                                early,
                                movingRow: draft?.row,
                                grab,
                                open: (item) => {
                                    if (!dragged.current) openItem(item.id)
                                    dragged.current = false
                                },
                                onKeyDown,
                            }}
                        />
                        <svg
                            className="pointer-events-none absolute inset-y-0 z-1 fill-none stroke-muted-foreground stroke-[1.5]"
                            style={{ left: names }}
                            width={total}
                            height={height}
                            aria-hidden
                        >
                            {links.map(({ key, soon, line, head }) => (
                                <g
                                    key={key}
                                    className={
                                        soon
                                            ? "stroke-(--late) stroke-2 [stroke-dasharray:5_3]"
                                            : undefined
                                    }
                                >
                                    <path d={line} />
                                    <path className="[stroke-dasharray:none]" d={head} />
                                </g>
                            ))}
                        </svg>
                    </div>
                </div>
            </div>
        </>
    )
}
