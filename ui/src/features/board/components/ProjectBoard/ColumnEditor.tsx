import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from "@kam/ui"
import { Columns3, Plus } from "@kam/ui/icons"
import { useState } from "react"
import type { Display, State, ViewColumn } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoard"
import { ColumnRow } from "./ColumnRow"
import { StateChip } from "./ColumnStatuses"

export const ownColumn = (state: State, hidden = false): ViewColumn => ({
    id: state.id,
    name: state.name,
    icon: state.icon,
    color: state.color,
    states: [state.id],
    hidden,
})

/**
 * The columns a view has: its own, then a column for each status that is in none of them yet and was not removed.
 * Without its own, a view has one column per status, and cancelled ones hidden as before.
 */
export function startColumns(display: Display, states: State[]): ViewColumn[] {
    const own = display.columns ?? []
    const placed = new Set([...own.flatMap((column) => column.states), ...(display.removed ?? [])])
    return [
        ...own,
        ...states
            .filter((state) => !placed.has(state.id))
            .map((state) =>
                ownColumn(
                    state,
                    !own.length && !display.showCancelled && state.stateGroup === "cancelled",
                ),
            ),
    ]
}

/** The statuses in none of these columns: their items don't show. */
export const leftOut = (columns: ViewColumn[], states: State[]) =>
    states.filter((state) => !columns.some((column) => column.states.includes(state.id)))

function ColumnEditor({ close }: { close: () => void }) {
    const { display, data, arrange } = useBoard()
    const [columns, setAll] = useState(() => startColumns(display, data.states))
    const [opened, setOpened] = useState<string>()
    // A default is one of its column's statuses, and only matters with several: anything else drops it.
    const setColumns = (next: (all: ViewColumn[]) => ViewColumn[]) =>
        setAll((all) =>
            next(all).map((one) =>
                one.defaultState &&
                (one.states.length < 2 || !one.states.includes(one.defaultState))
                    ? { ...one, defaultState: undefined }
                    : one,
            ),
        )
    const set = (at: number, change: Partial<ViewColumn>) =>
        setColumns((all) => all.map((one, i) => (i === at ? { ...one, ...change } : one)))
    const notShown = leftOut(columns, data.states)
    // A status is in one column of a view, so taking it into one takes it out of the other.
    const take = (at: number, state: string) =>
        setColumns((all) =>
            all.map((one, i) =>
                i === at
                    ? { ...one, states: [...one.states, state] }
                    : { ...one, states: one.states.filter((id) => id !== state) },
            ),
        )
    const move = (at: number, by: number) =>
        setColumns((all) => {
            const next = [...all]
            next.splice(at + by, 0, ...next.splice(at, 1))
            return next
        })
    return (
        <>
            <DialogHeader>
                <DialogTitle>Status columns</DialogTitle>
                <DialogDescription>
                    Each column holds one or more statuses. Open a column to rename it, change its
                    statuses, or pick what a card dropped into it becomes.
                </DialogDescription>
            </DialogHeader>
            <DialogBody className="gap-1 overscroll-contain">
                <ol className="grid gap-2 px-1 py-0.5">
                    {columns.map((column, i) => (
                        <ColumnRow
                            key={column.id}
                            column={column}
                            states={data.states}
                            owner={(state) => columns.find((one) => one.states.includes(state))}
                            change={(change) => set(i, change)}
                            take={(state) => take(i, state)}
                            move={(by) => move(i, by)}
                            remove={() => setColumns((all) => all.filter((_, at) => at !== i))}
                            first={i === 0}
                            last={i === columns.length - 1}
                            open={opened === column.id}
                            toggle={() => setOpened(opened === column.id ? undefined : column.id)}
                        />
                    ))}
                </ol>
                {notShown.length > 0 && (
                    <section
                        aria-label="Not shown"
                        className="grid gap-1.5 rounded-lg bg-hover/60 p-2.5"
                    >
                        <p className="text-xs text-ink-faint">
                            In no column, so their items don't show. Add one back as its own column:
                        </p>
                        <div className="flex flex-wrap gap-1">
                            {notShown.map((state) => (
                                <button
                                    key={state.id}
                                    type="button"
                                    aria-label={"Add a column for " + state.name}
                                    className="rounded-md hover:ring-1 hover:ring-primary"
                                    onClick={() => setColumns((all) => [...all, ownColumn(state)])}
                                >
                                    <StateChip state={state} />
                                </button>
                            ))}
                        </div>
                    </section>
                )}
            </DialogBody>
            <DialogFooter className="flex-row flex-wrap items-center">
                <Button
                    variant="ghost"
                    onClick={() => {
                        const id = crypto.randomUUID()
                        setColumns((all) => [
                            ...all,
                            { id, name: "New column", icon: "circle", states: [] },
                        ])
                        setOpened(id)
                    }}
                >
                    <Plus size={14} />
                    Add column
                </Button>
                <Button variant="outline" className="ml-auto" onClick={close}>
                    Cancel
                </Button>
                <Button
                    disabled={columns.some((one) => !one.name.trim())}
                    onClick={() => {
                        arrange({
                            group: "custom",
                            columns: columns.map((one) => ({ ...one, name: one.name.trim() })),
                            removed: notShown.map((state) => state.id),
                        })
                        close()
                    }}
                >
                    Apply
                </Button>
            </DialogFooter>
        </>
    )
}

export function ColumnsButton() {
    const { layout, display, loading } = useBoard()
    const [open, setOpen] = useState(false)
    if (layout !== "board" || !["state", "custom"].includes(display.group)) return null
    return (
        <>
            <Tooltip>
                <TooltipTrigger
                    render={
                        <Button
                            size="sm"
                            variant="outline"
                            aria-label="Status columns"
                            disabled={loading}
                            onClick={() => setOpen(true)}
                        />
                    }
                >
                    <Columns3 />
                    <span className="hidden sm:inline">Columns</span>
                </TooltipTrigger>
                <TooltipContent>Status columns</TooltipContent>
            </Tooltip>
            <Dialog open={open} onOpenChange={setOpen}>
                <DialogContent size="lg">
                    {open && <ColumnEditor close={() => setOpen(false)} />}
                </DialogContent>
            </Dialog>
        </>
    )
}

export function useColumnEditor() {
    const [open, setOpen] = useState(false)
    return {
        open: () => setOpen(true),
        dialog: (
            <Dialog open={open} onOpenChange={setOpen}>
                <DialogContent size="lg">
                    {open && <ColumnEditor close={() => setOpen(false)} />}
                </DialogContent>
            </Dialog>
        ),
    }
}
