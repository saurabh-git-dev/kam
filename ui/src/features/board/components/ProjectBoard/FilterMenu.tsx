import { Button, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { Filter } from "@kam/ui/icons"
import { FieldFilter } from "../../../items/Fields"
import { labelOption, personOption } from "../../../items/ItemPickers"
import { Priority } from "../../../items/WorkUI"
import { useBoard } from "../../hooks/useBoardContext"
import { FilterPicker, listChoices } from "./FilterPicker"
import { StatusFilter } from "./StatusFilter"

const priorities = ["urgent", "high", "medium", "low", "none"]

/** The Filter menu: label, assignee, status, cycle, module, snooze, priority, own fields and mine. */
export function FilterMenu() {
    const { data, view, display, arrange, filters } = useBoard()
    const { labels, cycles, modules, people } = data
    // As the assign picker: people who can take work, and someone who can't any more only while they are chosen.
    const pickable = view.assignable.filter(
        (person) => person.assignable || view.assigneeFilters.includes(person.id),
    )
    return (
        <Popover>
            <PopoverTrigger render={<Button size="sm" variant="outline" aria-label="Filter" />}>
                <Filter />
                <span className="hidden sm:inline">Filter</span>
            </PopoverTrigger>
            <PopoverContent align="end">
                {labels.length > 0 && (
                    <FilterPicker
                        name="label"
                        title="Label"
                        multiple
                        chosen={view.labelFilters}
                        search="Find labels"
                        choices={listChoices(
                            "All labels",
                            "No label",
                            labels.map((label) => labelOption(label, false)),
                        )}
                        change={(chosen) => arrange({ labels: chosen })}
                    />
                )}
                {pickable.length > 0 && (
                    <FilterPicker
                        name="assignee"
                        title="Assignee"
                        multiple
                        chosen={view.assigneeFilters}
                        search="Find people"
                        choices={listChoices(
                            "All assignees",
                            "Unassigned",
                            pickable.map((person) => personOption(person, false)),
                        )}
                        change={(assignees) => arrange({ assignees })}
                    />
                )}
                <StatusFilter />
                {cycles.length > 0 && (
                    <FilterPicker
                        name="cycle"
                        title="Cycle"
                        chosen={[view.cycleFilter]}
                        search="Find cycles"
                        choices={listChoices(
                            "All cycles",
                            "No cycle",
                            cycles.map((cycle) => ({ id: cycle.id, text: cycle.name })),
                        )}
                        change={([cycle = ""]) => arrange({ cycle })}
                    />
                )}
                {modules.length > 0 && (
                    <FilterPicker
                        name="module"
                        title="Module"
                        chosen={[view.moduleFilter]}
                        search="Find modules"
                        choices={listChoices(
                            "All modules",
                            "No module",
                            modules.map((module) => ({ id: module.id, text: module.name })),
                        )}
                        change={([module = ""]) => arrange({ module })}
                    />
                )}
                <FilterPicker
                    name="snooze"
                    title="Snooze"
                    chosen={[display.snooze ?? "active"]}
                    choices={[
                        { id: "active", text: "Not snoozed" },
                        {
                            id: "snoozed",
                            text: "Snoozed (" + view.items.filter(view.isSnoozed).length + ")",
                        },
                        { id: "all", text: "All items" },
                    ]}
                    change={([snooze]) => arrange({ snooze })}
                />
                <FilterPicker
                    name="priority"
                    title="Priority"
                    chosen={[filters.priority]}
                    choices={listChoices(
                        "All priorities",
                        "",
                        priorities.map((value) => ({
                            id: value,
                            text: value === "none" ? "No priority" : value,
                            display: <Priority value={value} />,
                        })),
                    )}
                    change={([priority = ""]) => filters.setPriority(priority)}
                />
                {view.fields.map((field) => (
                    <FieldFilter
                        key={field.id}
                        field={field}
                        people={people}
                        value={display.fieldFilters?.[field.id] ?? ""}
                        change={(is) =>
                            arrange({
                                // A filter on a field that is gone goes away too.
                                fieldFilters: Object.fromEntries(
                                    [
                                        ...view.fieldFilters.map((one) => [one.id, one.is]),
                                        [field.id, is],
                                    ].filter(([, value]) => value),
                                ),
                            })
                        }
                    />
                ))}
                <label className="flex items-center gap-2">
                    <input
                        className="w-auto"
                        type="checkbox"
                        checked={filters.onlyMine}
                        onChange={(e) => filters.setOnlyMine(e.target.checked)}
                    />
                    Assigned to me
                </label>
            </PopoverContent>
        </Popover>
    )
}
