import { Popover, PopoverContent, PopoverTrigger, cn } from "@kam/ui"
import { propertyGrid, propertyParts } from "./styles"
import { CalendarDays, CircleDot, Plus, Tag, UserRound } from "@kam/ui/icons"
import { PriorityIcon } from "@kam/ui/workflow"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Faces } from "../../../../shared/components/People"
import { dayText } from "../../../../shared/lib/dates"
import { sendMove } from "../../BlockedWork"
import { FieldRows } from "../../Fields"
import { useItemPanelEdit } from "../../hooks/useItemPanelEdit"
import { ItemPicker, StatusPicker, labelOption, personOption } from "../../ItemPickers"
import { Chip, Priority } from "../../WorkUI"
import { usePanel } from "./context"
import { Planning } from "./Planning"

// The dates buttons, of the item and of its date fields, are boxes like the other properties.
const dateBoxes = cn(
    "[&_.compact-dates]:flex [&_.compact-dates]:min-h-6.5 [&_.compact-dates]:max-w-full [&_.compact-dates]:items-center [&_.compact-dates]:gap-1.25 [&_.compact-dates]:rounded-[7px] [&_.compact-dates]:border [&_.compact-dates]:border-line [&_.compact-dates]:bg-panel [&_.compact-dates]:px-1.75 [&_.compact-dates]:py-0.5 [&_.compact-dates]:text-[13px] [&_.compact-dates]:font-medium [&_.compact-dates:hover]:bg-soft [&_.compact-dates[aria-expanded=true]]:bg-soft",
)
// The compact view puts the properties in a row, without their names.
const row = cn(
    "flex flex-wrap items-center gap-x-2.5 gap-y-1.25 text-xs **:data-look:px-1! **:data-look:py-0.5! [&_:is([data-look],.compact-dates)]:min-h-6.5 [&_:is([data-look],.compact-dates)]:max-w-full [&_[data-look=multi][name=label]]:order-1 [&>div]:max-w-full [&>span]:hidden",
)

