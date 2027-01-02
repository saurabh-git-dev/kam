import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { useState, useSyncExternalStore, type ReactElement, type ReactNode } from "react"
import {
    agoText,
    dateText,
    dayOnly,
    dayText,
    exactDayLines,
    fullText,
    recentText,
    secondsText,
    timeText,
} from "../lib/dates"
import { tipLines } from "../lib/datePattern"

const forms = {
    ago: agoText,
    date: dateText,
    full: fullText,
    day: dayOnly,
    time: timeText,
    recent: recentText,
}

type DateTextProps = { className?: string } & (
    | {
          /** A moment. */
          at: string
          /** How it reads: time ago by default. Recent is a feed's: a click shows it to the second and back. */
          form?: keyof typeof forms
          day?: never
      }
    | {
          /** A day stored without a time, as 2026-12-31. */
          day: string
          at?: never
          form?: never
      }
)

// One timer for every recent time on the page, so "10 min ago" moves on; it runs only while one is shown.
const listeners = new Set<() => void>()
let timer: number | undefined
function subscribe(listener: () => void) {
    listeners.add(listener)
    timer ??= window.setInterval(() => listeners.forEach((one) => one()), 15_000)
    return () => {
        listeners.delete(listener)
        if (listeners.size) return
        window.clearInterval(timer)
        timer = undefined
    }
}
const minute = () => Math.floor(Date.now() / 60_000)

function Exact({
    lines,
    trigger,
    children,
}: {
    lines: string[]
    trigger: ReactElement
    children: ReactNode
}) {
    return (
        <Tooltip delay={250}>
            <TooltipTrigger render={trigger}>{children}</TooltipTrigger>
            <TooltipContent container={document.body} className="flex-col items-start gap-0.5">
                {lines.map((line) => (
                    <span key={line}>{line}</span>
                ))}
            </TooltipContent>
        </Tooltip>
    )
}

function RecentText({ at, className }: { at: string; className?: string }) {
    // Read so that the text is drawn again as each minute passes.
    useSyncExternalStore(subscribe, minute)
    const [full, setFull] = useState(false)
    const text = full ? secondsText(at) : recentText(at)
    return (
        <Exact
            lines={tipLines(at)}
            trigger={
                <button
                    type="button"
                    aria-label={text}
                    aria-pressed={full}
                    className={
                        "rounded-sm text-ink-faint focus-ring hover:text-ink-soft " +
                        (className ?? "")
                    }
                    onClick={() => setFull(!full)}
                />
            }
        >
            <time dateTime={at}>{text}</time>
        </Exact>
    )
}

/** A date, a time or a moment in the person's formats, with the exact value in a tooltip. */
export function DateText({ at, day, form = "ago", className }: DateTextProps) {
    if (day === undefined && form === "recent") return <RecentText at={at} className={className} />
    return (
        <Exact
            lines={day === undefined ? tipLines(at) : exactDayLines(day)}
            trigger={<time dateTime={day ?? at} className={className} />}
        >
            {day === undefined ? forms[form](at) : dayText(day)}
        </Exact>
    )
}
