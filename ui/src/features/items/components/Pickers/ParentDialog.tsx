import {
    Button,
    Dialog,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    SearchInput,
} from "@kam/ui"
import { ChevronDown } from "@kam/ui/icons"
import { useId, useState, type KeyboardEvent, type ReactNode } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { State } from "../../boardDisplay"
import { none, valueLook } from "../ItemPanel/PropertyRow"
import { addDialogSize } from "../ItemPanel/styles"
import { ItemOptions, matching, optionId } from "./ItemOptions"
import { parentCandidates, type Row } from "./rows"

type Props<R extends Row> = {
    id: string
    items: R[]
    projectKey: string
    canEdit: boolean
    busy: boolean
    /** The link to the parent, or what stands for one this person may not open. */
    parentLink: ReactNode
    stateOf: (row: R) => State | undefined
    onSearch?: (text: string) => void
    /** Sets the parent, or takes it off with an empty id. */
    save: (parentId: string, done: () => void, fail: (message: string) => void) => void
}

/** The parent as a value of the item, and the button that opens the dialog to change it. */
export function ParentDialog<R extends Row>(props: Props<R>) {
    const [open, setOpen] = useState(false)
    const hasParent = !!props.items.find((row) => row.id === props.id)?.parentId
    const title = hasParent ? "Change parent" : "Set parent"
    return (
        <div className="flex min-w-0 items-center gap-1">
            {props.parentLink}
            {!props.canEdit && !props.parentLink && <span className={valueLook}>{none}</span>}
            {props.canEdit && (
                <Dialog open={open} onOpenChange={setOpen}>
                    {hasParent ? (
                        <Button
                            variant="ghost"
                            size="xs"
                            aria-label={title}
                            title={title}
                            disabled={props.busy}
                            onClick={() => setOpen(true)}
                        >
                            <ChevronDown size={13} />
                        </Button>
                    ) : (
                        <button
                            type="button"
                            className={valueLook}
                            aria-label={title}
                            title={title}
                            disabled={props.busy}
                            onClick={() => setOpen(true)}
                        >
                            {none}
                        </button>
                    )}
                    <DialogContent
                        kind="list"
                        size={addDialogSize}
                        className="z-100"
                        overlayClassName="z-90"
                    >
                        {open && <Choose {...props} close={() => setOpen(false)} />}
                    </DialogContent>
                </Dialog>
            )}
        </div>
    )
}

function Choose<R extends Row>({
    id,
    items,
    projectKey,
    stateOf,
    onSearch,
    save,
    close,
}: Props<R> & { close: () => void }) {
    const list = useId()
    const parentId = items.find((row) => row.id === id)?.parentId ?? ""
    const [search, setSearch] = useState("")
    const [chosen, setChosen] = useState(parentId)
    const [sending, setSending] = useState(false)
    const [failed, setFailed] = useState<Error | null>(null)
    const rows = matching(parentCandidates(items, projectKey, id), projectKey, search)
    const active = rows.findIndex((row) => row.id === chosen)
    function send(next: string) {
        if (sending || next === parentId) return
        setSending(true)
        setFailed(null)
        save(next, close, (message) => {
            setSending(false)
            setFailed(new Error(message))
        })
    }
    /** The arrows move the choice through the list, and Enter sets it. */
    function keys(event: KeyboardEvent) {
        // Enter on a button of the footer is that button's.
        if (event.target instanceof HTMLButtonElement) return
        if (event.key === "ArrowDown" && rows.length)
            setChosen(rows[Math.min(active + 1, rows.length - 1)].id)
        else if (event.key === "ArrowUp" && rows.length) setChosen(rows[Math.max(active - 1, 0)].id)
        else if (event.key === "Enter" && chosen) send(chosen)
        else return
        event.preventDefault()
    }
    return (
        // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- arrows and Enter for the list below
        <div className="contents" onKeyDown={keys}>
            <DialogHeader>
                <DialogTitle>Set parent</DialogTitle>
                <SearchInput
                    autoFocus
                    className="mt-2"
                    aria-label="Find items"
                    aria-controls={list}
                    aria-activedescendant={optionId(list, rows[active]) || undefined}
                    placeholder="Search by key or title"
                    value={search}
                    onChange={(event) => {
                        setSearch(event.target.value)
                        onSearch?.(event.target.value)
                    }}
                />
                <ErrorText error={failed} className="text-sm text-bad" />
            </DialogHeader>
            <ItemOptions
                id={list}
                rows={rows}
                projectKey={projectKey}
                active={active}
                selected={(row) => row.id === chosen}
                pick={(row) => setChosen(row.id)}
                stateOf={stateOf}
                empty="No item of this project can become the parent."
            />
            <DialogFooter className="sm:justify-between">
                <span>
                    {parentId && (
                        <Button variant="ghost" disabled={sending} onClick={() => send("")}>
                            Remove parent
                        </Button>
                    )}
                </span>
                <span className="flex flex-col-reverse gap-2 sm:flex-row">
                    <Button variant="secondary" onClick={close}>
                        Cancel
                    </Button>
                    <Button
                        disabled={!chosen || chosen === parentId || sending}
                        onClick={() => send(chosen)}
                    >
                        {sending ? "Setting…" : "Set parent"}
                    </Button>
                </span>
            </DialogFooter>
        </div>
    )
}
