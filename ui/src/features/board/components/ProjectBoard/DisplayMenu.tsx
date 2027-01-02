import {
    Button,
    Checkbox,
    Picker,
    Popover,
    PopoverContent,
    PopoverTrigger,
    type ListOption,
} from "@kam/ui"
import { ChevronDown, SlidersHorizontal } from "@kam/ui/icons"
import type { ReactNode } from "react"
import {
    groupNames,
    propertyNames,
    sortNames,
    type Group,
    type Property,
    type Sort,
} from "../../../items/boardDisplay"
import { landings, type Landing } from "../../hooks/useBoardArrangement"
import { ColumnToggles } from "./ColumnToggles"
import { startColumns } from "./ColumnEditor"
import { useBoard } from "../../hooks/useBoard"
import { useShows } from "./CardParts"
import { tableProperties } from "./TableView"

const groupHints: Partial<Record<Group, string>> = {
    stateGroup: "Backlog, Unstarted, Started…",
    custom: "Your own, from statuses",
}

export const landingNames: Record<Landing, { label: string; hint: string }> = {
    flash: { label: "Follow it and flash it", hint: "It keeps the group's order" },
    top: { label: "Put it on top of its group", hint: "Until you reload" },
    hold: { label: "Keep it in place until I move on", hint: "It shows where it will go" },
}

const heading = "text-sm font-medium text-ink-faint"
const note = "text-sm text-ink-faint"

function Choice({
    label,
    value,
    options,
    onChange,
}: {
    label: string
    value: string
    options: ListOption[]
    onChange: (value: string) => void
}) {
    return (
        <div className="grid gap-1">
            <span className={heading}>{label}</span>
            <Picker
                label={label}
                options={options}
                value={value}
                onChange={onChange}
                trigger={
                    <Button variant="outline" size="sm" className="justify-between">
                        {options.find((option) => option.value === value)?.label}
                        <ChevronDown />
                    </Button>
                }
            />
        </div>
    )
}

function Check({
    checked,
    onChange,
    children,
}: {
    checked: boolean
    onChange: (checked: boolean) => void
    children: ReactNode
}) {
    return (
        <label className="flex min-w-0 items-center gap-2 text-sm">
            <Checkbox checked={checked} onCheckedChange={(next) => onChange(next === true)} />
            <span className="truncate">{children}</span>
        </label>
    )
}

function groupNote(group: Group) {
    if (group === "assignee")
        return "An item with two assignees is in both groups. Dropping it swaps the one it came from."
    if (group === "label")
        return "An item with two labels is in both groups. Dropping it swaps the one it came from."
    if (group === "stateGroup")
        return "Each group holds the statuses of its kind. A card dropped on one takes its first status."
    if (group === "custom")
        return "A column holds one status or several. The arrow marks the status a card dropped there gets."
    return ""
}

/** How the board groups, orders and shows its items, in a popover beside its button (R22). */
export function DisplayMenu() {
    const { display, arrange, layout, view, data, landing, setLanding } = useBoard()
    const shows = useShows()
    const { fields, shownFields } = view
    const setGroup = (group: Group) =>
        arrange(
            group === "custom" && !display.columns?.length
                ? { group, columns: startColumns(display, data.states) }
                : { group },
        )
    const properties = (Object.keys(propertyNames) as Property[]).filter(
        (property) => layout !== "table" || tableProperties.includes(property),
    )
    return (
        <Popover>
            <PopoverTrigger render={<Button size="sm" variant="outline" aria-label="Display" />}>
                <SlidersHorizontal />
                <span className="hidden sm:inline">Display</span>
            </PopoverTrigger>
            <PopoverContent align="end" className="w-80 gap-4 p-3">
                <div className="grid gap-2">
                    <Choice
                        label="Group by"
                        value={display.group}
                        options={Object.entries(groupNames).map(([value, label]) => ({
                            value,
                            label,
                            hint: groupHints[value as Group],
                        }))}
                        onChange={(group) => setGroup(group as Group)}
                    />
                    {groupNote(display.group) && <p className={note}>{groupNote(display.group)}</p>}
                    <ColumnToggles />
                </div>
                <div className="grid gap-1">
                    <Choice
                        label="Order in a group"
                        value={display.sort}
                        options={Object.entries(sortNames).map(([value, label]) => ({
                            value,
                            label,
                        }))}
                        onChange={(sort) => arrange({ sort: sort as Sort })}
                    />
                    {display.sort === "manual" && (
                        <p className={note + " max-md:hidden"}>
                            Drag items, or focus a title and press Alt with an arrow key.
                        </p>
                    )}
                </div>
                <Choice
                    label="When a change moves an item"
                    value={landing}
                    options={landings.map((value) => ({ value, ...landingNames[value] }))}
                    onChange={(value) => setLanding(value as Landing)}
                />
                <fieldset className="grid gap-2">
                    <legend className={heading + " mb-2"}>Shown on each item</legend>
                    <div className="grid grid-cols-2 gap-x-3 gap-y-2">
                        {properties.map((property) => (
                            <Check
                                key={property}
                                checked={shows(property)}
                                onChange={(on) =>
                                    arrange({
                                        hidden: on
                                            ? display.hidden.filter((one) => one !== property)
                                            : [...display.hidden, property],
                                    })
                                }
                            >
                                {propertyNames[property]}
                            </Check>
                        ))}
                        {fields.map((field) => (
                            <Check
                                key={field.id}
                                checked={shownFields.includes(field)}
                                onChange={(on) =>
                                    arrange({
                                        fields: fields
                                            .filter((one) =>
                                                one === field ? on : shownFields.includes(one),
                                            )
                                            .map((one) => one.id),
                                    })
                                }
                            >
                                {field.name}
                            </Check>
                        ))}
                    </div>
                </fieldset>
            </PopoverContent>
        </Popover>
    )
}
