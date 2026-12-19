import { buttonVariants, cn } from "@kam/ui"
import { useEffect, useRef, useSyncExternalStore } from "react"
import type { CSSProperties, HTMLAttributes, KeyboardEvent, ReactNode, RefObject } from "react"
import type { Column, Dates, Item, State } from "../items/boardDisplay"
import { dayText, isClosed, isOverdue } from "../../shared/lib/dates"

/** What the calendar and the timeline get from the project. The items already match the filters and the search. */
export type Schedule = {
    items: Item[]
    columns: Column[]
    grouped: boolean
    states: State[]
    projectKey: string
    canMove: boolean
    selectItem: (item: Item) => ReactNode
    details: (item: Item) => ReactNode
    openItem: (id: string) => void
    /** Saves new dates. False when it can't be done now. */
    setDates: (item: Item, dates: Dates) => boolean
    /** The days on screen, so the board loads the dated work of those days only. */
    onRange: (from: string, to: string) => void
}

/** The bar above the calendar and the timeline, and its buttons. Larger for a finger on a phone. */
export const scheduleBar = cn(
    "flex flex-wrap items-center gap-1.5 border-b border-line px-4 py-2 max-[721px]:px-2 max-[721px]:[&_button]:min-h-8.5",
)
export const scheduleButton = buttonVariants({
    variant: "outline",
    size: "sm",
    className: cn("aria-pressed:bg-primary/12 aria-pressed:text-(--link)"),
})

const phone = () => matchMedia("(max-width: 720px)")
function watchPhone(changed: () => void) {
    const query = phone()
    query.addEventListener("change", changed)
    return () => query.removeEventListener("change", changed)
}
export const usePhone = () => useSyncExternalStore(watchPhone, () => phone().matches)

/** 0 is Sunday. */
export const weekday = (day: number) => (day + 4) % 7
// The browser counts Sunday as 7. Some browsers give the week as a method and others as a value.
const weekStart = (() => {
    try {
        const locale = new Intl.Locale(navigator.language) as Intl.Locale & {
            getWeekInfo?: () => { firstDay: number }
            weekInfo?: { firstDay: number }
        }
        return ((locale.getWeekInfo?.() ?? locale.weekInfo)?.firstDay ?? 1) % 7
    } catch {
        return 1
    }
})()
/** The first day of the week that the day is in. */
export const weekOf = (day: number) => day - ((weekday(day) - weekStart + 7) % 7)

export function datesText({ startDate, dueDate }: Dates) {
    if (startDate && dueDate)
        return startDate === dueDate
            ? dayText(dueDate)
            : dayText(startDate) + " – " + dayText(dueDate)
    return dueDate
        ? "Due " + dayText(dueDate)
        : startDate
          ? "Starts " + dayText(startDate)
          : "No dates"
}

// Where the bar stands: in a list, in a week of the calendar, or on a row of the timeline.
const places = {
    list: cn("h-7 max-[721px]:h-10"),
    week: cn("z-1 h-5.5"),
    track: cn("@container absolute top-1.25 h-5.5"),
}

/** One item as a colored bar. */
export function ScheduleItem({
    item,
    schedule,
    note = "",
    mark,
    place = "list",
    grab = false,
    short = false,
    before = false,
    after = false,
    className = "",
    style,
    onOpen,
    onKeyDown,
    children,
    ...rest
}: {
    item: Item
    schedule: Schedule
    note?: string
    mark?: ReactNode
    place?: keyof typeof places
    /** It can be moved with the mouse. */
    grab?: boolean
    /** Too short for its title, which the row shows anyway. */
    short?: boolean
    /** In a week of the calendar: it began in an earlier week, or goes on in a later one. */
    before?: boolean
    after?: boolean
    onOpen?: () => void
    onKeyDown?: (event: KeyboardEvent) => void
} & Omit<HTMLAttributes<HTMLDivElement>, "onKeyDown">) {
    const state = schedule.states.find((one) => one.id === item.stateId)
    const late = isOverdue(item.dueDate, state?.stateGroup)
    const closed = isClosed(state?.stateGroup)
    const key = schedule.projectKey + "-" + item.number
    const label = [key + " " + item.title, datesText(item), late && "Overdue", note]
        .filter(Boolean)
        .join(". ")
    return (
        <div
            {...rest}
            data-item={item.id}
            className={
                "flex min-w-0 items-center bg-[color-mix(in_srgb,var(--tone)_20%,var(--background))] text-xs select-none hover:bg-[color-mix(in_srgb,var(--tone)_32%,var(--background))] [&_input]:my-0 [&_input]:mr-0 [&_input]:ml-1.25 " +
                places[place] +
                (before ? "" : " rounded-l-[5px] border-l-3 border-l-(--tone)") +
                (after ? "" : " rounded-r-[5px]") +
                " " +
                className
            }
            style={
                { "--tone": state?.color || "var(--muted-foreground)", ...style } as CSSProperties
            }
        >
            {schedule.selectItem(item)}
            {mark}
            <button
                className={
                    "h-full min-w-0 flex-1 truncate px-1.25 text-left @max-[44px]:text-transparent" +
                    (grab || rest.draggable ? " cursor-grab" : "") +
                    (closed
                        ? " text-muted-foreground line-through"
                        : late
                          ? " text-(--late)"
                          : "") +
                    (short ? " indent-[100%]" : "")
                }
                title={label}
                aria-label={label}
                aria-keyshortcuts={
                    onKeyDown && schedule.canMove ? "Alt+ArrowLeft Alt+ArrowRight" : undefined
                }
                onKeyDown={onKeyDown}
                onClick={onOpen ?? (() => schedule.openItem(item.id))}
            >
                {item.title}
            </button>
            {children}
        </div>
    )
}

/** Moving with the keyboard can draw the bar anew in another place. This gives it the focus back there. */
export function useKeepFocus(items: Item[], area: RefObject<HTMLDivElement | null>) {
    const waiting = useRef<{ id: string; dates: Dates }>(undefined)
    useEffect(() => {
        if (!waiting.current) return
        const { id, dates } = waiting.current
        const item = items.find((one) => one.id === id)
        if (item?.startDate !== dates.startDate || item.dueDate !== dates.dueDate) return
        waiting.current = undefined
        area.current?.querySelector<HTMLElement>(`[data-item="${id}"] button`)?.focus()
    })
    return (id: string, dates: Dates) => void (waiting.current = { id, dates })
}
