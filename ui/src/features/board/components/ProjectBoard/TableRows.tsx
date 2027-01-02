import { dayText } from "../../../../shared/lib/dates"
import { useWindowedRows } from "../../../../shared/lib/windowedRows"
import { DueDate } from "../../../items/DueDate"
import { fieldText } from "../../../items/Fields"
import { Priority } from "../../../items/Priority"
import type { Column, Item, Property } from "../../../items/boardDisplay"
import { cardLine } from "../../liveChanges"
import {
    InlineAssignees,
    InlineDates,
    InlineLabels,
    InlinePriority,
    InlineStatus,
    More,
} from "./InlinePickers"
import { useBoard } from "../../hooks/useBoard"
import { ChangeDot } from "./ChangeDot"
import { ColumnDot, UpdateMark, useDrawnToTarget } from "./ColumnUpdates"
import {
    ItemFaces,
    ItemTitle,
    LabelChips,
    OlderButton,
    SelectBox,
    useColumnOlder,
} from "./CardParts"

// A row keeps to one line, with this many labels and a count of the rest.
const labelsInRow = 2

/** What stays in view when the table scrolls sideways: the key and the title, on the page's colour. */
const pinned = "sticky z-1 bg-bg group-hover/card:bg-hover group-data-selected/card:bg-primary-soft"
/** The title's edge casts a soft line over the cells that pass under it, once the table has scrolled sideways. */
export const pinnedEdge =
    "after:pointer-events-none after:absolute after:inset-y-0 after:left-full after:w-2 after:bg-linear-to-r after:from-line after:to-transparent after:opacity-0 after:transition-opacity after:duration-150 in-data-scrolled:after:opacity-100"

function Value({ property, item }: { property: Property; item: Item }) {
    const { states, modules, cycles, labels, canEdit } = useBoard().data
    if (canEdit) {
        const stateGroup = states.find((state) => state.id === item.stateId)?.stateGroup
        if (property === "state") return <InlineStatus item={item} />
        if (property === "priority") return <InlinePriority item={item} named />
        if (property === "assignee") return <InlineAssignees item={item} />
        if (property === "dates") return <InlineDates item={item} stateGroup={stateGroup} />
        if (property === "labels") return <InlineLabels item={item} most={labelsInRow} />
    }
    if (property === "state") return states.find((state) => state.id === item.stateId)?.name
    if (property === "priority")
        return item.priority === "none" ? (
            <span className="text-ink-faint" title="No priority">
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
            <span className="flex items-center gap-1">
                <LabelChips item={item} most={labelsInRow} />
                <More
                    count={
                        labels.filter((label) => item.labelIds.includes(label.id)).length -
                        labelsInRow
                    }
                />
            </span>
        )
    if (property === "module") return modules.find((one) => one.id === item.moduleId)?.name
    if (property === "cycle") return cycles.find((one) => one.id === item.cycleId)?.name
    return null
}

function ItemRow({
    column,
    item,
    row,
    properties,
}: {
    column: Column
    item: Item
    row?: number
    properties: Property[]
}) {
    const { view, moves, live, projectKey, data, selection, moved, itemMenu } = useBoard()
    return (
        <tr
            {...moves.draggable(column, item)}
            data-item-id={item.id}
            data-row={row}
            onContextMenu={itemMenu.openAtPointer(item.id)}
            data-selected={selection?.has(item.id) || undefined}
            className={
                "group/card border-b data-selected:bg-primary-soft " +
                (moves.over === column.id + "/" + item.id ? "border-primary" : "border-line") +
                (live.highlights.has(item.id) ? " relative" : "") +
                (moved.flashing.has(item.id) ? " animate-moved motion-reduce:animate-none" : "") +
                (moved.isHeld(item.id) ? " opacity-80" : "")
            }
        >
            <td className={"left-0 pr-3 whitespace-nowrap text-ink-faint " + pinned}>
                {live.highlights.has(item.id) && <UpdateMark column={column} item={item} />}
                <span className="inline-flex items-center gap-1.5 text-sm">
                    <SelectBox item={item} />
                    {projectKey + "-" + item.number}
                    <ChangeDot item={item} />
                </span>
            </td>
            <td
                className={
                    "left-(--key) max-w-90 truncate pr-3 font-medium max-xl:min-w-56 max-md:max-w-40 max-md:min-w-40 " +
                    pinned +
                    " " +
                    pinnedEdge
                }
            >
                <ItemTitle column={column} item={item} />
                {item.archivedAt && (
                    <span className="text-sm font-normal text-ink-faint">{" Archived"}</span>
                )}
                {live.highlights.has(item.id) && (
                    <span className="block text-sm font-medium text-primary-text">
                        {cardLine(live.highlights.get(item.id)!)}
                    </span>
                )}
            </td>
            {properties.map((property) => (
                <td key={property} className="pr-3 whitespace-nowrap">
                    <Value property={property} item={item} />
                </td>
            ))}
            {view.shownFields.map((field) => (
                <td key={field.id} className="pr-3 whitespace-nowrap">
                    {fieldText(field, data.fieldValues[item.id]?.[field.id], data.people)}
                </td>
            ))}
        </tr>
    )
}

/** One group of the table, drawn in a window when it is long. */
export function ColumnRows({
    column,
    properties,
    span,
}: {
    column: Column
    properties: Property[]
    span: number
}) {
    const { display, moves, moved } = useBoard()
    const columnOlder = useColumnOlder()
    const target = useDrawnToTarget(column)
    const rows = useWindowedRows(column.items.length, {
        keep: [
            target - 1,
            ...column.items.flatMap((item, i) =>
                moved.flashing.has(item.id) || moved.isHeld(item.id) ? [i] : [],
            ),
        ],
    })
    return (
        <tbody {...rows.list}>
            {display.group !== "none" && (
                <tr {...moves.headingTarget(column)}>
                    <th
                        colSpan={span}
                        scope="rowgroup"
                        className={
                            "sticky top-row z-2 h-row border-b border-line bg-sub px-3 font-semibold" +
                            (moves.over === column.id ? " text-primary-text" : "")
                        }
                    >
                        <span className="sticky left-3">
                            {column.name}{" "}
                            <span className="font-medium text-ink-faint tabular-nums">
                                {column.items.length + columnOlder(column)}
                            </span>{" "}
                            <ColumnDot column={column} />
                        </span>
                    </th>
                </tr>
            )}
            {rows.parts.map((part) =>
                "space" in part ? (
                    <tr key={part.key} aria-hidden>
                        {/* oxlint-disable-next-line jsx-a11y/control-has-associated-label -- empty space for rows that are not drawn, hidden from readers */}
                        <td colSpan={span} style={{ height: part.space }} />
                    </tr>
                ) : (
                    <ItemRow
                        key={column.items[part.index].id}
                        column={column}
                        item={column.items[part.index]}
                        row={part.index}
                        properties={properties}
                    />
                ),
            )}
            {column.states && columnOlder(column) > 0 && (
                <tr>
                    <td colSpan={span}>
                        <OlderButton stateIds={column.states.map((s) => s.id)} name={column.name} />
                    </td>
                </tr>
            )}
        </tbody>
    )
}
