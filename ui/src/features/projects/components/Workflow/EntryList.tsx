import { WorkflowIcon } from "@kam/ui/workflow"
import { workflowGroups } from "../../../items/boardDisplay"
import { RowActions } from "./RowActions"
import { itemCount, RowName } from "./RowName"
import { row } from "./styles"
import type { Entry, Kind } from "./words"
import { productName } from "../../../../shared/lib/product"

const groupName = (key?: string) => workflowGroups.find((group) => group.key === key)?.name

/** The statuses or labels of a project, in their order, with what an admin can do to each. */
export function EntryList({
    kind,
    rows,
    backlogs,
    used,
    canManage,
    busy,
    move,
    edit,
    remove,
}: {
    kind: Kind
    rows: Entry[]
    /** How many statuses are in the Backlog group: the last one stays. */
    backlogs: number
    used: (id: string) => number
    canManage: boolean
    busy: boolean
    move: (from: number, to: number) => void
    edit: (entry: Entry) => void
    remove: (entry: Entry) => void
}) {
    function keep(entry: Entry) {
        if (kind === "labels" && entry.defaultKey === "triage")
            return `${productName} needs this label`
        if (entry.stateGroup === "backlog" && backlogs === 1)
            return "A project needs at least one Backlog status"
    }
    return (
        <ul>
            {rows.map((entry, i) => (
                <li key={entry.id} className={row}>
                    <WorkflowIcon icon={entry.icon} color={entry.color} />
                    <RowName
                        name={entry.name}
                        about={[groupName(entry.stateGroup), itemCount(used(entry.id))]
                            .filter(Boolean)
                            .join(" · ")}
                    />
                    {canManage && (
                        <RowActions
                            name={entry.name}
                            actions={[
                                { kind: "up", disabled: !i || busy, run: () => move(i, i - 1) },
                                {
                                    kind: "down",
                                    disabled: i === rows.length - 1 || busy,
                                    run: () => move(i, i + 1),
                                },
                                { kind: "edit", disabled: busy, run: () => edit(entry) },
                                {
                                    kind: "delete",
                                    disabled: busy,
                                    why: keep(entry),
                                    run: () => remove(entry),
                                },
                            ]}
                        />
                    )}
                </li>
            ))}
        </ul>
    )
}
