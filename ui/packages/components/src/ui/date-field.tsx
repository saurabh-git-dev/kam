import * as React from "react"
import { CalendarDays } from "lucide-react"
import { cn } from "../lib/utils"
import { Button } from "./button"
import { Calendar } from "./calendar"
import { Popover, PopoverContent, PopoverTrigger } from "./popover"

const fieldLook =
    "flex h-ctl w-full min-w-0 items-center gap-2 rounded-lg border border-line-strong bg-panel px-2.5 text-left text-sm text-ink focus-ring transition-shadow duration-120 ease-out disabled:cursor-not-allowed disabled:opacity-50 motion-reduce:transition-none [&>svg]:ml-auto [&>svg]:size-4 [&>svg]:flex-none [&>svg]:text-ink-faint"

/**
 * A day, picked on kam's calendar in a popover. `value` is an ISO date ("2027-01-04") or empty; the field shows
 * `text`, the day as the app formats it, or the placeholder. Clear is offered once a day is set.
 */
function DateField({
    value,
    text,
    placeholder = "None",
    label,
    min,
    max,
    disabled,
    className,
    onValueChange,
}: {
    value?: string
    text?: React.ReactNode
    placeholder?: string
    /** The field's accessible name, such as "Due date". */
    label: string
    min?: string
    max?: string
    disabled?: boolean
    className?: string
    onValueChange: (value: string) => void
}) {
    const [open, setOpen] = React.useState(false)
    const choose = (next: string) => {
        setOpen(false)
        if (next !== (value || "")) onValueChange(next)
    }
    return (
        <Popover open={open} onOpenChange={setOpen}>
            <PopoverTrigger
                disabled={disabled}
                render={
                    <button
                        type="button"
                        data-slot="date-field"
                        aria-label={label + (value ? ", " + value : "")}
                    />
                }
                className={cn(fieldLook, className)}
            >
                <span className={cn("truncate", !value && "text-ink-faint")}>
                    {value ? text || value : placeholder}
                </span>
                <CalendarDays aria-hidden="true" />
            </PopoverTrigger>
            <PopoverContent align="start" className="w-auto gap-1 p-1">
                <Calendar
                    value={value || null}
                    defaultMonth={value ? value.slice(0, 7) : undefined}
                    min={min}
                    max={max}
                    onValueChange={(next) => typeof next === "string" && choose(next)}
                />
                {value && (
                    <Button variant="ghost" size="sm" onClick={() => choose("")}>
                        Clear
                    </Button>
                )}
            </PopoverContent>
        </Popover>
    )
}

export { DateField }
