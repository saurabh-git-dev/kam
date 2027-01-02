import { useState } from "react"
import { dayText } from "../../../../shared/lib/dates"

const date = (value: string) => dayText(value.slice(0, 10))

export type Bar = { day: string; value: number; count: number }

// A long time is grouped into weeks, so the bars stay wide enough to point at.
export function Bars({
    days,
    title,
    format,
    counted,
}: {
    days: Bar[]
    /** What a bar shows, such as "Tokens". */
    title: string
    format: (value: number) => string
    /** What the count is, one and many, such as ["request", "requests"]. */
    counted: [string, string]
}) {
    const [at, setAt] = useState<number | null>(null)
    const step = days.length > 120 ? 7 : 1
    const bars: Bar[] = []
    for (let i = 0; i < days.length; i += step) {
        const part = days.slice(i, i + step)
        bars.push({
            day: part[0].day,
            value: part.reduce((all, one) => all + one.value, 0),
            count: part.reduce((all, one) => all + one.count, 0),
        })
    }
    const most = Math.max(...bars.map((one) => one.value), Number.MIN_VALUE)
    const shown = at === null ? null : bars[at]
    const unit = step === 1 ? "day" : "week"
    const words = (one: Bar) =>
        `${format(one.value)}, ${one.count} ${one.count === 1 ? counted[0] : counted[1]}`
    return (
        <figure>
            <figcaption className="mb-1 flex flex-wrap justify-between gap-2 text-ink-faint">
                <span>
                    {title} per {unit}
                </span>
                <span role="status">
                    {shown
                        ? `${step > 1 ? "Week from " : ""}${date(shown.day)}: ${words(shown)}`
                        : "Highest: " + format(Math.max(...bars.map((one) => one.value), 0))}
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
                        aria-label={`${date(one.day)}: ${words(one)}`}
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
                                height: one.value ? Math.max((one.value / most) * 100, 2) + "%" : 0,
                            }}
                        />
                    </button>
                ))}
            </div>
            <div className="mt-1 flex justify-between text-xs text-ink-faint">
                <span>{date(bars[0].day)}</span>
                <span>{date(bars[bars.length - 1].day)}</span>
            </div>
        </figure>
    )
}