/** Status, priority, assignees, dates, labels, cycle, module and the project's own fields. */
export function Properties({ compact }: { compact: boolean }) {
    const { detail, people, labels, states, canEdit, busy, write, at } = usePanel()
    const { bulk } = useItemPanelEdit()
    const item = detail?.item
    if (!item) return null
    const assigned = people.filter((p) => item.assigneeIds.includes(p.id))
    const assignedNames = assigned.map((p) => p.name || p.email)
    const status = states.find((state) => state.id === item.stateId)
    const chosen = detail.assigned
    return (
        <div
            className={
                (compact ? "" : propertyGrid + " ") +
                propertyParts +
                " [&>span]:min-h-6.75 [&>span]:self-start " +
                dateBoxes +
                (compact ? " " + row : "")
            }
        >
            <span>
                <CircleDot />
                Status
            </span>
            <StatusPicker
                states={states}
                selected={status}
                disabled={!canEdit}
                busy={busy}
                onChoose={(stateId) =>
                    write.mutate({
                        run: () =>
                            sendMove((anyway) =>
                                itemsApi.moveItem({ ...at, body: { stateId, anyway } }),
                            ),
                    })
                }
            />
            <span>
                <PriorityIcon value="" plain />
                Priority
            </span>
            <ItemPicker
                name="priority"
                narrow
                shortcut="P"
                title="Priority"
                disabled={!canEdit}
                busy={busy}
                options={["urgent", "high", "medium", "low", "none"].map((v) => ({
                    id: v,
                    text: v === "none" ? "No priority" : v[0].toUpperCase() + v.slice(1),
                    selected: item.priority === v,
                    display: <Priority value={v} />,
                }))}
                onChoose={(priority) => bulk({ priority })}
            >
                <Priority value={item.priority} />
            </ItemPicker>
            <span>
                <UserRound />
                Assignees
            </span>
            <div className="people-field">
                <ItemPicker
                    name="assignee"
                    hint={assignedNames}
                    shortcut="A"
                    title="Edit assignees"
                    multiple
                    search="Find people"
                    busy={busy}
                    disabled={!canEdit}
                    options={people
                        .filter((p) => p.assignable || item.assigneeIds.includes(p.id))
                        .map((p) => personOption(p, item.assigneeIds.includes(p.id)))}
                    onChoose={(personId) =>
                        write.mutate({
                            run: () =>
                                itemsApi.setItemAssignee({
                                    ...at,
                                    body: {
                                        personId,
                                        selected: !item.assigneeIds.includes(personId),
                                    },
                                }),
                        })
                    }
                >
                    {assignedNames.length ? (
                        <Faces people={assigned} />
                    ) : compact ? (
                        <>
                            <UserRound size={14} />
                            Assignees
                        </>
                    ) : (
                        "Unassigned"
                    )}
                    {canEdit && <Plus size={15} />}
                </ItemPicker>
            </div>
            {compact ? (
                <Popover>
                    <PopoverTrigger
                        className="compact-dates"
                        aria-label="Edit dates"
                        disabled={!canEdit}
                    >
                        <CalendarDays size={14} />
                        {item.startDate ? dayText(item.startDate) : "Start"} →{" "}
                        {item.dueDate ? dayText(item.dueDate) : "Due"}
                    </PopoverTrigger>
                    <PopoverContent
                        className="z-70 grid grid-cols-[auto_1fr] items-center"
                        align="start"
                    >
                        <Dates />
                    </PopoverContent>
                </Popover>
            ) : (
                <Dates />
            )}
            <span>
                <Tag />
                Labels
            </span>
            <ItemPicker
                title="Edit labels"
                shortcut="L"
                name="label"
                multiple
                search="Find labels"
                busy={busy}
                disabled={!canEdit}
                options={labels.map((l) => labelOption(l, chosen.includes(l.id)))}
                onChoose={(labelId) =>
                    write.mutate({
                        run: () =>
                            itemsApi.setLabel({
                                ...at,
                                body: { labelId, selected: !chosen.includes(labelId) },
                            }),
                    })
                }
            >
                {labels
                    .filter((l) => chosen.includes(l.id))
                    .map((l) => (
                        <Chip key={l.id} entry={l} />
                    ))}
                {!chosen.length && (canEdit ? "Add labels" : "None")}
                {canEdit && <Plus size={15} />}
            </ItemPicker>
            <Planning compact={compact} />
            <PanelFields compact={compact} />
        </div>
    )
}

/** The start and due dates. The due date moves like a bulk change, so the board's rules for it apply. */
function Dates() {
    const { detail, busy } = usePanel()
    const { update, bulk } = useItemPanelEdit()
    const item = detail?.item
    if (!item) return null
    return (
        <>
            {" "}
            <span>
                <CalendarDays size={14} className="mr-1 inline" />
                Start date
            </span>
            <input
                aria-label="Start date"
                type="date"
                name="startDate"
                key={"start" + item.startDate}
                min="2000-01-01"
                max={item.dueDate || "2199-12-31"}
                disabled={busy}
                defaultValue={item.startDate}
                onChange={(e) => {
                    if (e.target.validity.valid) update({ startDate: e.target.value })
                }}
            />
            <span>
                <CalendarDays size={14} className="mr-1 inline" />
                Due date
            </span>
            <input
                aria-label="Due date"
                type="date"
                name="dueDate"
                key={"due" + item.dueDate}
                min={item.startDate || "2000-01-01"}
                max="2199-12-31"
                disabled={busy}
                defaultValue={item.dueDate}
                onChange={(e) => {
                    if (e.target.validity.valid) bulk({ dueDate: e.target.value })
                }}
            />
        </>
    )
}

function PanelFields({ compact }: { compact: boolean }) {
    const { fields, fieldValues, people, busy, canEdit, write, at } = usePanel()
    return (
        <FieldRows
            fields={fields}
            values={fieldValues}
            people={people}
            compact={compact}
            busy={busy}
            canEdit={canEdit}
            save={(field, value) =>
                write.mutate({
                    run: () => itemsApi.setItemField({ ...at, field, body: { value } }),
                })
            }
        />
    )
}
