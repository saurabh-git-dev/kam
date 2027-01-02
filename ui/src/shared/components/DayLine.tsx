import { dayName } from "../lib/dates"

/** A line across a feed with the day in its middle, over the first entry of that day. */
export const DayLine = ({ at }: { at: string }) => (
    <p className="flex items-center gap-3 text-xs font-medium text-ink-faint before:h-px before:flex-1 before:bg-line after:h-px after:flex-1 after:bg-line">
        {dayName(at)}
    </p>
)
