import { WorkflowIcon } from "@kam/ui/workflow"
import { useState } from "react"
import { SwapMark, type SwapCue } from "../../../../shared/lively/SwapMark"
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
    compact = false,
    cheer = false,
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
    /** The status's icon alone, its name only for the reader. */
    compact?: boolean
    /** The icon turns into the happy mark for a beat when the person moves the item to a completed status. */
    cheer?: boolean
}) {
    const [cue, setCue] = useState<SwapCue>()
    const choose = (id: string) => {
        const chosen = states.find((state) => state.id === id)
        if (cheer && id !== selected?.id && chosen?.stateGroup === "completed")
            setCue({ kind: "item-done", mood: "done" })
        onChoose(id)
    }
    return (
        <ItemPicker
            name="state"
            shortcut={fieldId || label !== "Status" ? undefined : "S"}
            title={compact && selected ? label + ": " + selected.name : label}
            fieldId={fieldId}
            container={container}
            look={look}
            chevron={chevron}
            disabled={disabled}
            busy={busy}
            options={statusOptions(states, selected)}
            onChoose={choose}
        >
            <SwapMark size={16} cue={cue}>
                <WorkflowIcon {...selected} />
            </SwapMark>
            <span className={compact ? "sr-only" : "truncate"}>{selected?.name}</span>
        </ItemPicker>
    )
}
