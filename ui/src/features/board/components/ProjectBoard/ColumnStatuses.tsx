import { Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { Plus, X } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import type { State, ViewColumn } from "../../../items/boardDisplay"

/** A status as a small chip, with a button beside its name when it can be taken out. */
export function StateChip({
    state,
    remove,
}: {
    state: State
    remove?: { label: string; run: () => void }
}) {
    return (
        <span className="inline-flex h-7 items-center gap-1.5 rounded-md border border-line bg-(--board) pr-1 pl-2 text-xs">
            <WorkflowIcon icon={state.icon} color={state.color} size={13} />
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
export function AddStatus({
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
                        className="inline-flex h-7 items-center gap-1 rounded-md border border-dashed border-line px-2 text-xs text-muted hover:border-(--link) hover:text-foreground"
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

/** One choice of the default, pressed when it is the one. */
const option = (key: string, label: string, on: boolean, run: () => void, state?: State) => (
    <button
        key={key}
        type="button"
        aria-pressed={on}
        onClick={run}
        className={
            "inline-flex h-7 items-center gap-1.5 rounded-md border px-2 text-xs " +
            (on
                ? "border-(--link) bg-primary/10 font-medium text-foreground"
                : "border-line text-muted hover:text-foreground")
        }
    >
        {state && <WorkflowIcon icon={state.icon} color={state.color} size={13} />}
        {label}
    </button>
)

/** What a card dropped in from another column becomes: one status of the column, or asked each time. */
export function DefaultStatus({
    members,
    value,
    choose,
}: {
    members: State[]
    value?: string
    choose: (value: string | undefined) => void
}) {
    return (
        <div className="flex flex-wrap gap-1.5" role="group" aria-label="Default status">
            {option("ask", "Ask each time", !value, () => choose(undefined))}
            {members.map((state) =>
                option(state.id, state.name, value === state.id, () => choose(state.id), state),
            )}
        </div>
    )
}
