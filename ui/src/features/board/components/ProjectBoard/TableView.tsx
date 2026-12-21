import { dayText } from "../../../../shared/lib/dates"
import { DueDate } from "../../../items/DueDate"
import { fieldText } from "../../../items/Fields"
import { CopyKey, Priority } from "../../../items/WorkUI"
import { propertyNames, type Item, type Property } from "../../../items/boardDisplay"
import { cardLine } from "../../liveChanges"
import { Shimmer } from "../../Shimmer"
import {
    InlineAssignees,
    InlineDates,
    InlineLabels,
    InlinePriority,
    InlineStatus,
} from "./InlinePickers"
import { useBoard } from "../../hooks/useBoardContext"
import { ChangeDot } from "./ChangeDot"
import {
    ItemFaces,
    ItemTitle,
    LabelChips,
    OlderButton,
    SelectBox,
    useColumnOlder,
} from "./CardParts"
import { cn } from "@kam/ui"

/** The properties the table has a column for, in their order. */
export const tableProperties: Property[] = [
    "state",
    "priority",
    "assignee",
    "dates",
    "labels",
    "module",
    "cycle",
]

/** What one cell of the table shows of an item. */
function Value({ property, item }: { property: Property; item: Item }) {
    const { states, modules, cycles, canEdit } = useBoard().data
    // Someone who may change the item changes these in place.
    if (canEdit) {
        const stateGroup = states.find((state) => state.id === item.stateId)?.stateGroup
        if (property === "state") return <InlineStatus item={item} />
        if (property === "priority") return <InlinePriority item={item} />
        if (property === "assignee") return <InlineAssignees item={item} />
        if (property === "dates") return <InlineDates item={item} stateGroup={stateGroup} />
        if (property === "labels") return <InlineLabels item={item} />
    }
    if (property === "state") return states.find((state) => state.id === item.stateId)?.name
    if (property === "priority")
        return item.priority === "none" ? (
            <span className="text-muted" title="No priority">
                –
            </span>
        ) : (
            <Priority value={item.priority} />
        )
    if (property === "assignee") return <ItemFaces item={item} />
    if (property === "dates")
        return (
            <>
                {item.startDate && <span>Starts {dayText(item.startDate)}</span>}
                {item.startDate && item.dueDate && " · "}
                <DueDate
                    dueDate={item.dueDate}
                    stateGroup={states.find((state) => state.id === item.stateId)?.stateGroup}
                />
            </>
        )
    if (property === "labels")
        return (
            <span className="flex flex-wrap gap-1">
                <LabelChips item={item} />
            </span>
        )
    if (property === "module") return modules.find((one) => one.id === item.moduleId)?.name
    if (property === "cycle") return cycles.find((one) => one.id === item.cycleId)?.name
    return null
}

// A heading stays at the top while the table scrolls.
const headCell = cn("sticky top-0 z-1 h-11 bg-(--board) px-3 py-2.5 font-semibold")

/** The table layout: a row per item, a column per shown property, grouped in row groups. */
export function TableView() {
    const { view, display, moves, live, projectKey, data, selection } = useBoard()
    const columnOlder = useColumnOlder()
    const shownColumns = tableProperties.filter((property) => !display.hidden.includes(property))
    const span = 2 + shownColumns.length + view.shownFields.length
    return (
        <div className="overflow-x-auto">
            <table className="w-full min-w-212.5 text-left text-xs [&_tbody_tr:hover]:bg-muted [&_td]:px-3 [&_td]:py-2.5">
                <thead>
                    <tr>
                        <th className={headCell}>Work item</th>
                        <th className={headCell}>Title</th>
                        {shownColumns.map((property) => (
                            <th key={property} className={headCell}>
                                {propertyNames[property]}
                            </th>
                        ))}
                        {view.shownFields.map((field) => (
                            <th key={field.id} className={headCell}>
                                {field.name}
                            </th>
                        ))}
                    </tr>
                </thead>
                {view.columns
                    .filter((column) => column.items.length || columnOlder(column))
                    .map((column) => (
                        <tbody key={column.id}>
                            {display.group !== "none" && (
                                <tr {...moves.headingTarget(column)}>
                                    <th
                                        colSpan={span}
                                        scope="rowgroup"
                                        className={
                                            "sticky top-0 z-1 h-11 bg-(--board) px-3 pt-4 pb-2.5 font-medium" +
                                            (moves.over === column.id ? " text-accent" : "")
                                        }
                                    >
                                        {column.name}{" "}
                                        <span className="text-muted">
                                            {column.items.length + columnOlder(column)}
                                        </span>
                                    </th>
                                </tr>
                            )}
                            {column.items.map((item) => (
                                <tr
                                    key={item.id}
                                    {...moves.draggable(column, item)}
                                    data-selected={selection?.has(item.id) || undefined}
                                    className={
                                        "group/card border-t data-selected:bg-primary/6 " +
                                        (moves.over === column.id + "/" + item.id
                                            ? "border-accent"
                                            : "border-line") +
                                        (live.highlights.has(item.id) ? " relative" : "")
                                    }
                                >
                                    <td className="pr-3 whitespace-nowrap">
                                        {live.highlights.has(item.id) && <Shimmer />}
                                        <SelectBox item={item} />{" "}
                                        <CopyKey itemKey={projectKey + "-" + item.number} />{" "}
                                        <ChangeDot item={item} />
                                    </td>
                                    <td className="pr-3 max-xl:min-w-56">
                                        <ItemTitle column={column} item={item} />
                                        {item.archivedAt && (
                                            <span className="text-xs text-muted">
                                                {" Archived"}
                                            </span>
                                        )}
                                        {live.highlights.has(item.id) && (
                                            <span className="block text-xs font-medium text-accent">
                                                {cardLine(live.highlights.get(item.id)!)}
                                            </span>
                                        )}
                                    </td>
                                    {shownColumns.map((property) => (
                                        <td
                                            key={property}
                                            className={
                                                "pr-3" +
                                                (property === "labels" ? " max-xl:min-w-44" : "") +
                                                (property === "priority"
                                                    ? " whitespace-nowrap"
                                                    : "")
                                            }
                                        >
                                            <Value property={property} item={item} />
                                        </td>
                                    ))}
                                    {view.shownFields.map((field) => (
                                        <td key={field.id} className="pr-3">
                                            {fieldText(
                                                field,
                                                data.fieldValues[item.id]?.[field.id],
                                                data.people,
                                            )}
                                        </td>
                                    ))}
                                </tr>
                            ))}
                            {column.states && columnOlder(column) > 0 && (
                                <tr>
                                    <td colSpan={span}>
                                        <OlderButton
                                            stateIds={column.states.map((s) => s.id)}
                                            name={column.name}
                                        />
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    ))}
            </table>
        </div>
    )
}
