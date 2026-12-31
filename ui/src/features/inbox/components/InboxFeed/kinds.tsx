import type { ComponentType } from "react"
import { ItemRow } from "./ItemRow"
import { PlainRow, type RowProps } from "./PlainRow"
import { ReminderRow } from "./ReminderRow"

/** How the inbox shows each kind of entry. A kind not listed shows as a plain row. */
const rows: Record<string, ComponentType<RowProps>> = {
    item: ItemRow,
    reminder: ReminderRow,
}

export function EntryRow(props: RowProps) {
    const Row = rows[props.group[0].kind] ?? PlainRow
    return <Row {...props} />
}
