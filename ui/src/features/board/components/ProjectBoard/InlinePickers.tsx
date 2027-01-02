import {
    Button,
    DateField,
    Popover,
    PopoverContent,
    PopoverTrigger,
    Tooltip,
    TooltipContent,
    TooltipTrigger,
    cn,
} from "@kam/ui"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { dayText, isOverdue } from "../../../../shared/lib/dates"
import type { Item } from "../../../items/boardDisplay"
import {
    ItemPicker,
    StatusPicker,
    labelOption,
    personOption,
    useMeFirst,
} from "../../../items/ItemPickers"
import { Priority, priorityName, priorityOption } from "../../../items/Priority"
import { Tag } from "@kam/ui/icons"
import { useBoard } from "../../hooks/useBoard"
import { DueMark, PeopleMark } from "./InlineMarks"
import { LabelPill } from "./CardParts"

/** A touch screen reaches a card's small pickers through a larger area around them, so the card keeps its look. */
const touchArea =
    " relative pointer-coarse:after:absolute pointer-coarse:after:-inset-x-2 pointer-coarse:after:-inset-y-2"
export const inlineLook =
    "inline-flex h-5.5 max-w-full min-w-0 shrink-0 items-center gap-1 rounded-md px-0.5 text-sm whitespace-nowrap text-ink-faint hover:bg-hover hover:text-ink aria-expanded:bg-hover aria-expanded:text-ink disabled:hover:bg-transparent [&_svg]:size-3.5" +
    touchArea
/** A picker with no value shows only on the row's hover or focus, so an empty row shows nothing (R19, R30). A card
 * shows its empty values as faint icons instead, so they can be set straight from it. */
export const quietLook =
    " opacity-0 group-hover/card:opacity-100 group-focus-within/card:opacity-100 aria-expanded:opacity-100 pointer-coarse:opacity-100"
const chipLook =
    "inline-flex h-5.5 max-w-full min-w-0 items-center gap-1 rounded-md px-0.5 text-sm text-ink-soft hover:bg-hover hover:text-ink aria-expanded:bg-hover [&_svg]:size-3.5" +
    touchArea

const priorities = ["urgent", "high", "medium", "low", "none"]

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

/** `compact` shows the status's icon alone, as the top of a card does. */
export function InlineStatus({ item, compact = false }: { item: Item; compact?: boolean }) {
    const { data, write } = useBoard()
    const change = useItemChange(item)
    return (
        <StatusPicker
            states={data.states}
            selected={data.states.find((state) => state.id === item.stateId)}
            onChoose={change.status}
            disabled={!data.canEdit}
            busy={write.isPending}
            look={compact ? inlineLook : chipLook}
            chevron={false}
            cheer
            compact={compact}
        />
    )
}

/** `named` adds the priority's name, as a cell of the table does. */
export function InlinePriority({ item, named = false }: { item: Item; named?: boolean }) {
    const { data, write } = useBoard()
    const change = useItemChange(item)
    return (
        <ItemPicker
            name="priority"
            title={"Priority: " + priorityName(item.priority)}
            hint={[
                item.priority === "none"
                    ? "Set priority"
                    : "Priority: " + priorityName(item.priority),
            ]}
            look={inlineLook}
            chevron={false}
            disabled={!data.canEdit}
            busy={write.isPending}
            options={priorities.map((value) => priorityOption(value, item.priority === value))}
            onChoose={change.priority}
        >
            <Priority value={item.priority} compact={!named} />
        </ItemPicker>
    )
}

/** `quiet`: with nobody assigned, it shows only on hover, as in a row of the list. */
export function InlineAssignees({ item, quiet = true }: { item: Item; quiet?: boolean }) {
    const { data, write } = useBoard()
    const change = useItemChange(item)
    const assigned = data.people.filter((person) => item.assigneeIds.includes(person.id))
    const people = useMeFirst(data.people)
    return (
        <ItemPicker
            name="assignee"
            title={
                assigned.length ? "Assignees: " + assigned.map((p) => p.name).join(", ") : "Assign"
            }
            hint={assigned.length ? assigned.map((person) => person.name) : ["Assign"]}
            look={inlineLook + (assigned.length || !quiet ? "" : quietLook)}
            multiple
            search
            disabled={!data.canEdit}
            busy={write.isPending}
            // Someone who can't take work any more, such as a deleted account, shows only while the item has them.
            options={people
                .filter((p) => !p.bot && (p.assignable || item.assigneeIds.includes(p.id)))
                .map((person) => personOption(person, item.assigneeIds.includes(person.id)))}
            onChoose={change.assignee}
        >
            <PeopleMark people={assigned} />
        </ItemPicker>
    )
}

