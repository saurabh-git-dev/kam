import type { ListOption } from "@kam/ui"
import { clockText } from "../lib/dates"
import { PickField } from "./PickField"

const pad = (n: number) => String(n).padStart(2, "0")
/** Every quarter of an hour, as 09:15. */
const quarters = Array.from(
    { length: 96 },
    (_, i) => pad(Math.floor(i / 4)) + ":" + pad((i % 4) * 15),
)

/** The quarter of an hour nearest to now, where the list opens when no time is chosen. */
function nearNow() {
    const now = new Date()
    return quarters[Math.round((now.getHours() * 60 + now.getMinutes()) / 15) % quarters.length]
}

/**
 * A time of day of a form, stored as 09:30, picked from the quarters of an hour and shown in the person's clock. A
 * time set elsewhere that is not on a quarter stays in the list.
 */
export function TimeField({
    label,
    value,
    onChange,
    disabled,
    className,
}: {
    label: string
    value: string
    onChange: (time: string) => void
    disabled?: boolean
    /** Layout only, such as a width. */
    className?: string
}) {
    const times = quarters.includes(value) || !value ? quarters : [...quarters, value].toSorted()
    const options: ListOption[] = times.map((time) => ({ value: time, label: clockText(time) }))
    return (
        <PickField
            label={label}
            options={options}
            value={value}
            onChange={onChange}
            disabled={disabled}
            className={className}
            startAt={value || nearNow()}
        />
    )
}
