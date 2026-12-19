import { Button, Input, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { ArrowDown, ArrowUp, ChevronDown, Eye, EyeOff, Trash2 } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import type { ReactNode } from "react"
import { IconPicker } from "../../../../shared/components/IconPicker"
import type { State, ViewColumn } from "../../../items/boardDisplay"
import { colors } from "../../../projects/components/Workflow/words"
import { AddStatus, DefaultStatus, StateChip } from "./ColumnStatuses"

/** The column's icon on a tile of its colour, which opens the icon and colour picker. */
function Look({
    column,
    change,
}: {
    column: ViewColumn
    change: (change: Partial<ViewColumn>) => void
}) {
    return (
        <Popover>
            <PopoverTrigger
                render={
                    <button
                        type="button"
                        aria-label={"Icon and colour of " + column.name}
                        className="grid size-8 shrink-0 place-items-center rounded-lg border border-line hover:border-(--link)"
                        style={{ background: (column.color ?? "#64748b") + "1f" }}
                    />
                }
            >
                <WorkflowIcon icon={column.icon} color={column.color} size={16} />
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
    )
}

/** A small icon button of a column's row. */
const tool = (label: string, icon: ReactNode, run: () => void, off = false) => (
    <Button variant="ghost" size="icon-xs" aria-label={label} disabled={off} onClick={run}>
        {icon}
    </Button>
)

/** One labelled part of an open column. */
const Part = ({ label, hint, children }: { label: string; hint?: string; children: ReactNode }) => (
    <section className="grid gap-1.5">
        <h4 className="text-xs font-medium text-muted">{label}</h4>
        {children}
        {hint && <p className="text-xs text-muted">{hint}</p>}
    </section>
)

/** One column in the editor: a row that opens to its name, look, statuses and default. One opens at a time. */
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
    open,
    toggle,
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
    open: boolean
    toggle: () => void
}) {
    const members = column.states.flatMap((id) => states.find((s) => s.id === id) ?? [])
    const preset = members.find((state) => state.id === column.defaultState)
    return (
        <li
            aria-label={column.name}
            className={
                "rounded-xl border transition-colors " +
                (open ? "border-(--link)/50 bg-soft/40" : "border-line")
            }
        >
            <div className="flex items-center gap-2 p-2">
                <Look column={column} change={change} />
                <button
                    type="button"
                    aria-expanded={open}
                    aria-label={(open ? "Close " : "Open ") + column.name}
                    onClick={toggle}
                    className="flex min-w-0 flex-1 items-center gap-2 rounded-md p-1 text-left hover:bg-soft"
                >
                    <span className="min-w-0 flex-1">
                        <span
                            className={
                                "block truncate text-sm font-medium" +
                                (column.hidden ? " text-muted" : "")
                            }
                        >
                            {column.name || "Untitled"}
                        </span>
                        <span className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted">
                            {members.length ? (
                                members.map((state) => (
                                    <span key={state.id} className="inline-flex items-center gap-1">
                                        <WorkflowIcon
                                            icon={state.icon}
                                            color={state.color}
                                            size={11}
                                        />
                                        {state.name}
                                    </span>
                                ))
                            ) : (
                                <span>No statuses</span>
                            )}
                            {preset && <span>· drops become {preset.name}</span>}
                            {column.hidden && <span>· hidden</span>}
                        </span>
                    </span>
                    <ChevronDown
                        size={15}
                        className={
                            "shrink-0 text-muted transition-transform" + (open ? " rotate-180" : "")
                        }
                    />
                </button>
                <span className="flex shrink-0 items-center">
                    {tool("Move up", <ArrowUp size={13} />, () => move(-1), first)}
                    {tool("Move down", <ArrowDown size={13} />, () => move(1), last)}
                    {tool(
                        (column.hidden ? "Show " : "Hide ") + column.name,
                        column.hidden ? <EyeOff size={13} /> : <Eye size={13} />,
                        () => change({ hidden: !column.hidden }),
                    )}
                    {tool("Remove " + column.name, <Trash2 size={13} />, remove)}
                </span>
            </div>
            {open && (
                <div className="grid gap-4 border-t border-line px-3 pt-3 pb-4 sm:grid-cols-2">
                    <Part label="Name">
                        <Input
                            aria-label="Column name"
                            maxLength={120}
                            className="h-8"
                            value={column.name}
                            onChange={(e) => change({ name: e.target.value })}
                        />
                    </Part>
                    <Part
                        label="Statuses"
                        hint={members.length ? undefined : "No statuses: the column won't show."}
                    >
                        <div className="flex flex-wrap items-center gap-1.5">
                            {members.map((state) => (
                                <StateChip
                                    key={state.id}
                                    state={state}
                                    remove={{
                                        label: "Take " + state.name + " out of " + column.name,
                                        run: () =>
                                            change({
                                                states: column.states.filter(
                                                    (id) => id !== state.id,
                                                ),
                                            }),
                                    }}
                                />
                            ))}
                            <AddStatus column={column} states={states} owner={owner} take={take} />
                        </div>
                    </Part>
                    {members.length > 1 && (
                        <div className="sm:col-span-2">
                            <Part
                                label="A card dropped in from another column becomes"
                                hint="Moving a card within the column keeps its status."
                            >
                                <DefaultStatus
                                    members={members}
                                    value={preset?.id}
                                    choose={(value) => change({ defaultState: value })}
                                />
                            </Part>
                        </div>
                    )}
                </div>
            )}
        </li>
    )
}
