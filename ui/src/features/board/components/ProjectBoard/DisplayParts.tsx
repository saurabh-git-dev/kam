import { cn, Switch } from "@kam/ui"
import { Check } from "@kam/ui/icons"
import type { ReactNode } from "react"

/** The small heading over one section of the Display popover. */
export function DisplayHeading({ id, children }: { id?: string; children: ReactNode }) {
    return (
        <h3 id={id} className="mt-3.5 mb-1.5 text-xs font-medium text-ink-faint">
            {children}
        </h3>
    )
}

export function DisplayNote({ children }: { children: ReactNode }) {
    return <p className="mt-2 text-xs/normal text-ink-faint">{children}</p>
}

export type TickOption = { value: string; label: string; hint?: string }

/** One choice out of a list, each row with its hint below and a tick at the chosen one. */
export function TickList({
    label,
    value,
    options,
    onChange,
}: {
    label: string
    value: string
    options: TickOption[]
    onChange: (value: string) => void
}) {
    return (
        <div role="radiogroup" aria-label={label} className="grid gap-px">
            {options.map((option) => {
                const on = option.value === value
                return (
                    <button
                        key={option.value}
                        type="button"
                        role="radio"
                        aria-checked={on}
                        onClick={() => !on && onChange(option.value)}
                        className={cn(
                            "flex min-h-ctl w-full flex-wrap items-center gap-x-2 rounded-md px-2.5 py-1 text-left text-sm text-ink focus-ring hover:bg-hover",
                            on && "bg-hover",
                        )}
                    >
                        <span className="min-w-0 flex-1 truncate">{option.label}</span>
                        {on && <Check aria-hidden size={14} className="text-primary-text" />}
                        {option.hint && (
                            <span className="basis-full truncate text-xs text-ink-faint">
                                {option.hint}
                            </span>
                        )}
                    </button>
                )
            })}
        </div>
    )
}

/** A row that turns one thing on or off, its switch at the end. */
export function SwitchRow({
    checked,
    onChange,
    children,
}: {
    checked: boolean
    onChange: (checked: boolean) => void
    children: ReactNode
}) {
    return (
        <label className="flex h-ctl min-w-0 cursor-default items-center gap-2 rounded-md px-2.5 text-sm text-ink hover:bg-hover">
            <span className="flex min-w-0 flex-1 items-center gap-1.5 truncate">{children}</span>
            <Switch size="sm" checked={checked} onCheckedChange={onChange} />
        </label>
    )
}
