import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@kam/ui"

/** One value of a short list, such as a model or an effort level. */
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
    items: { value: string; label: string }[]
    placeholder?: string
    disabled?: boolean
    onChange: (value: string) => void
}) {
    return (
        <Select
            items={items}
            value={value || null}
            disabled={disabled}
            onValueChange={(next) => next != null && onChange(String(next))}
        >
            <SelectTrigger aria-label={label} size="sm" className="min-w-40">
                <SelectValue placeholder={placeholder} />
            </SelectTrigger>
            <SelectContent>
                {items.map((one) => (
                    <SelectItem key={one.value} value={one.value}>
                        {one.label}
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    )
}
