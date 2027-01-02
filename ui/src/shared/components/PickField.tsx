import { Button, Picker, type ListOption } from "@kam/ui"
import { ChevronDown } from "@kam/ui/icons"

/**
 * One value out of a list, as a field of a form or a setting: the anchored Picker behind a button that shows the
 * choice. With name, a hidden input carries the value into the form's data.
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
}: {
    label: string
    options: ListOption[]
    value: string
    onChange: (value: string) => void
    id?: string
    name?: string
    disabled?: boolean
    placeholder?: string
    /** Layout only, such as a width. */
    className?: string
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
                trigger={
                    <Button
                        id={id}
                        type="button"
                        variant="outline"
                        aria-label={label}
                        disabled={disabled}
                        className={"min-w-0 justify-between " + (className ?? "")}
                    >
                        {chosen?.icon}
                        <span className={"truncate" + (chosen ? "" : " text-ink-faint")}>
                            {chosen?.label ?? placeholder}
                        </span>
                        <ChevronDown size={14} />
                    </Button>
                }
            />
        </>
    )
}
