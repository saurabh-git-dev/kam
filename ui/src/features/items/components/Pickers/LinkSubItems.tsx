import {
    Button,
    Checkbox,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    SearchInput,
    cn,
} from "@kam/ui"
import { Link2 } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useId, useRef, useState, type KeyboardEvent } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { State } from "../../boardDisplay"
import { addDialogSize } from "../ItemPanel/styles"
import { candidates, rowKey, type Row } from "./rows"

type Props<R extends Row> = {
    id: string
    items: R[]
    projectKey: string
    busy: boolean
    /** The status of a row, whose icon shows in its colour. */
    stateOf: (row: R) => State | undefined
    onSearch?: (text: string) => void
    /** Makes one item a sub-item; it throws when that is refused. */
    link: (childId: string) => Promise<unknown>
}

/** The Link existing button, and its dialog that makes several of the project's items sub-items at once. */
export function LinkSubItems<R extends Row>(props: Props<R>) {
    const [open, setOpen] = useState(false)
    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <Button variant="ghost" size="xs" disabled={props.busy} onClick={() => setOpen(true)}>
                <Link2 size={14} />
                Link existing
            </Button>
            <DialogContent size={addDialogSize} className="z-100" overlayClassName="z-90">
                {open && <Choose {...props} close={() => setOpen(false)} />}
            </DialogContent>
        </Dialog>
    )
}

function Choose<R extends Row>({
    id,
    items,
    projectKey,
    stateOf,
    onSearch,
    link,
    close,
}: Props<R> & { close: () => void }) {
    const list = useId()
    const field = useRef<HTMLInputElement>(null)
    const box = useRef<HTMLDivElement>(null)
    const [search, setSearch] = useState("")
    const [active, setActive] = useState(0)
    const [chosen, setChosen] = useState<string[]>([])
    const [sending, setSending] = useState(false)
    const [failed, setFailed] = useState<Error | null>(null)
    const key = (row: Row) => rowKey(row, projectKey)
    const words = search.trim().toLowerCase()
    const rows = candidates(items, projectKey, id).filter(
        (row) => !words || (key(row) + " " + row.title).toLowerCase().includes(words),
    )
    const toggle = (childId: string) =>
        setChosen((all) =>
            all.includes(childId) ? all.filter((one) => one !== childId) : [...all, childId],
        )
    async function send() {
        if (!chosen.length || sending) return
        setSending(true)
        setFailed(null)
        const refused: string[] = []
        const problems: string[] = []
        // One at a time, so each refusal is known and the ones that went through are not sent again.
        for (const childId of chosen) {
            const row = items.find((one) => one.id === childId)
            try {
                await link(childId)
            } catch (problem) {
                refused.push(childId)
                const why = problem instanceof Error ? problem.message : String(problem)
                problems.push((row ? key(row) : childId) + ": " + why)
            }
        }
        setSending(false)
        if (!refused.length) return close()
        setChosen(refused)
        setFailed(new Error("Not added. " + problems.join(". ")))
    }
    /** Arrows go down into the list and back up to the search; in the list Space ticks a row. Enter adds. */
    function keys(event: KeyboardEvent) {
        const inList = !!box.current?.contains(event.target as Node)
        if (event.key === "ArrowDown") {
            if (inList) setActive(Math.min(active + 1, rows.length - 1))
            else box.current?.focus()
        } else if (event.key === "ArrowUp") {
            if (inList && active === 0) field.current?.focus()
            else setActive(Math.max(active - 1, 0))
        } else if (event.key === " " && inList) {
            if (rows[active]) toggle(rows[active].id)
        } else if (event.key === "Enter") void send()
        else {
            // Typing in the list goes on in the search.
            if (inList && event.key.length === 1) field.current?.focus()
            return
        }
        event.preventDefault()
    }
    const shown = rows[active] ? rows[active].id : ""
    return (
        // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- arrows, Space and Enter for the list below
        <div className="contents" onKeyDown={keys}>
            <DialogHeader>
                <DialogTitle>Link existing items</DialogTitle>
                <SearchInput
                    ref={field}
                    autoFocus
                    className="mt-2"
                    aria-label="Find items"
                    aria-controls={list}
                    placeholder="Search by key or title"
                    value={search}
                    onChange={(event) => {
                        setSearch(event.target.value)
                        setActive(0)
                        onSearch?.(event.target.value)
                    }}
                />
                <ErrorText error={failed} className="text-sm text-bad" />
            </DialogHeader>
            <DialogBody className="max-h-90 gap-0 px-3">
                <div
                    ref={box}
                    id={list}
                    aria-activedescendant={shown && list + "-" + shown}
                    role="listbox"
                    aria-label="Items"
                    aria-multiselectable
                    tabIndex={-1}
                    className="grid content-start rounded-md outline-none"
                >
                    {rows.map((row, at) => (
                        // oxlint-disable-next-line jsx-a11y/click-events-have-key-events -- the list's keys are on the dialog: arrows, Space and Enter
                        <div
                            key={row.id}
                            id={list + "-" + row.id}
                            role="option"
                            tabIndex={-1}
                            aria-selected={chosen.includes(row.id)}
                            className={cn(
                                "flex h-row min-w-0 cursor-default items-center gap-2.5 rounded-md px-2 text-sm hover:bg-hover",
                                at === active &&
                                    "in-focus:bg-hover in-focus:ring-1 in-focus:ring-primary",
                            )}
                            onPointerMove={() => setActive(at)}
                            onClick={() => toggle(row.id)}
                        >
                            <Checkbox
                                checked={chosen.includes(row.id)}
                                tabIndex={-1}
                                aria-hidden
                                className="pointer-events-none"
                            />
                            <WorkflowIcon {...stateOf(row)} />
                            <span className="shrink-0 text-xs text-ink-faint tabular-nums">
                                {key(row)}
                            </span>
                            <span className="min-w-0 flex-1 truncate" title={row.title}>
                                {row.title}
                            </span>
                            {row.parentId && (
                                <span className="shrink-0 text-xs text-ink-faint">
                                    Moves from its parent
                                </span>
                            )}
                        </div>
                    ))}
                </div>
                {!rows.length && (
                    <p className="px-2 py-3 text-sm text-ink-faint">
                        No item of this project can become a sub-item here.
                    </p>
                )}
            </DialogBody>
            <DialogFooter className="sm:justify-between">
                <span className="text-sm text-ink-faint" aria-live="polite">
                    {chosen.length} selected
                </span>
                <span className="flex flex-col-reverse gap-2 sm:flex-row">
                    <Button variant="secondary" onClick={close}>
                        Cancel
                    </Button>
                    <Button disabled={!chosen.length || sending} onClick={() => void send()}>
                        {sending
                            ? "Adding…"
                            : !chosen.length
                              ? "Add sub-items"
                              : "Add " +
                                chosen.length +
                                (chosen.length === 1 ? " sub-item" : " sub-items")}
                    </Button>
                </span>
            </DialogFooter>
        </div>
    )
}