/**
 * Each label is its own pill, and a click on any of them opens the label picker, as on the card's other values. With
 * no label only the tag icon is there, on the card's hover. A row shows `most` of them on its one line, and how many
 * more. The pills' names are in the picker's own tooltip.
 */
export function InlineLabels({
    item,
    most,
    quiet = true,
}: {
    item: Item
    most?: number
    quiet?: boolean
}) {
    const { data, write } = useBoard()
    const change = useItemChange(item)
    const chosen = data.labels.filter((label) => item.labelIds.includes(label.id))
    const shown = chosen.slice(0, most)
    const tag = <Tag size={14} aria-hidden />
    return (
        <ItemPicker
            name="label"
            title="Labels"
            hint={chosen.length ? chosen.map((label) => label.name) : ["Add labels"]}
            look={
                chosen.length
                    ? cn(
                          "inline-flex max-w-full min-w-0 items-center gap-1 rounded-md text-left focus-ring hover:*:brightness-95 dark:hover:*:brightness-110",
                          touchArea,
                          most === undefined && "flex-wrap",
                      )
                    : inlineLook + (quiet ? quietLook : "")
            }
            multiple
            search
            disabled={!data.canEdit}
            busy={write.isPending}
            options={data.labels.map((label) =>
                labelOption(label, item.labelIds.includes(label.id)),
            )}
            onChoose={change.label}
        >
            {chosen.length ? (
                <>
                    {shown.map((label) => (
                        <LabelPill key={label.id} label={label} plain />
                    ))}
                    <More count={chosen.length - shown.length} />
                </>
            ) : (
                tag
            )}
        </ItemPicker>
    )
}

/** How many labels a row leaves out. */
export function More({ count }: { count: number }) {
    if (count <= 0) return null
    return <span className="text-sm text-ink-faint tabular-nums">+{count}</span>
}

export function InlineDates({
    item,
    stateGroup,
    quiet = true,
}: {
    item: Item
    stateGroup?: string
    quiet?: boolean
}) {
    const { data, write } = useBoard()
    const change = useItemChange(item)
    const late = isOverdue(item.dueDate, stateGroup)
    const empty = !item.startDate && !item.dueDate
    const trigger = (
        <PopoverTrigger
            disabled={!data.canEdit}
            aria-label={
                "Dates" +
                (item.startDate ? ", starts " + item.startDate : "") +
                (item.dueDate ? ", due " + item.dueDate : "")
            }
            className={cn(inlineLook, late && "text-bad", empty && quiet && quietLook)}
        />
    )
    return (
        <Popover>
            {/* Set dates show on the chip itself; the empty icon says what it does. */}
            <Tooltip delay={180} disabled={!empty}>
                <TooltipTrigger render={trigger}>
                    <DueMark start={item.startDate} due={item.dueDate} />
                </TooltipTrigger>
                <TooltipContent>Set dates</TooltipContent>
            </Tooltip>
            <PopoverContent align="start" className="grid w-60 gap-2 text-sm">
                <span className="text-ink-faint">Start</span>
                <DateField
                    label="Start date"
                    value={item.startDate}
                    text={item.startDate && dayText(item.startDate)}
                    min="2000-01-01"
                    max={item.dueDate || "2199-12-31"}
                    disabled={write.isPending}
                    onValueChange={(startDate) => change.dates({ startDate })}
                />
                <span className="text-ink-faint">Due</span>
                <DateField
                    label="Due date"
                    value={item.dueDate}
                    text={item.dueDate && dayText(item.dueDate)}
                    min={item.startDate || "2000-01-01"}
                    max="2199-12-31"
                    disabled={write.isPending}
                    onValueChange={(dueDate) => change.dates({ dueDate })}
                />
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
