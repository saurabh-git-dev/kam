import { Button, Input, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import type { ReactNode } from "react"
import { dayText } from "../../../../shared/lib/dates"
import type { Item } from "../../../items/boardDisplay"
import { ActionMenu, type MenuEntry } from "./ActionMenu"
import { DueMark } from "./InlineMarks"

export const priorities = ["urgent", "high", "medium", "low", "none"]
/** The name of the one with this id, or None. */
export const byId =
    <T extends { id: string; name: string }>(list: T[]) =>
    (id: string) =>
        list.find((one) => one.id === id)?.name ?? "None"
export const named = (value: string) =>
    value === "none" ? "No priority" : value[0].toUpperCase() + value.slice(1)

/** The value every selected item shares, or "Mixed" when they differ. */
export function common(
    items: Item[],
    value: (item: Item) => string,
    name: (value: string) => string,
) {
    const values = new Set(items.map(value))
    return values.size === 1 ? name([...values][0]) : "Mixed"
}

/** The one value every selected item shares, or undefined when they differ. */
export function shared(items: Item[], value: (item: Item) => string) {
    const values = new Set(items.map(value))
    return values.size === 1 ? [...values][0] : undefined
}

/** A property as its icon and value; its name is read aloud and shows on hover. */
export function Picker({
    label,
    value,
    mark,
    entries,
}: {
    label: string
    value: string
    mark: ReactNode
    entries: MenuEntry[]
}) {
    return (
        <ActionMenu
            title={label}
            entries={entries}
            trigger={
                <Button
                    variant="ghost"
                    size="sm"
                    className="max-w-44 gap-1.5 px-2"
                    aria-label={label + ": " + value}
                    title={label + ": " + value}
                >
                    {mark}
                </Button>
            }
        />
    )
}

/** The due day of the selected items, set or cleared for all of them. */
export function DuePicker({ items, due }: { items: Item[]; due: (day: string) => void }) {
    const bulk = { due }
    return (
        <Popover>
            <PopoverTrigger
                render={<Button variant="ghost" size="sm" className="gap-1.5 px-2" />}
                aria-label={
                    "Due: " +
                    common(
                        items,
                        (item) => item.dueDate,
                        (day) => day || "None",
                    )
                }
            >
                <DueMark
                    text={common(
                        items,
                        (item) => item.dueDate,
                        (day) => (day ? "→ " + dayText(day) : ""),
                    )}
                />
            </PopoverTrigger>
            <PopoverContent className="grid w-56 gap-2">
                <Input
                    type="date"
                    aria-label="Due date"
                    min="2000-01-01"
                    max="2199-12-31"
                    onChange={(e) => e.target.value && bulk.due(e.target.value)}
                />
                <Button variant="outline" size="sm" onClick={() => bulk.due("")}>
                    Clear due date
                </Button>
            </PopoverContent>
        </Popover>
    )
}
