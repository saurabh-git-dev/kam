import { Checkbox, DialogBody, cn } from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import type { Ref } from "react"
import type { State } from "../../boardDisplay"
import { rowKey, type Row } from "./rows"

type Props<R extends Row> = {
    /** The list's id; each row's id is this and the item's id. */
    id: string
    rows: R[]
    projectKey: string
    /** The row the keys are on, by its place in rows. */
    active: number
    selected: (row: R) => boolean
    pick: (row: R) => void
    stateOf: (row: R) => State | undefined
    empty: string
    /** Several may be chosen, each with a checkbox. */
    multiple?: boolean
    boxRef?: Ref<HTMLDivElement>
    onPoint?: (at: number) => void
    /** A note after the title. */
    note?: (row: R) => string | undefined
}

/** The id of a row of the list, for aria-activedescendant. */
export const optionId = (list: string, row: Row | undefined) => (row ? list + "-" + row.id : "")

/**
 * The items found in a dialog that picks items: one row each with its status, key and title, in a body that grows to
 * a set height and scrolls. The dialog keeps the keys.
 */
export function ItemOptions<R extends Row>(props: Props<R>) {
    const { id, rows, projectKey, active, selected, stateOf, note } = props
    return (
        <DialogBody className="max-h-90 gap-0 px-3">
            <div
                ref={props.boxRef}
                id={id}
                aria-activedescendant={optionId(id, rows[active]) || undefined}
                role="listbox"
                aria-label="Items"
                aria-multiselectable={props.multiple}
                tabIndex={-1}
                className="grid content-start rounded-md outline-none"
            >
                {rows.map((row, at) => (
                    // oxlint-disable-next-line jsx-a11y/click-events-have-key-events -- the dialog takes the arrows and Enter
                    <div
                        key={row.id}
                        id={optionId(id, row)}
                        role="option"
                        tabIndex={-1}
                        aria-selected={selected(row)}
                        className={cn(
                            "flex h-row min-w-0 cursor-default items-center gap-2.5 rounded-md px-2 text-sm hover:bg-hover",
                            !props.multiple &&
                                selected(row) &&
                                "bg-primary-soft text-primary-text hover:bg-primary-soft",
                            at === active &&
                                "in-focus:bg-hover in-focus:ring-1 in-focus:ring-primary",
                        )}
                        onPointerMove={() => props.onPoint?.(at)}
                        onClick={() => props.pick(row)}
                    >
                        {props.multiple && (
                            <Checkbox
                                checked={selected(row)}
                                tabIndex={-1}
                                aria-hidden
                                className="pointer-events-none"
                            />
                        )}
                        <WorkflowIcon {...stateOf(row)} />
                        <span className="shrink-0 text-xs text-ink-faint tabular-nums">
                            {rowKey(row, projectKey)}
                        </span>
                        <span className="min-w-0 flex-1 truncate" title={row.title}>
                            {row.title}
                        </span>
                        {note?.(row) && (
                            <span className="shrink-0 text-xs text-ink-faint">{note(row)}</span>
                        )}
                    </div>
                ))}
            </div>
            {!rows.length && <p className="px-2 py-3 text-sm text-ink-faint">{props.empty}</p>}
        </DialogBody>
    )
}

/** The rows whose key or title holds the words searched for. */
export function matching<R extends Row>(rows: R[], projectKey: string, search: string) {
    const words = search.trim().toLowerCase()
    return rows.filter(
        (row) =>
            !words || (rowKey(row, projectKey) + " " + row.title).toLowerCase().includes(words),
    )
}
