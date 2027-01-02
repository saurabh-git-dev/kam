import {
    Button,
    Popover,
    PopoverContent,
    PopoverTitle,
    PopoverTrigger,
    Segmented,
    SegmentedItem,
} from "@kam/ui"
import { SlidersHorizontal } from "@kam/ui/icons"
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
import { DisplayHeading, DisplayNote, SwitchRow, TickList } from "./DisplayParts"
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

/** Shorter names than the sort menus use, so the order fits on one segmented track. */
const sortShort: Record<Sort, string> = {
    manual: "Manual",
    priority: "Priority",
    due: "Due",
    created: "Newest",
    oldest: "Oldest",
    updated: "Updated",
    title: "Title",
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
            <PopoverTrigger render={<Button size="sm" variant="ghost" aria-label="Display" />}>
                <SlidersHorizontal />
                <span className="hidden sm:inline">Display</span>
            </PopoverTrigger>
            <PopoverContent align="end" aria-label="Display" className="w-90 gap-0 p-0">
                <PopoverTitle className="flex h-9.5 shrink-0 items-center border-b border-line px-3 font-semibold">
                    Display
                </PopoverTitle>
                <div className="slim-scrollbar min-h-0 overflow-y-auto px-3 pt-0.5 pb-3.5">
                    <DisplayHeading>Group by</DisplayHeading>
                    <TickList
                        label="Group by"
                        value={display.group}
                        options={Object.entries(groupNames).map(([value, label]) => ({
                            value,
                            label,
                            hint: groupHints[value as Group],
                        }))}
                        onChange={(group) => setGroup(group as Group)}
                    />
                    {groupNote(display.group) && (
                        <DisplayNote>{groupNote(display.group)}</DisplayNote>
                    )}
                    <ColumnToggles />
                    <DisplayHeading id="display-sort">Order in a group</DisplayHeading>
                    <Segmented
                        aria-labelledby="display-sort"
                        value={[display.sort]}
                        onValueChange={([sort]) => sort && arrange({ sort: sort as Sort })}
                    >
                        {(Object.keys(sortNames) as Sort[]).map((sort) => (
                            <SegmentedItem key={sort} value={sort} title={sortNames[sort]}>
                                {sortShort[sort]}
                            </SegmentedItem>
                        ))}
                    </Segmented>
                    {display.sort === "manual" && (
                        <p className="mt-2 text-xs text-ink-faint max-md:hidden">
                            Drag items, or focus a title and press Alt with an arrow key.
                        </p>
                    )}
                    <DisplayHeading>When a change moves an item</DisplayHeading>
                    <TickList
                        label="When a change moves an item"
                        value={landing}
                        options={landings.map((value) => ({ value, ...landingNames[value] }))}
                        onChange={(value) => setLanding(value as Landing)}
                    />
                    <DisplayHeading>Shown on each item</DisplayHeading>
                    <div role="group" aria-label="Shown on each item" className="grid gap-px">
                        {properties.map((property) => (
                            <SwitchRow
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
                            </SwitchRow>
                        ))}
                        {fields.map((field) => (
                            <SwitchRow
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
                            </SwitchRow>
                        ))}
                    </div>
                </div>
            </PopoverContent>
        </Popover>
    )
}
