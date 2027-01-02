import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import {
    agoText,
    dateText,
    dayOnly,
    dayText,
    exactDayLines,
    exactLines,
    fullText,
    timeText,
} from "../lib/dates"

const forms = { ago: agoText, date: dateText, full: fullText, day: dayOnly, time: timeText }

type DateTextProps = { className?: string } & (
    | {
          /** A moment. */
          at: string
          /** How it reads: time ago by default. */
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

/** A date, a time or a moment in the person's formats, with the exact value in a tooltip. */
export function DateText({ at, day, form = "ago", className }: DateTextProps) {
    const text = day === undefined ? forms[form](at) : dayText(day)
    const lines = day === undefined ? exactLines(at) : exactDayLines(day)
    return (
        <Tooltip delay={250}>
            <TooltipTrigger render={<time dateTime={day ?? at} className={className} />}>
                {text}
            </TooltipTrigger>
            <TooltipContent container={document.body} className="flex-col items-start gap-0.5">
                {lines.map((line) => (
                    <span key={line}>{line}</span>
                ))}
            </TooltipContent>
        </Tooltip>
    )
}
