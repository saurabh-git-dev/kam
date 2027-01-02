import { propertyNames, type Property } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoard"
import { useColumnOlder } from "./CardParts"
import { ColumnRows } from "./TableRows"
import { cn } from "@kam/ui"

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
    "sticky top-0 z-1 h-row border-b border-line bg-sub px-3 text-sm font-medium whitespace-nowrap text-ink-faint",
)

export function TableView() {
    const { view, display, data } = useBoard()
    const columnOlder = useColumnOlder()
    const shownColumns = tableProperties.filter((property) => !display.hidden.includes(property))
    const span = 2 + shownColumns.length + view.shownFields.length
    return (
        <div className="overflow-x-auto">
            <table className="w-full min-w-190 text-left text-sm [&_tbody_tr:hover]:bg-hover [&_td]:h-row [&_td]:px-3 [&_td]:py-1">
                <thead>
                    <tr>
                        <th className={headCell}>
                            {/* The rows keep a place for their box before the key. */}
                            {data.canEdit && (
                                <span
                                    aria-hidden
                                    className="mr-1.5 inline-block w-4 pointer-coarse:hidden"
                                />
                            )}
                            Key
                        </th>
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
                        <ColumnRows
                            key={column.id}
                            column={column}
                            properties={shownColumns}
                            span={span}
                        />
                    ))}
            </table>
        </div>
    )
}
