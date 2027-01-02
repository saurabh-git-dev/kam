import { LabelChip, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { CalendarDays, CircleDot, Flag, SlidersHorizontal, Tag, UserRound } from "@kam/ui/icons"
import { Fragment } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { Faces } from "../../../../shared/components/People"
import { dayText, isOverdue } from "../../../../shared/lib/dates"
import { sendMove } from "../../BlockedQuestion"
import { FieldInput } from "../../FieldInput"
import { useItemPanelEdit } from "../../hooks/useItemPanelEdit"
import { ItemPicker, StatusPicker, labelOption, personOption, useMeFirst } from "../../ItemPickers"
import { Priority, priorityOption } from "../../Priority"
import { usePanel } from "./context"
import { Planning } from "./Planning"
import { none, Property, valueLook } from "./PropertyRow"
import { ParentValue } from "./Relations"

export function Properties() {
    const { detail, people, labels, states, canEdit, busy, write, at } = usePanel()
    const { bulk } = useItemPanelEdit()
    const pickable = useMeFirst(people)
    const item = detail
    if (!item) return null
    const assigned = people.filter((p) => item.assigneeIds.includes(p.id))
    const status = states.find((state) => state.id === item.stateId)
    const chosen = detail.assigned
    const late = isOverdue(item.dueDate, status?.stateGroup)
    return (
        <div className="grid gap-0.5 p-3" role="group" aria-label="Properties">
            <Property icon={<CircleDot />} name="Status">
                <StatusPicker
                    states={states}
                    selected={status}
                    disabled={!canEdit}
                    busy={busy}
                    look={valueLook}
                    chevron={false}
                    onChoose={(stateId) =>
                        write.mutate({
                            run: () =>
                                sendMove((anyway) =>
                                    itemsApi.moveItem({ ...at, body: { stateId, anyway } }),
                                ),
                        })
                    }
                />
            </Property>
            <Property icon={<Flag />} name="Priority">
                <ItemPicker
                    name="priority"
                    shortcut="P"
                    title="Priority"
                    disabled={!canEdit}
                    busy={busy}
                    look={valueLook}
                    chevron={false}
                    options={["urgent", "high", "medium", "low", "none"].map((v) =>
                        priorityOption(v, item.priority === v),
                    )}
                    onChoose={(priority) => bulk({ priority })}
                >
                    {item.priority && item.priority !== "none" ? (
                        <Priority value={item.priority} />
                    ) : (
                        <span className="text-ink-faint">No priority</span>
                    )}
                </ItemPicker>
            </Property>
            <Property icon={<UserRound />} name="Assignees">
                <ItemPicker
                    name="assignee"
                    hint={assigned.map((p) => p.name)}
                    shortcut="A"
                    title="Edit assignees"
                    multiple
                    search
                    busy={busy}
                    disabled={!canEdit}
                    look={valueLook}
                    options={pickable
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
                    {assigned.length
                        ? assigned.map((p) => (
                              <span key={p.id} className="inline-flex items-center gap-1">
                                  <Faces people={[p]} />
                                  {p.name.split(" ")[0]}
                              </span>
                          ))
                        : none}
                </ItemPicker>
            </Property>
            <Property icon={<Tag />} name="Labels">
                <ItemPicker
                    title="Edit labels"
                    shortcut="L"
                    name="label"
                    multiple
                    search
                    busy={busy}
                    disabled={!canEdit}
                    look={valueLook}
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
                    {chosen.length
                        ? labels
                              .filter((l) => chosen.includes(l.id))
                              .map((l) => <LabelChip key={l.id} label={l} />)
                        : none}
                </ItemPicker>
            </Property>
            <Property icon={<CalendarDays />} name="Dates">
                <Popover>
                    <PopoverTrigger
                        className={valueLook}
                        aria-label="Edit dates"
                        disabled={!canEdit}
                    >
                        {item.startDate || item.dueDate ? (
                            <span className={late ? "font-medium text-bad" : undefined}>
                                {item.startDate ? dayText(item.startDate) : "No start"} →{" "}
                                {item.dueDate ? dayText(item.dueDate) : "No due date"}
                                {late && " · Overdue"}
                            </span>
                        ) : (
                            none
                        )}
                    </PopoverTrigger>
                    <PopoverContent
                        className="z-70 grid grid-cols-2 items-center gap-2"
                        align="start"
                    >
                        <Dates />
                    </PopoverContent>
                </Popover>
            </Property>
            <Planning />
            <ParentValue />
            <PanelFields />
        </div>
    )
}

/** The due date moves like a bulk change, so the board's rules for it apply. */
function Dates() {
    const { detail, busy } = usePanel()
    const { update, bulk } = useItemPanelEdit()
    const item = detail
    if (!item) return null
    return (
        <>
            <span className="text-sm text-ink-faint">Start date</span>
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
            <span className="text-sm text-ink-faint">Due date</span>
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

function PanelFields() {
    const { fields, fieldValues, people, busy, canEdit, write, at } = usePanel()
    return fields
        .filter((field) => !field.archived)
        .filter((field) => canEdit || fieldValues[field.id]?.length)
        .map((field) => (
            <Fragment key={field.id}>
                <Property icon={<SlidersHorizontal />} name={field.name}>
                    <FieldInput
                        field={field}
                        value={fieldValues[field.id] ?? []}
                        people={people}
                        busy={busy}
                        canEdit={canEdit}
                        save={(value) =>
                            write.mutate({
                                run: () =>
                                    itemsApi.setItemField({
                                        ...at,
                                        field: field.id,
                                        body: { value },
                                    }),
                            })
                        }
                    />
                </Property>
            </Fragment>
        ))
}
