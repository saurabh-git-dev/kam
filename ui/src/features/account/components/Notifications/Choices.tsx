import { toggle } from "../../notificationRules"

/** One filter of a rule: "Any", or some of the choices, as buttons that stay pressed. */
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
            <span aria-hidden className="w-24 shrink-0 text-xs text-muted">
                {label}
            </span>
            {options.map(([id, name]) => {
                const on = id === null ? !list.length : list.includes(id)
                return (
                    <button
                        key={id ?? ""}
                        type="button"
                        aria-pressed={on}
                        disabled={disabled}
                        onClick={() => onChange(toggle(list, id))}
                        className={
                            "rounded-md border px-2 py-0.5 text-xs " +
                            (on
                                ? "border-primary bg-primary/15 text-foreground"
                                : "border-line text-muted hover:bg-soft")
                        }
                    >
                        {name}
                    </button>
                )
            })}
        </div>
    )
}
