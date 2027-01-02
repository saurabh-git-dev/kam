import { Button, SearchInput } from "@kam/ui"
import { useEffect, useId, useRef, useState } from "react"
import { useRouter } from "@tanstack/react-router"
import { Search, X } from "@kam/ui/icons"
import { keysOf, useKeyOverrides } from "../keyboard/keyMap"
import type { ProjectCommand } from "./CommandMenu"
import { KeyCaps } from "./KeyCaps"

type Group = { name: string; commands: ProjectCommand[] }

/** The commands that match the typed words, by group, and last a search of the whole kam for those words. */
function useRows(commands: ProjectCommand[], search: string) {
    const router = useRouter()
    const words = search.trim()
    const matches = commands.filter((command) =>
        (command.label + " " + (command.group ?? "")).toLowerCase().includes(words.toLowerCase()),
    )
    if (words)
        matches.push({
            id: "search",
            label: "Search for '" + words + "'",
            icon: <Search size={16} />,
            group: "Search",
            run: () => router.history.push("/search?q=" + encodeURIComponent(words)),
        })
    const groups: Group[] = []
    for (const command of matches) {
        const name = command.group ?? ""
        const group = groups.find((one) => one.name === name)
        if (group) group.commands.push(command)
        else groups.push({ name, commands: [command] })
    }
    return { groups, rows: groups.flatMap((group) => group.commands) }
}

export function CommandDialog({
    title,
    commands,
    onDismiss,
}: {
    title: string
    commands: ProjectCommand[]
    onDismiss: () => void
}) {
    useKeyOverrides()
    const dialog = useRef<HTMLDialogElement>(null)
    const list = useId()
    const [search, setSearch] = useState("")
    const [active, setActive] = useState(0)
    const { groups, rows } = useRows(commands, search)
    const current = rows[Math.min(active, rows.length - 1)]
    const optionId = (command: ProjectCommand) => list + "-" + command.id
    useEffect(() => {
        dialog.current?.showModal()
    }, [])
    useEffect(() => {
        if (current)
            document.getElementById(optionId(current))?.scrollIntoView({ block: "nearest" })
    })
    function close() {
        dialog.current?.close()
        onDismiss()
    }
    function choose(command: ProjectCommand) {
        close()
        command.run()
    }
    function move(step: number) {
        const at = rows.indexOf(current)
        setActive((at + step + rows.length) % rows.length)
    }
    return (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions, jsx-a11y/click-events-have-key-events -- a backdrop click closes; Esc is the keyboard's way
        <dialog
            ref={dialog}
            aria-label={title}
            onCancel={onDismiss}
            // A click on the backdrop lands on the dialog itself, outside its box; it closes as Esc does.
            onClick={(event) => event.target === event.currentTarget && close()}
            className="mx-auto mt-24 mb-4 flex w-full max-w-dialog-md flex-col overflow-hidden rounded-xl border border-line bg-panel p-0 text-ink shadow-float max-sm:mx-3 max-sm:mt-4 max-sm:w-auto"
        >
            <header className="flex items-center gap-2 border-b border-line p-2 pl-3">
                <SearchInput
                    bare
                    autoFocus
                    className="flex-1"
                    role="combobox"
                    aria-label={title}
                    aria-expanded
                    aria-controls={list}
                    aria-autocomplete="list"
                    aria-activedescendant={current && optionId(current)}
                    placeholder="Type a command or search"
                    value={search}
                    onChange={(event) => {
                        setSearch(event.target.value)
                        setActive(0)
                    }}
                    onKeyDown={(event) => {
                        if (event.key === "ArrowDown" || event.key === "ArrowUp") {
                            event.preventDefault()
                            move(event.key === "ArrowDown" ? 1 : -1)
                        } else if (event.key === "Enter" && !event.nativeEvent.isComposing) {
                            event.preventDefault()
                            if (current) choose(current)
                        }
                    }}
                />
                <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={close}>
                    <X size={16} />
                </Button>
            </header>
            <div
                id={list}
                role="listbox"
                aria-label={title}
                className="max-h-120 min-h-0 flex-1 scrollbar-thin overflow-x-hidden overflow-y-auto overscroll-contain p-1.5"
            >
                {groups.map((group) => (
                    <div
                        key={group.name}
                        role="group"
                        aria-label={group.name || undefined}
                        className="py-1"
                    >
                        {group.name && (
                            <div
                                aria-hidden
                                className="px-2 py-1 text-xs font-medium text-ink-faint"
                            >
                                {group.name}
                            </div>
                        )}
                        {group.commands.map((command) => (
                            // The field keeps the focus and moves the selection, as a combobox does.
                            // oxlint-disable-next-line jsx-a11y/click-events-have-key-events
                            <div
                                key={command.id}
                                id={optionId(command)}
                                role="option"
                                tabIndex={-1}
                                aria-selected={command === current}
                                className="flex w-full cursor-default items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm wrap-break-word whitespace-normal aria-selected:bg-hover max-md:min-h-10"
                                onMouseMove={() =>
                                    command !== current && setActive(rows.indexOf(command))
                                }
                                onClick={() => choose(command)}
                            >
                                <span className="grid size-4 shrink-0 place-items-center text-ink-faint">
                                    {command.icon}
                                </span>
                                <span className="min-w-0 flex-1">{command.label}</span>
                                {command.shortcut && <KeyCaps keys={keysOf(command.shortcut)} />}
                            </div>
                        ))}
                    </div>
                ))}
            </div>
            <footer className="flex gap-3 border-t border-line px-3 py-1.5 text-xs text-ink-faint max-md:hidden pointer-coarse:hidden">
                <span>↑↓ to move</span>
                <span>Enter to run</span>
                <span className="ml-auto">Esc to close</span>
            </footer>
        </dialog>
    )
}
