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
import { ColumnToggles } from "./ColumnToggles"
import { useBoard } from "../../hooks/useBoardContext"
import { useShows } from "./CardParts"
import { tableProperties } from "./TableView"

/** The Display menu: grouping, order, the properties the cards show, and cancelled work. */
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
                <label>
                    Group by
                    <select
                        className="block"
                        value={display.group}
                        onChange={(event) => arrange({ group: event.target.value as Group })}
                    >
                        {Object.entries(groupNames).map(([value, name]) => (
                            <option key={value} value={value}>
                                {name}
                            </option>
                        ))}
                    </select>
                </label>
                <label>
                    Default sort
                    <select
                        className="block"
                        value={display.sort}
                        onChange={(event) => arrange({ sort: event.target.value as Sort })}
                    >
                        {Object.entries(sortNames).map(([value, name]) => (
                            <option key={value} value={value}>
                                {name}
                            </option>
                        ))}
                    </select>
                    {display.sort === "manual" && (
                        <small className="mt-1 block font-normal text-muted max-md:hidden">
                            Drag items, or focus a title and press Alt with an arrow key.
                        </small>
                    )}
                </label>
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
