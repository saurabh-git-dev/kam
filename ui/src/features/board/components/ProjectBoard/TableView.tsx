import { propertyNames, type Property } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoard"
import { useColumnOlder } from "./CardParts"
import { ColumnRows, pinnedEdge } from "./TableRows"
import { cn } from "@kam/ui"
import { useTablePins } from "../../hooks/useTablePins"

export const tableProperties: Property[] = [
    "state",
    "priority",
    "assignee",
    "dates",
    "labels",
    "module",
    "cycle",
]

const headCell = cn(
    "sticky top-0 z-3 h-row border-b border-line bg-sub px-3 text-sm font-medium whitespace-nowrap text-ink-faint",
)
/** The key's and the title's heads stay in the corner, over everything that scrolls. */
const cornerCell = cn(headCell, "z-4")

export function TableView() {
    const { view, display, data } = useBoard()
    const columnOlder = useColumnOlder()
    const shownColumns = tableProperties.filter((property) => !display.hidden.includes(property))
    const span = 2 + shownColumns.length + view.shownFields.length
    const pins = useTablePins()
    // The board's scroll is the table's, both ways, so the heads stay on top and the key and title on the left.
    return (
        <table
            ref={pins.table}
            data-scrolled={pins.scrolled || undefined}
            style={pins.style}
            className="w-full min-w-190 text-left text-sm [&_tbody_tr:hover]:bg-hover [&_td]:h-row [&_td]:px-3 [&_td]:py-1"
        >
            <thead>
                <tr>
                    <th ref={pins.key} className={cn(cornerCell, "left-0")}>
                        {/* The rows keep a place for their box before the key. */}
                        {data.canEdit && (
                            <span
                                aria-hidden
                                className="mr-1.5 inline-block w-4 pointer-coarse:hidden"
                            />
                        )}
                        Key
                    </th>
                    <th className={cn(cornerCell, "left-(--key)", pinnedEdge)}>Title</th>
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
                    <ColumnRows
                        key={column.id}
                        column={column}
                        properties={shownColumns}
                        span={span}
                    />
                ))}
        </table>
    )
}
