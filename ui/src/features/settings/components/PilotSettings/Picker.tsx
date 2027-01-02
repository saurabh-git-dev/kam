import type { ReactNode } from "react"
import { Select, SelectContent, SelectItem, SelectTrigger } from "@kam/ui"

export type PickerItem = { value: string; label: string; icon?: ReactNode }

/** One value of a short list, such as a period or a provider, each with an icon when it has one. */
export function Picker({
    label,
    value,
    items,
    placeholder,
    disabled,
    onChange,
}: {
    label: string
    value: string
    items: PickerItem[]
    placeholder?: string
    disabled?: boolean
    onChange: (value: string) => void
}) {
    const chosen = items.find((one) => one.value === value)
    return (
        <Select
            items={items}
            value={value || null}
            disabled={disabled}
            onValueChange={(next) => next != null && onChange(String(next))}
        >
            <SelectTrigger aria-label={label} size="sm" className="max-w-64 gap-1.5">
                <span className="flex min-w-0 flex-1 items-center gap-1.5">
                    {chosen?.icon}
                    <span className={chosen ? "truncate" : "truncate text-ink-faint"}>
                        {chosen?.label ?? placeholder}
                    </span>
                </span>
            </SelectTrigger>
            <SelectContent className="w-auto">
                {items.map((one) => (
                    <SelectItem key={one.value} value={one.value}>
                        <span className="flex items-center gap-2">
                            {one.icon}
                            {one.label}
                        </span>
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    )
}
