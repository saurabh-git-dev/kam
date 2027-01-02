import { Button, Chip, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import type { ReactNode } from "react"
import { Priority } from "../../../items/Priority"
import { useBoard } from "../../hooks/useBoard"
import { LabelPill } from "./CardParts"

/** The filters that are set, one chip each, in the row of the views. */
function useFilterChips() {
    const { loading, view, filters, display, data } = useBoard()
    const { labelFilters, assigneeFilters, pickedStates, cycleFilter, moduleFilter } = view
    if (loading) return []
    const chips: { key: string; chip: ReactNode }[] = []
    const add = (key: string, chip: ReactNode) => chips.push({ key, chip })
    for (const id of labelFilters) {
        const label = data.labels.find((one) => one.id === id)
        add("label" + id, label ? <LabelPill label={label} /> : <Chip>No label</Chip>)
    }
    for (const state of data.states.filter((one) => pickedStates.has(one.id)))
        add(
            "state" + state.id,
            <Chip>
                <WorkflowIcon {...state} size={14} />
                {state.name}
            </Chip>,
        )
    const lists = [
        ["assignee", assigneeFilters.join(","), "Unassigned", view.assignable],
        ["cycle", cycleFilter, "No cycle", data.cycles],
        ["module", moduleFilter, "No module", data.modules],
    ] as const
    for (const [key, value, none, list] of lists) {
        if (!value) continue
        const names = value.split(",").map((id) => {
            const one: { name: string } | undefined = list.find((entry) => entry.id === id)
            return id === "none" ? none : one?.name
        })
        add(key, <Chip>{names.join(" or ")}</Chip>)
    }
    if (filters.priority)
        add(
            "priority",
            <Chip>
                <Priority value={filters.priority} />
            </Chip>,
        )
    if (filters.onlyMine) add("mine", <Chip>Assigned to me</Chip>)
    if (display.snooze === "snoozed") add("snoozed", <Chip>Snoozed</Chip>)
    return chips
}

function More({
    chips,
    className,
}: {
    chips: ReturnType<typeof useFilterChips>
    className: string
}) {
    const { resetFilters } = useBoard()
    if (!chips.length) return null
    return (
        <Popover>
            <PopoverTrigger
                render={<Button size="sm" variant="ghost" className={className} />}
                aria-label={chips.length + " more filters"}
            >
                +{chips.length}
            </PopoverTrigger>
            <PopoverContent align="start" className="grid w-64 gap-2">
                <div className="flex flex-wrap gap-1.5">
                    {chips.map(({ key, chip }) => (
                        <span key={key} className="flex">
                            {chip}
                        </span>
                    ))}
                </div>
                <Button
                    size="sm"
                    variant="ghost"
                    className="justify-self-start"
                    onClick={resetFilters}
                >
                    Show all items
                </Button>
            </PopoverContent>
        </Popover>
    )
}

/** Two chips fit beside the views on a wide screen; the rest, and all of them on a narrow one, sit under +N. */
export function FilterChips() {
    const chips = useFilterChips()
    const { resetFilters } = useBoard()
    if (!chips.length) return null
    const shown = chips.slice(0, 2)
    return (
        <div className="flex shrink-0 items-center gap-1.5 border-l border-line pl-2">
            {shown.map(({ key, chip }) => (
                <span key={key} className="flex max-lg:hidden">
                    {chip}
                </span>
            ))}
            <More chips={chips.slice(2)} className="max-lg:hidden" />
            <More chips={chips} className="lg:hidden" />
            <Button size="sm" variant="ghost" className="max-lg:hidden" onClick={resetFilters}>
                Clear
            </Button>
        </div>
    )
}
