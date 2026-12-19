import type { AIRequestsByDayRow } from "@kam/api"
import { useState } from "react"
import { dayText } from "../../../../shared/lib/dates"
import { tokens } from "../PilotSettings/providers"

const date = (value: string) => dayText(value.slice(0, 10))

// Tokens per day. A long time is grouped into weeks, so the bars stay wide enough to point at.
export function Bars({ days }: { days: AIRequestsByDayRow[] }) {
    const [at, setAt] = useState<number | null>(null)
    const step = days.length > 120 ? 7 : 1
    const bars = []
    for (let i = 0; i < days.length; i += step) {
        const part = days.slice(i, i + step)
        bars.push({
            day: part[0].day,
            tokens: part.reduce((all, one) => all + one.tokens, 0),
            requests: part.reduce((all, one) => all + one.requests, 0),
        })
    }
    const most = Math.max(...bars.map((one) => one.tokens), 1)
    const shown = at === null ? null : bars[at]
    const unit = step === 1 ? "day" : "week"
    return (
        <figure>
            <figcaption className="mb-1 flex flex-wrap justify-between gap-2 text-muted">
                <span>Tokens per {unit}</span>
                <span role="status">
                    {shown
                        ? `${step > 1 ? "Week from " : ""}${date(shown.day)}: ${tokens(shown.tokens)}, ${shown.requests} ${shown.requests === 1 ? "request" : "requests"}`
                        : "Highest: " + tokens(most)}
                </span>
            </figcaption>
            <div
                className="flex h-32 items-stretch gap-0.5 border-b"
                onPointerLeave={() => setAt(null)}
            >
                {bars.map((one, i) => (
                    <button
                        key={one.day}
                        type="button"
                        aria-label={`${date(one.day)}: ${tokens(one.tokens)}, ${one.requests} requests`}
                        className="flex min-w-0 flex-1 items-end justify-center"
                        onPointerEnter={() => setAt(i)}
                        onFocus={() => setAt(i)}
                        onBlur={() => setAt(null)}
                    >
                        <span
                            className={
                                at === null || at === i
                                    ? "block w-full max-w-6 rounded-t bg-primary"
                                    : "block w-full max-w-6 rounded-t bg-primary opacity-50"
                            }
                            style={{
                                height: one.tokens
                                    ? Math.max((one.tokens / most) * 100, 2) + "%"
                                    : 0,
                            }}
                        />
                    </button>
                ))}
            </div>
            <div className="mt-1 flex justify-between text-xs text-muted">
                <span>{date(bars[0].day)}</span>
                <span>{date(bars[bars.length - 1].day)}</span>
            </div>
        </figure>
    )
}
