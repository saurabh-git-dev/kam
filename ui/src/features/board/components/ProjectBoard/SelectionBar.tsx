import { Button } from "@kam/ui"
import { Box, CircleDashed, MoreHorizontal, RefreshCw, X } from "@kam/ui/icons"
import { PriorityIcon } from "@kam/ui/workflow"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { Item } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoard"
import { useBulkChange } from "../../hooks/useBulkChange"
import { ActionMenu } from "./ActionMenu"
import { byId, common, DuePicker, named, Picker, priorities, shared } from "./SelectionParts"
import { LabelsMark, PeopleMark, StatusMark } from "./InlineMarks"

export function SelectionBar() {
    const page = useBoard()
    const { data, write, setSelection, selecting } = page
    const bulk = useBulkChange(page)
    if (!selecting || !data.canEdit) return null
    const items = bulk.selected
    const people = page.view.assignable
    const toggles = <T extends { id: string; name: string }>(
        list: T[],
        has: (item: Item, id: string) => boolean,
        run: (id: string) => void,
    ) =>
        list.map((one) => ({
            label: one.name,
            checked: items.length > 0 && items.every((item) => has(item, one.id)),
            run: () => run(one.id),
        }))
    const archived = items.some((item) => item.archivedAt)
    const stateId = shared(items, (item) => item.stateId)
    const priority = shared(items, (item) => item.priority)
    const assignees = shared(items, (item) => item.assigneeIds.join())
        ?.split(",")
        .filter(Boolean)
    const labelIds = shared(items, (item) => item.labelIds.join())
        ?.split(",")
        .filter(Boolean)
    return (
        // Placed in the board's area, so the bar is centred on the board and not on the whole window.
        <div className="relative h-0">
            <div
                role="region"
                aria-label="Selected items"
                className="absolute inset-x-0 bottom-4 z-40 mx-auto flex w-fit max-w-[calc(100vw-2rem)] flex-wrap items-center gap-1 rounded-xl border border-line bg-panel p-1.5 text-sm shadow-lg max-[721px]:bottom-0 max-[721px]:w-full max-[721px]:max-w-none max-[721px]:rounded-b-none max-[721px]:pb-[max(0.5rem,env(safe-area-inset-bottom))]"
            >
                <span role="status" className="px-2 font-medium">
                    {items.length} selected
                    {bulk.hidden.length > 0 && (
                        <span className="font-normal text-ink-faint">
                            {" "}
                            · {bulk.hidden.length} hidden by filters
                        </span>
                    )}
                </span>
                <Picker
                    label="Status"
                    value={common(items, (item) => item.stateId, byId(data.states))}
                    mark={
                        stateId ? (
                            <StatusMark state={data.states.find((state) => state.id === stateId)} />
                        ) : (
                            <>
                                <CircleDashed size={14} aria-hidden className="text-ink-faint" />
                                Mixed
                            </>
                        )
                    }
                    entries={data.states.map((state) => ({
                        label: state.name,
                        checked: items.every((item) => item.stateId === state.id),
                        run: () => bulk.status(state.id),
                    }))}
                />
                <Picker
                    label="Priority"
                    value={common(items, (item) => item.priority, named)}
                    mark={
                        <>
                            <PriorityIcon value={priority ?? ""} plain={!priority} />
                            <span className="truncate">{priority ? named(priority) : "Mixed"}</span>
                        </>
                    }
                    entries={priorities.map((value) => ({
                        label: named(value),
                        checked: items.every((item) => item.priority === value),
                        run: () => bulk.priority(value),
                    }))}
                />
                <Picker
                    label="Assignee"
                    mark={
                        <PeopleMark
                            people={
                                assignees === undefined
                                    ? []
                                    : people.filter((person) => assignees.includes(person.id))
                            }
                            text={assignees === undefined ? "Mixed" : undefined}
                        />
                    }
                    value={common(
                        items,
                        (item) => item.assigneeIds.join(),
                        (ids) => (ids ? ids.split(",").map(byId(people)).join(", ") : "None"),
                    )}
                    entries={toggles(
                        people,
                        (item, id) => item.assigneeIds.includes(id),
                        bulk.assignee,
                    )}
                />
                <Picker
                    label="Labels"
                    mark={
                        labelIds === undefined ? (
                            <LabelsMark names={["Mixed"]} />
                        ) : (
                            <LabelsMark
                                names={data.labels
                                    .filter((label) => labelIds.includes(label.id))
                                    .map((label) => label.name)}
                            />
                        )
                    }
                    value={common(
                        items,
                        (item) => item.labelIds.join(),
                        (ids) => (ids ? ids.split(",").map(byId(data.labels)).join(", ") : "None"),
                    )}
                    entries={toggles(
                        data.labels,
                        (item, id) => item.labelIds.includes(id),
                        bulk.label,
                    )}
                />
                <DuePicker items={items} due={bulk.due} />
                {data.cycles.length > 0 && (
                    <Picker
                        label="Cycle"
                        mark={
                            <>
                                <RefreshCw size={13} aria-hidden />
                                <span className="truncate">
                                    {common(
                                        items,
                                        (item) => item.cycleId ?? "",
                                        (id) => (id ? byId(data.cycles)(id) : "No cycle"),
                                    )}
                                </span>
                            </>
                        }
                        value={common(
                            items,
                            (item) => item.cycleId ?? "",
                            (id) => (id ? byId(data.cycles)(id) : "None"),
                        )}
                        entries={[
                            { label: "No cycle", run: () => bulk.cycle(null) },
                            ...data.cycles.map((one) => ({
                                label: one.name,
                                checked: items.every((item) => item.cycleId === one.id),
                                run: () => bulk.cycle(one.id),
                            })),
                        ]}
                    />
                )}
                {data.modules.length > 0 && (
                    <Picker
                        label="Module"
                        mark={
                            <>
                                <Box size={13} aria-hidden />
                                <span className="truncate">
                                    {common(
                                        items,
                                        (item) => item.moduleId ?? "",
                                        (id) => (id ? byId(data.modules)(id) : "No module"),
                                    )}
                                </span>
                            </>
                        }
                        value={common(
                            items,
                            (item) => item.moduleId ?? "",
                            (id) => (id ? byId(data.modules)(id) : "None"),
                        )}
                        entries={[
                            { label: "No module", run: () => bulk.module(null) },
                            ...data.modules.map((one) => ({
                                label: one.name,
                                checked: items.every((item) => item.moduleId === one.id),
                                run: () => bulk.module(one.id),
                            })),
                        ]}
                    />
                )}
                <ActionMenu
                    title="More"
                    entries={[
                        { label: "Archive", run: () => bulk.archive(true) },
                        ...(archived ? [{ label: "Restore", run: () => bulk.archive(false) }] : []),
                    ]}
                    trigger={
                        <Button variant="ghost" size="icon-sm" aria-label="More actions">
                            <MoreHorizontal size={15} />
                        </Button>
                    }
                />
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Clear selection"
                    onClick={() => setSelection(null)}
                >
                    <X size={15} />
                </Button>
                {bulk.undo && (
                    <span className="flex w-full items-center gap-2 px-2 text-xs text-ink-faint">
                        {bulk.undo.text} changed.
                        <Button
                            variant="link"
                            size="sm"
                            className="h-auto p-0"
                            disabled={write.isPending}
                            onClick={bulk.runUndo}
                        >
                            Undo
                        </Button>
                    </span>
                )}
                <ErrorText error={write.error} />
            </div>
        </div>
    )
}
