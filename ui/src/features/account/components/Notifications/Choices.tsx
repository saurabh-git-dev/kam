import type { ReactNode } from "react"
import { toggle } from "../../notificationRules"

export function Choices<T extends string>({
    label,
    list,
    choices,
    any,
    onChange,
    disabled,
}: {
    label: string
    list: T[]
    choices: [T, string][]
    any: string
    onChange: (list: T[]) => void
    disabled: boolean
}) {
    const options: [T | null, string][] = [[null, any], ...choices]
    return (
        <div role="group" aria-label={label} className="flex flex-wrap items-center gap-1.5">
            <span aria-hidden className="w-24 shrink-0 text-xs text-ink-faint">
                {label}
            </span>
            {options.map(([id, name]) => {
                const on = id === null ? !list.length : list.includes(id)
                return (
                    <Pill
                        key={id ?? ""}
                        on={on}
                        disabled={disabled}
                        onClick={() => onChange(toggle(list, id))}
                    >
                        {name}
                    </Pill>
                )
            })}
        </div>
    )
}

/** One choice that is on or off, as a small pressed button. */
export function Pill({
    on,
    disabled,
    onClick,
    children,
}: {
    on: boolean
    disabled: boolean
    onClick: () => void
    children: ReactNode
}) {
    return (
        <button
            type="button"
            aria-pressed={on}
            disabled={disabled}
            onClick={onClick}
            className={
                "rounded-md border px-2 py-0.5 text-xs " +
                (on
                    ? "border-primary bg-primary/15 text-ink"
                    : "border-line text-ink-faint hover:bg-hover")
            }
        >
            {children}
        </button>
    )
}
