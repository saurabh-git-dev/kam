import { Button, Calendar, cn, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { CalendarDays, X } from "@kam/ui/icons"
import { useState } from "react"
import { dayText, today } from "../lib/dates"
import { fieldTrigger } from "./PickField"

/**
 * A day of a form, stored as 2027-01-04: a field that reads in the person's date format and opens kam's calendar. With
 * onClear, an empty day is allowed and a button empties it.
 */
export function DayField({
    label,
    value,
    onChange,
    onClear,
    min,
    placeholder = "Pick a day",
    disabled,
    className,
}: {
    label: string
    value: string
    onChange: (day: string) => void
    onClear?: () => void
    min?: string
    placeholder?: string
    disabled?: boolean
    /** Layout only, such as a width. */
    className?: string
}) {
    const [open, setOpen] = useState(false)
    return (
        <span className={cn("flex items-center gap-1", className)}>
            <Popover open={open} onOpenChange={setOpen}>
                <PopoverTrigger
                    disabled={disabled}
                    type="button"
                    className={fieldTrigger}
                    aria-label={label + (value ? ": " + dayText(value) : "")}
                >
                    <CalendarDays className="text-ink-faint" />
                    <span className={cn("truncate", !value && "text-ink-faint")}>
                        {value ? dayText(value) : placeholder}
                    </span>
                </PopoverTrigger>
                <PopoverContent align="start" className="w-auto p-1">
                    <Calendar
                        mode="single"
                        value={value || null}
                        defaultMonth={(value || min || today()).slice(0, 7)}
                        min={min}
                        onValueChange={(day) => {
                            if (typeof day !== "string") return
                            onChange(day)
                            setOpen(false)
                        }}
                    />
                </PopoverContent>
            </Popover>
            {onClear && value && (
                <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={"Clear " + label.toLowerCase()}
                    title="Clear"
                    disabled={disabled}
                    onClick={onClear}
                >
                    <X />
                </Button>
            )}
        </span>
    )
}
