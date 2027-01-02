import { Picker, cn, type ListOption } from "@kam/ui"
import { ChevronDown } from "@kam/ui/icons"

/** A button that opens a choice and looks like an Input, as the fields of a form do. */
export const fieldTrigger =
    "flex h-ctl w-full min-w-0 items-center gap-2 rounded-lg border border-line-strong bg-panel px-2.5 text-left text-sm font-normal text-ink focus-ring transition-shadow duration-120 ease-out disabled:cursor-not-allowed disabled:bg-sub disabled:opacity-50 aria-invalid:border-bad motion-reduce:transition-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4"

/**
 * One value out of a list, as a field of a form or a setting: the anchored Picker behind a button that looks like an
 * Input, full width, the choice on the left and a chevron on the right. With name, a hidden input carries the value
 * into the form's data.
 */
export function PickField({
    label,
    options,
    value,
    onChange,
    id,
    name,
    disabled,
    placeholder = "Choose…",
    className,
    startAt,
}: {
    label: string
    options: ListOption[]
    value: string
    onChange: (value: string) => void
    id?: string
    name?: string
    disabled?: boolean
    placeholder?: string
    /** Layout only, such as w-auto beside other controls in a row. */
    className?: string
    /** The option the list opens at, when it is not the chosen one. */
    startAt?: string
}) {
    const chosen = options.find((one) => one.value === value)
    return (
        <>
            {name && <input type="hidden" name={name} value={value} />}
            <Picker
                label={label}
                options={options}
                value={value}
                onChange={onChange}
                disabled={disabled}
                fit
                startAt={startAt ?? value}
                trigger={
                    <button
                        id={id}
                        type="button"
                        data-slot="pick-field"
                        aria-label={label}
                        disabled={disabled}
                        className={cn(fieldTrigger, className)}
                    >
                        {chosen?.icon}
                        <span className={cn("min-w-0 truncate", !chosen && "text-ink-faint")}>
                            {chosen?.label ?? placeholder}
                        </span>
                        <ChevronDown className="ml-auto size-3.5 text-ink-faint" />
                    </button>
                }
            />
        </>
    )
}
