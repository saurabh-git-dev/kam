import { Button, Input, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { ArrowDown, ArrowUp, Eye, EyeOff, Plus, Trash2, X } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { IconPicker } from "../../../../shared/components/IconPicker"
import type { State, ViewColumn } from "../../../items/boardDisplay"
import { colors } from "../../../projects/components/Workflow/words"

/** A status as a small chip, with a button beside its name when it can be taken out. */
export function StateChip({
    state,
    remove,
}: {
    state: State
    remove?: { label: string; run: () => void }
}) {
    return (
        <span className="inline-flex h-6 items-center gap-1 rounded-md border border-line bg-(--board) pr-1 pl-1.5 text-xs">
            <WorkflowIcon icon={state.icon} color={state.color} size={12} />
            {state.name}
            {remove && (
                <button
                    type="button"
                    className="rounded-sm p-0.5 text-muted hover:bg-soft hover:text-foreground"
                    aria-label={remove.label}
                    onClick={remove.run}
                >
                    <X size={11} />
                </button>
            )}
        </span>
    )
}

/** The statuses a column can take: those in no column first, then those another column has. */
function AddStatus({
    column,
    states,
    owner,
    take,
}: {
    column: ViewColumn
    states: State[]
    owner: (state: string) => ViewColumn | undefined
    take: (state: string) => void
}) {
    const others = states.filter((s) => !column.states.includes(s.id))
    if (!others.length) return null
    const free = others.filter((s) => !owner(s.id))
    const taken = others.filter((s) => owner(s.id))
    const pick = (state: State) => (
        <button
            key={state.id}
            type="button"
            className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-soft"
            onClick={() => take(state.id)}
        >
            <WorkflowIcon icon={state.icon} color={state.color} size={13} />
            <span className="min-w-0 flex-1 truncate">{state.name}</span>
            {owner(state.id) && (
                <span className="truncate text-xs text-muted">from {owner(state.id)!.name}</span>
            )}
        </button>
    )
    return (
        <Popover>
            <PopoverTrigger
                render={
                    <button
                        type="button"
                        aria-label={"Add a status to " + column.name}
                        className="inline-flex h-6 items-center gap-1 rounded-md border border-dashed border-line px-1.5 text-xs text-muted hover:border-(--link) hover:text-foreground"
                    />
                }
            >
                <Plus size={11} />
                Status
            </PopoverTrigger>
            <PopoverContent align="start" className="grid w-64 gap-1 p-1.5">
                {free.length > 0 && <p className="px-2 pt-1 text-xs text-muted">Not in a column</p>}
                {free.map(pick)}
                {taken.length > 0 && (
                    <p className="px-2 pt-1 text-xs text-muted">Move from another column</p>
                )}
                {taken.map(pick)}
            </PopoverContent>
        </Popover>
    )
}

/** One column in the editor: its place, icon and colour, name, statuses, and whether it shows. */
export function ColumnRow({
    column,
    states,
    owner,
    change,
    take,
    move,
    remove,
    first,
    last,
}: {
    column: ViewColumn
    states: State[]
    /** The column each status is in now. */
    owner: (state: string) => ViewColumn | undefined
    change: (change: Partial<ViewColumn>) => void
    /** Puts a status in this column, out of any other. */
    take: (state: string) => void
    move: (by: number) => void
    remove: () => void
    first: boolean
    last: boolean
}) {
    const members = column.states.flatMap((id) => states.find((s) => s.id === id) ?? [])
    return (
        <li
            aria-label={column.name}
            className="grid grid-cols-[auto_minmax(0,1fr)_auto] gap-x-2 gap-y-1.5 py-2.5"
        >
            <Popover>
                <PopoverTrigger
                    render={
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label={"Icon and colour of " + column.name}
                        />
                    }
                >
                    <WorkflowIcon icon={column.icon} color={column.color} />
                </PopoverTrigger>
                <PopoverContent align="start" className="grid w-80 gap-3">
                    <div className="flex flex-wrap gap-1.5" role="group" aria-label="Colour">
                        {colors.map((value) => (
                            <button
                                type="button"
                                key={value}
                                className="size-6 rounded-full aria-pressed:shadow-[0_0_0_2px_var(--popover),0_0_0_4px_var(--primary)]"
                                style={{ background: value }}
                                aria-label={"Colour " + value}
                                aria-pressed={column.color?.toLowerCase() === value}
                                onClick={() => change({ color: value })}
                            />
                        ))}
                    </div>
                    <IconPicker
                        value={column.icon ?? ""}
                        color={column.color}
                        choose={(icon) => change({ icon })}
                    />
                </PopoverContent>
            </Popover>
            <Input
                aria-label="Column name"
                maxLength={120}
                className={"h-8 font-medium" + (column.hidden ? " text-muted" : "")}
                value={column.name}
                onChange={(e) => change({ name: e.target.value })}
            />
            <span className="flex items-center">
                <Button
                    variant="ghost"
                    size="icon-xs"
                    aria-label="Move up"
                    disabled={first}
                    onClick={() => move(-1)}
                >
                    <ArrowUp size={13} />
                </Button>
                <Button
                    variant="ghost"
                    size="icon-xs"
                    aria-label="Move down"
                    disabled={last}
                    onClick={() => move(1)}
                >
                    <ArrowDown size={13} />
                </Button>
                <Button
                    variant="ghost"
                    size="icon-xs"
                    aria-label={(column.hidden ? "Show " : "Hide ") + column.name}
                    aria-pressed={!column.hidden}
                    title={column.hidden ? "Hidden: shown from Display" : "Shown"}
                    onClick={() => change({ hidden: !column.hidden })}
                >
                    {column.hidden ? <EyeOff size={13} /> : <Eye size={13} />}
                </Button>
                <Button
                    variant="ghost"
                    size="icon-xs"
                    aria-label={"Remove " + column.name}
                    onClick={remove}
                >
                    <Trash2 size={13} />
                </Button>
            </span>
            <div className="col-start-2 col-end-4 flex flex-wrap items-center gap-1">
                {column.hidden && (
                    <span className="mr-1 rounded-sm bg-soft px-1.5 py-0.5 text-[11px] text-muted">
                        Hidden
                    </span>
                )}
                {members.map((state) => (
                    <StateChip
                        key={state.id}
                        state={state}
                        remove={{
                            label: "Take " + state.name + " out of " + column.name,
                            run: () =>
                                change({ states: column.states.filter((id) => id !== state.id) }),
                        }}
                    />
                ))}
                {!members.length && (
                    <span className="text-xs text-muted">No statuses: the column won't show.</span>
                )}
                <AddStatus column={column} states={states} owner={owner} take={take} />
            </div>
        </li>
    )
}
