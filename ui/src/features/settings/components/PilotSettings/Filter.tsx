import { Picker } from "./Picker"

const all = "*"

/** Narrows a usage page to one value, or shows all of them. The chosen value stays listed after the data changes. */
export function Filter({
    label,
    every,
    value,
    items,
    onChange,
}: {
    label: string
    /** The choice that is no filter, such as "All models". */
    every: string
    value?: string
    items: { value: string; label: string }[]
    onChange: (value: string | undefined) => void
}) {
    const listed =
        value && !items.some((one) => one.value === value)
            ? [...items, { value, label: value }]
            : items
    return (
        <Picker
            label={label}
            value={value ?? all}
            items={[{ value: all, label: every }, ...listed]}
            onChange={(next) => onChange(next === all ? undefined : next)}
        />
    )
}

export const periods = [
    { value: "1", label: "Today" },
    { value: "7", label: "Last 7 days" },
    { value: "30", label: "Last 30 days" },
    { value: "90", label: "Last 90 days" },
    { value: "365", label: "Last year" },
]
