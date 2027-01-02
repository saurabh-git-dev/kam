import {
    Button,
    DateField,
    Popover,
    PopoverContent,
    PopoverTrigger,
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from "@kam/ui"
import type { ReactNode } from "react"
import { dayText } from "../../../../shared/lib/dates"
import type { Item } from "../../../items/boardDisplay"
import { ActionMenu, type MenuEntry } from "./ActionMenu"
import { DueMark } from "./InlineMarks"

export const priorities = ["urgent", "high", "medium", "low", "none"]
export const byId =
    <T extends { id: string; name: string }>(list: T[]) =>
    (id: string) =>
        list.find((one) => one.id === id)?.name ?? "None"
export const named = (value: string) =>
    value === "none" ? "No priority" : value[0].toUpperCase() + value.slice(1)

export function common(
    items: Item[],
    value: (item: Item) => string,
    name: (value: string) => string,
) {
    const values = new Set(items.map(value))
    return values.size === 1 ? name([...values][0]) : "Mixed"
}

export function shared(items: Item[], value: (item: Item) => string) {
    const values = new Set(items.map(value))
    return values.size === 1 ? [...values][0] : undefined
}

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
        <Tooltip>
            <ActionMenu
                title={label}
                entries={entries}
                trigger={
                    <TooltipTrigger
                        render={
                            <Button
                                variant="ghost"
                                size="sm"
                                className="max-w-44 gap-1.5 px-2"
                                aria-label={label + ": " + value}
                            />
                        }
                    >
                        {mark}
                    </TooltipTrigger>
                }
            />
            <TooltipContent>{label + ": " + value}</TooltipContent>
        </Tooltip>
    )
}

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
                <DateField
                    label="Due date"
                    placeholder="Pick a day"
                    min="2000-01-01"
                    max="2199-12-31"
                    onValueChange={(day) => day && bulk.due(day)}
                />
                <Button variant="outline" size="sm" onClick={() => bulk.due("")}>
                    Clear due date
                </Button>
            </PopoverContent>
        </Popover>
    )
}
