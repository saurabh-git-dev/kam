import { WorkflowIcon } from "@kam/ui/workflow"
import type { State } from "../../boardDisplay"
import { workflowGroups } from "../../boardGroups"
import { ItemPicker } from "./ItemPicker"

const groupAt = (state: State) => workflowGroups.findIndex((one) => one.key === state.stateGroup)

/** The statuses under the heading of their status group, in the groups' order. */
function statusOptions(states: State[], selected?: State) {
    return states
        .toSorted((a, b) => groupAt(a) - groupAt(b))
        .map((state) => ({
            id: state.id,
            text: state.name,
            selected: state.id === selected?.id,
            group: workflowGroups[groupAt(state)]?.name,
            icon: <WorkflowIcon {...state} />,
        }))
}

export function StatusPicker({
    states,
    selected,
    onChoose,
    disabled,
    busy,
    fieldId,
    container,
    look,
    chevron,
    label = "Status",
}: {
    states: State[]
    selected?: State
    onChoose: (id: string) => void
    disabled: boolean
    busy: boolean
    fieldId?: string
    container?: HTMLElement | null
    look?: string
    chevron?: boolean
    label?: string
}) {
    return (
        <ItemPicker
            name="state"
            shortcut={fieldId || label !== "Status" ? undefined : "S"}
            title={label}
            fieldId={fieldId}
            container={container}
            look={look}
            chevron={chevron}
            disabled={disabled}
            busy={busy}
            options={statusOptions(states, selected)}
            onChoose={onChoose}
        >
            <WorkflowIcon {...selected} />
            <span className="truncate">{selected?.name}</span>
        </ItemPicker>
    )
}
