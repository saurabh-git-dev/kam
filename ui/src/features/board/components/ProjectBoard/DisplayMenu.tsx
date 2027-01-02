import { Button, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { SlidersHorizontal } from "@kam/ui/icons"
import {
    groupNames,
    propertyNames,
    sortNames,
    type Group,
    type Property,
    type Sort,
} from "../../../items/boardDisplay"
import { PickField } from "../../../../shared/components/PickField"
import { ColumnToggles } from "./ColumnToggles"
import { useBoard } from "../../hooks/useBoard"
import { useShows } from "./CardParts"
import { tableProperties } from "./TableView"

export function DisplayMenu() {
    const { display, arrange, layout, view } = useBoard()
    const shows = useShows()
    const { fields, shownFields } = view
    return (
        <Popover>
            <PopoverTrigger render={<Button size="sm" variant="outline" aria-label="Display" />}>
                <SlidersHorizontal />
                <span className="hidden sm:inline">Display</span>
            </PopoverTrigger>
            <PopoverContent align="end">
                <div className="grid gap-1">
                    Group by
                    <PickField
                        label="Group by"
                        value={display.group}
                        options={Object.entries(groupNames).map(([value, label]) => ({
                            value,
                            label,
                        }))}
                        onChange={(group) => arrange({ group: group as Group })}
                    />
                </div>
                <div className="grid gap-1">
                    Default sort
                    <PickField
                        label="Default sort"
                        value={display.sort}
                        options={Object.entries(sortNames).map(([value, label]) => ({
                            value,
                            label,
                        }))}
                        onChange={(sort) => arrange({ sort: sort as Sort })}
                    />
                    {display.sort === "manual" && (
                        <small className="mt-1 block font-normal text-muted max-md:hidden">
                            Drag items, or focus a title and press Alt with an arrow key.
                        </small>
                    )}
                </div>
                <details>
                    <summary>Visible properties</summary>
                    <div className="mt-2 flex flex-wrap gap-3">
                        {(Object.keys(propertyNames) as Property[])
                            .filter(
                                (property) =>
                                    layout !== "table" || tableProperties.includes(property),
                            )
                            .map((property) => (
                                <label key={property} className="flex items-center gap-1">
                                    <input
                                        type="checkbox"
                                        className="w-auto"
                                        checked={shows(property)}
                                        onChange={(event) =>
                                            arrange({
                                                hidden: event.target.checked
                                                    ? display.hidden.filter(
                                                          (one) => one !== property,
                                                      )
                                                    : [...display.hidden, property],
                                            })
                                        }
                                    />
                                    {propertyNames[property]}
                                </label>
                            ))}
                        {fields.map((field) => (
                            <label key={field.id} className="flex items-center gap-1">
                                <input
                                    type="checkbox"
                                    className="w-auto"
                                    checked={shownFields.includes(field)}
                                    onChange={(event) =>
                                        arrange({
                                            fields: fields
                                                .filter((one) =>
                                                    one === field
                                                        ? event.target.checked
                                                        : shownFields.includes(one),
                                                )
                                                .map((one) => one.id),
                                        })
                                    }
                                />
                                {field.name}
                            </label>
                        ))}
                    </div>
                </details>

                <ColumnToggles />
            </PopoverContent>
        </Popover>
    )
}
