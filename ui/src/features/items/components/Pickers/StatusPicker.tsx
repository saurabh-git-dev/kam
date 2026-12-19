import { WorkflowIcon } from "@kam/ui/workflow"
import type { State } from "../../boardDisplay"
import { ItemPicker } from "./ItemPicker"

/** The status of an item, with S as its key when it is not a form field. */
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
}) {
    return (
        <ItemPicker
            name="state"
            shortcut={fieldId ? undefined : "S"}
            title="Status"
            fieldId={fieldId}
            container={container}
            look={look}
            chevron={chevron}
            disabled={disabled}
            busy={busy}
            options={states.map((state) => ({
                id: state.id,
                text: state.name,
                selected: state.id === selected?.id,
                display: (
                    <>
                        <WorkflowIcon {...state} />
                        {state.name}
                    </>
                ),
            }))}
            onChoose={onChoose}
        >
            <WorkflowIcon {...selected} />
            <span className="truncate">{selected?.name}</span>
        </ItemPicker>
    )
}
