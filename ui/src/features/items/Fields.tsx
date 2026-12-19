import { Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { SlidersHorizontal } from "@kam/ui/icons"
import { Fragment } from "react"
import { dayText } from "../../shared/lib/dates"
import { FieldInput } from "./FieldInput"

// The fields that a project adds to its work items.

export const fieldKinds = {
    text: "Text",
    number: "Number",
    date: "Date",
    choice: "One choice",
    choices: "Several choices",
    person: "Person",
    checkbox: "Checkbox",
    link: "Link",
} as const
type Kind = keyof typeof fieldKinds

export type Field = {
    id: string
    name: string
    kind: Kind
    hint: string
    position: number
    archived: boolean
    used: number
    options: { id: string; name: string; archived: boolean }[]
}
type Person = { id: string; name: string; email: string; assignable: boolean; readOnly?: string }

export const choosing = (field: Field) => field.kind === "choice" || field.kind === "choices"

/** A value in words. Nothing set gives nothing. */
export function fieldText(field: Field, value: string[] | undefined, people: Person[]) {
    if (!value?.length) return ""
    if (choosing(field))
        return field.options
            .filter((one) => value.includes(one.id))
            .map((one) => one.name)
            .join(", ")
    if (field.kind === "person")
        return people.find((one) => one.id === value[0])?.name ?? "Unknown person"
    if (field.kind === "date") return dayText(value[0])
    if (field.kind === "checkbox") return "Yes"
    return value[0]
}

/** "set", "none", or the ID of a choice or person. */
export function fieldMatches(value: string[] | undefined, is: string) {
    if (is === "none") return !value?.length
    return is === "set" ? !!value?.length : !!value?.includes(is)
}

/** A field as a filter of the board: all, filled in, empty, or one of its choices or people. */
export function FieldFilter({
    field,
    value,
    people,
    change,
}: {
    field: Field
    value: string
    people: Person[]
    change: (value: string) => void
}) {
    const yes = field.kind === "checkbox"
    let list: { id: string; name: string }[] = []
    if (choosing(field)) list = field.options
    if (field.kind === "person") list = people
    return (
        <label>
            {field.name}
            <select
                className="block"
                value={value}
                onChange={(event) => change(event.target.value)}
            >
                <option value="">All</option>
                <option value="set">{yes ? "Yes" : "Filled in"}</option>
                <option value="none">{yes ? "No" : "Empty"}</option>
                {list.map((one) => (
                    <option key={one.id} value={one.id}>
                        {one.name}
                    </option>
                ))}
            </select>
        </label>
    )
}

export type Rows = {
    fields: Field[]
    values: Record<string, string[]>
    people: Person[]
    busy: boolean
    canEdit: boolean
    save: (field: string, value: string[]) => void
}

/** The rows on a work item. When the item is shown small, the filled ones become chips with the rest behind them. */
export function FieldRows({ compact, ...all }: Rows & { compact: boolean }) {
    const shown = all.fields.filter((field) => !field.archived)
    if (!shown.length) return null
    const rows = shown.map((field) => (
        <Fragment key={field.id}>
            <span className="min-w-0 text-muted" title={field.hint || undefined}>
                <span className="truncate">{field.name}</span>
            </span>
            <FieldInput
                {...all}
                field={field}
                value={all.values[field.id] ?? []}
                save={(value) => all.save(field.id, value)}
            />
        </Fragment>
    ))
    if (!compact) return rows
    const filled = shown.filter((field) => all.values[field.id]?.length)
    if (!filled.length && !all.canEdit) return null
    return (
        <Popover>
            <PopoverTrigger className="compact-dates" aria-label="Fields of this project">
                <SlidersHorizontal size={14} />
                <span className="truncate">
                    {filled
                        .map(
                            (field) =>
                                field.name +
                                ": " +
                                fieldText(field, all.values[field.id], all.people),
                        )
                        .join(" · ") || "Fields"}
                </span>
            </PopoverTrigger>
            <PopoverContent
                className="z-55 grid max-h-[60dvh] w-[min(380px,92vw)] grid-cols-[minmax(80px,130px)_minmax(0,1fr)] items-center gap-x-3 gap-y-1.5 overflow-auto *:justify-self-start"
                align="start"
            >
                {rows}
            </PopoverContent>
        </Popover>
    )
}
