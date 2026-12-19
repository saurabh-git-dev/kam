import { Button, Input, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { isOverdue } from "../../../../shared/lib/dates"
import type { Item } from "../../../items/boardDisplay"
import { ItemPicker, StatusPicker, labelOption, personOption } from "../../../items/ItemPickers"
import { Chip, Priority } from "../../../items/WorkUI"
import { Tag } from "@kam/ui/icons"
import { useBoard } from "../../hooks/useBoardContext"
import { DueMark, PeopleMark } from "./InlineMarks"

/** A property on a card or a row that opens its picker in place: small, quiet until hovered. */
export const inlineLook =
    "inline-flex h-6 max-w-full min-w-0 items-center gap-0.5 rounded-md px-0.75 text-[11px] font-medium text-muted-foreground hover:bg-muted hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground disabled:hover:bg-transparent"
const labelsLook =
    "inline-flex max-w-full min-w-0 flex-wrap items-center gap-1 rounded-md p-0.5 text-left hover:bg-muted aria-expanded:bg-muted disabled:hover:bg-transparent"
const chipLook =
    "inline-flex h-6 max-w-full min-w-0 items-center gap-1 rounded-md border border-line px-1.5 text-[11px] font-medium text-foreground hover:bg-muted aria-expanded:bg-muted"

const priorities = ["urgent", "high", "medium", "low", "none"]
const priorityName = (value: string) =>
    value === "none" ? "No priority" : value[0].toUpperCase() + value.slice(1)

/** The changes of one item from its card, each one call of the generated client. */
function useItemChange(item: Item) {
    const { write, projectKey, moves } = useBoard()
    const at = { key: projectKey, item: item.id }
    const run = (call: () => Promise<unknown>) => write.mutate(call)
    return {
        status: (stateId: string) => moves.move(item.id, stateId),
        priority: (priority: string) =>
            run(() =>
                itemsApi.bulkEditProperties({
                    key: projectKey,
                    body: { itemIds: [item.id], priority: priority as never },
                }),
            ),
        assignee: (personId: string) =>
            run(() =>
                itemsApi.setItemAssignee({
                    ...at,
                    body: { personId, selected: !item.assigneeIds.includes(personId) },
                }),
            ),
        label: (labelId: string) =>
            run(() =>
                itemsApi.setLabel({
                    ...at,
                    body: { labelId, selected: !item.labelIds.includes(labelId) },
                }),
            ),
        dates: (dates: { startDate?: string; dueDate?: string }) => {
            const { title, priority, startDate, dueDate } = item
            run(() =>
                itemsApi.editItem({
                    ...at,
                    body: { title, priority, startDate, dueDate, ...dates } as never,
                }),
            )
        },
    }
}

/** The item's status, as in the open item. */
export function InlineStatus({ item }: { item: Item }) {
    const { data, write } = useBoard()
    const change = useItemChange(item)
    return (
        <StatusPicker
            states={data.states}
            selected={data.states.find((state) => state.id === item.stateId)}
            onChoose={change.status}
            disabled={!data.canEdit}
            busy={write.isPending}
            look={chipLook}
            chevron={false}
        />
    )
}

/** The item's priority mark; the mark crossed out when it has none. */
export function InlinePriority({ item }: { item: Item }) {
    const { data, write } = useBoard()
    const change = useItemChange(item)
    return (
        <ItemPicker
            name="priority"
            narrow
            title={"Priority: " + priorityName(item.priority)}
            look={inlineLook}
            chevron={false}
            disabled={!data.canEdit}
            busy={write.isPending}
            options={priorities.map((value) => ({
                id: value,
                text: priorityName(value),
                selected: item.priority === value,
                display: <Priority value={value} />,
            }))}
            onChoose={change.priority}
        >
            <Priority value={item.priority} compact />
        </ItemPicker>
    )
}

/** The people the item is assigned to; a person icon when nobody is. */
export function InlineAssignees({ item }: { item: Item }) {
    const { data, write } = useBoard()
    const change = useItemChange(item)
    const assigned = data.people.filter((person) => item.assigneeIds.includes(person.id))
    return (
        <ItemPicker
            name="assignee"
            title={
                assigned.length ? "Assignees: " + assigned.map((p) => p.name).join(", ") : "Assign"
            }
            look={inlineLook}
            multiple
            search="Find people"
            disabled={!data.canEdit}
            busy={write.isPending}
            // Someone who can't take work any more, such as a deleted account, shows only while the item has them.
            options={data.people
                .filter((p) => !p.bot && (p.assignable || item.assigneeIds.includes(p.id)))
                .map((person) => personOption(person, item.assigneeIds.includes(person.id)))}
            onChoose={change.assignee}
        >
            <PeopleMark people={assigned} />
        </ItemPicker>
    )
}

/** The item's labels as chips with a tag icon after them; a click on any of it picks labels. */
export function InlineLabels({ item }: { item: Item }) {
    const { data, write } = useBoard()
    const change = useItemChange(item)
    const chosen = data.labels.filter((label) => item.labelIds.includes(label.id))
    return (
        <ItemPicker
            name="label"
            title={
                chosen.length ? "Labels: " + chosen.map((label) => label.name).join(", ") : "Labels"
            }
            look={labelsLook}
            multiple
            search="Find labels"
            disabled={!data.canEdit}
            busy={write.isPending}
            options={data.labels.map((label) =>
                labelOption(label, item.labelIds.includes(label.id)),
            )}
            onChoose={change.label}
        >
            {chosen.map((label) => (
                <Chip key={label.id} entry={label} />
            ))}
            <Tag size={13} aria-hidden className="mx-0.5 text-muted-foreground" />
        </ItemPicker>
    )
}

/** The item's start and due days, changed in a small popup as in the open item. */
export function InlineDates({ item, stateGroup }: { item: Item; stateGroup?: string }) {
    const { data, write } = useBoard()
    const change = useItemChange(item)
    const late = isOverdue(item.dueDate, stateGroup)
    return (
        <Popover>
            <PopoverTrigger
                disabled={!data.canEdit}
                aria-label={
                    "Dates" +
                    (item.startDate ? ", starts " + item.startDate : "") +
                    (item.dueDate ? ", due " + item.dueDate : "")
                }
                className={inlineLook + (late ? " text-rose-600 dark:text-rose-400" : "")}
            >
                <DueMark start={item.startDate} due={item.dueDate} />
            </PopoverTrigger>
            <PopoverContent align="start" className="grid w-60 gap-2 text-sm">
                <label className="grid gap-1">
                    Start
                    <Input
                        type="date"
                        key={"start" + item.startDate}
                        defaultValue={item.startDate}
                        max={item.dueDate || "2199-12-31"}
                        min="2000-01-01"
                        disabled={write.isPending}
                        onChange={(e) =>
                            e.target.validity.valid && change.dates({ startDate: e.target.value })
                        }
                    />
                </label>
                <label className="grid gap-1">
                    Due
                    <Input
                        type="date"
                        key={"due" + item.dueDate}
                        defaultValue={item.dueDate}
                        min={item.startDate || "2000-01-01"}
                        max="2199-12-31"
                        disabled={write.isPending}
                        onChange={(e) =>
                            e.target.validity.valid && change.dates({ dueDate: e.target.value })
                        }
                    />
                </label>
                {(item.startDate || item.dueDate) && (
                    <Button
                        variant="outline"
                        size="sm"
                        disabled={write.isPending}
                        onClick={() => change.dates({ startDate: "", dueDate: "" })}
                    >
                        Clear dates
                    </Button>
                )}
            </PopoverContent>
        </Popover>
    )
}
