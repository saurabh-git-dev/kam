import { Box, RefreshCw, Tag, UserRound } from "@kam/ui/icons"
import { Faces } from "../../../../shared/components/People"
import type { Label, State } from "../../boardDisplay"
import { Chip, Priority } from "../../WorkUI"
import { ItemPicker, labelOption, personOption } from "../Pickers/ItemPicker"
import { StatusPicker } from "../Pickers/StatusPicker"
import { look, toggled } from "./styles"
import type { Fields } from "./useNewItem"

type Plan = { id: string; name: string }
export type Person = {
    id: string
    name: string
    email: string
    assignable: boolean
    readOnly?: string
}

const priorities = ["urgent", "high", "medium", "low", "none"]

/** The status, priority, people, plans and labels of the new item, each a picker. */
export function Choices({
    item,
    set,
    states,
    backlog,
    labels,
    people,
    modules,
    cycles,
    container,
    busy,
}: {
    item: Fields
    set: (next: Partial<Fields>) => void
    states: State[]
    backlog: State
    labels: Label[]
    people: Person[]
    modules: Plan[]
    cycles: Plan[]
    container: HTMLElement | null
    busy: boolean
}) {
    const shared = { container, disabled: busy, busy, look }
    const assigned = people.filter((one) => item.assigneeIds.includes(one.id))
    const tagged = labels.filter((one) => item.labelIds.includes(one.id))
    const plan = (kind: "module" | "cycle", list: Plan[]) => {
        if (!list.length) return null
        const chosen = list.find((one) => one.id === item[`${kind}Id`])
        const word = kind === "module" ? "Module" : "Cycle"
        return (
            <ItemPicker
                {...shared}
                name={kind}
                title={word}
                search={"Find " + kind}
                options={[
                    { id: "", text: "No " + kind, selected: !chosen },
                    ...list.map((one) => ({
                        id: one.id,
                        text: one.name,
                        selected: one === chosen,
                    })),
                ]}
                onChoose={(id) => set({ [kind + "Id"]: id })}
            >
                {kind === "module" ? <Box size={14} /> : <RefreshCw size={14} />}
                <span className={chosen ? "truncate" : "text-muted"}>{chosen?.name ?? word}</span>
            </ItemPicker>
        )
    }
    return (
        <div className="flex flex-wrap items-center gap-2">
            <StatusPicker
                {...shared}
                states={states}
                selected={states.find((one) => one.id === item.stateId) ?? backlog}
                onChoose={(stateId) => set({ stateId })}
            />
            <ItemPicker
                {...shared}
                name="priority"
                narrow
                title="Priority"
                options={priorities.map((value) => ({
                    id: value,
                    text:
                        value === "none" ? "No priority" : value[0].toUpperCase() + value.slice(1),
                    selected: item.priority === value,
                    display: <Priority value={value} />,
                }))}
                onChoose={(priority) => set({ priority })}
            >
                <Priority value={item.priority} />
            </ItemPicker>
            <ItemPicker
                {...shared}
                name="assignee"
                title="Assignees"
                multiple
                search="Find people"
                hint={assigned.map((one) => one.name || one.email)}
                options={people
                    .filter((one) => one.assignable)
                    .map((one) => personOption(one, item.assigneeIds.includes(one.id)))}
                onChoose={(id) => set({ assigneeIds: toggled(item.assigneeIds, id) })}
            >
                {assigned.length ? <Faces people={assigned} /> : <UserRound size={14} />}
                {assigned.length === 1 && (assigned[0].name || assigned[0].email)}
                {!assigned.length && "Assignees"}
            </ItemPicker>
            {plan("module", modules)}
            {plan("cycle", cycles)}
            {labels.length > 0 && (
                <ItemPicker
                    {...shared}
                    name="label"
                    title="Labels"
                    multiple
                    search="Find labels"
                    options={labels.map((one) => labelOption(one, item.labelIds.includes(one.id)))}
                    onChoose={(id) => set({ labelIds: toggled(item.labelIds, id) })}
                >
                    {tagged.map((one) => (
                        <Chip key={one.id} entry={one} />
                    ))}
                    {!tagged.length && (
                        <>
                            <Tag size={14} />
                            Labels
                        </>
                    )}
                </ItemPicker>
            )}
        </div>
    )
}
