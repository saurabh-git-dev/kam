import { Button, Input, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { useEffect, useRef, useState } from "react"
import { Search, X } from "@kam/ui/icons"

/** A command of the menu, under its group's heading, such as Views or Go to. */
export type ProjectCommand = { id: string; label: string; group?: string; run: () => void }

/** Opens the command menu from a page that keeps Ctrl+K from reaching it, such as the developer docs. */
export const openCommandMenu = () => window.dispatchEvent(new Event("kam:command-menu"))

const mac = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent)

type CommandProps = { title: string; commands: () => ProjectCommand[] }

export function CommandMenu({ title, commands }: CommandProps) {
    const [open, setOpen] = useState(false)
    useEffect(() => {
        function handleKey(event: KeyboardEvent) {
            if (
                !(event.ctrlKey || event.metaKey) ||
                event.key.toLowerCase() !== "k" ||
                event.defaultPrevented ||
                event.repeat ||
                event.altKey ||
                event.isComposing ||
                document.querySelector("dialog[open], [data-item-sheet]")
            )
                return
            event.preventDefault()
            setOpen(true)
        }
        const show = () => setOpen(true)
        window.addEventListener("keydown", handleKey)
        window.addEventListener("kam:command-menu", show)
        return () => {
            window.removeEventListener("keydown", handleKey)
            window.removeEventListener("kam:command-menu", show)
        }
    }, [])
    return (
        <>
            <Tooltip delay={250}>
                <TooltipTrigger
                    render={
                        <Button
                            variant="outline"
                            size="icon-sm"
                            aria-haspopup="dialog"
                            aria-keyshortcuts="Control+K Meta+K"
                            onClick={() => setOpen(true)}
                            aria-label={title}
                        />
                    }
                >
                    <Search size={16} />
                </TooltipTrigger>
                <TooltipContent>
                    {title} <kbd className="ml-1 opacity-70">{mac ? "⌘K" : "Ctrl K"}</kbd>
                </TooltipContent>
            </Tooltip>
            {open && (
                <CommandDialog
                    title={title}
                    commands={commands()}
                    onDismiss={() => setOpen(false)}
                />
            )}
        </>
    )
}

function CommandDialog({
    title,
    commands,
    onDismiss,
}: {
    title: string
    commands: ProjectCommand[]
    onDismiss: () => void
}) {
    const dialog = useRef<HTMLDialogElement>(null)
    const [search, setSearch] = useState("")
    const words = search.trim().toLowerCase()
    const matches = commands.filter((command) =>
        (command.label + " " + (command.group ?? "")).toLowerCase().includes(words),
    )
    // The groups in the order their first command comes.
    const groups: { name: string; commands: ProjectCommand[] }[] = []
    for (const command of matches) {
        const name = command.group ?? ""
        const group = groups.find((one) => one.name === name)
        if (group) group.commands.push(command)
        else groups.push({ name, commands: [command] })
    }
    useEffect(() => {
        dialog.current?.showModal()
    }, [])
    function close() {
        dialog.current?.close()
        onDismiss()
    }
    function choose(command: ProjectCommand) {
        close()
        command.run()
    }
    return (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- a backdrop click closes; Esc is the keyboard's way
        <dialog
            ref={dialog}
            aria-label={title}
            onCancel={onDismiss}
            // A click on the backdrop lands on the dialog itself, outside its box; it closes as Esc does.
            onClick={(event) => event.target === event.currentTarget && close()}
            className="mx-auto mt-24 flex max-h-[min(36rem,80dvh)] w-full max-w-lg flex-col overflow-hidden rounded-xl border border-line bg-popover p-0 text-popover-foreground shadow-xl backdrop:bg-black/40 max-sm:mt-4 max-sm:w-[calc(100%-1.5rem)]"
            onKeyDown={(event) => {
                if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return
                const buttons = Array.from(
                    event.currentTarget.querySelectorAll<HTMLButtonElement>("ul button"),
                )
                if (!buttons.length) return
                event.preventDefault()
                const index = buttons.indexOf(document.activeElement as HTMLButtonElement)
                const step = event.key === "ArrowDown" ? 1 : -1
                buttons[
                    index < 0
                        ? step === 1
                            ? 0
                            : buttons.length - 1
                        : (index + step + buttons.length) % buttons.length
                ].focus()
            }}
        >
            <header className="flex items-center gap-2 border-b border-line p-2 pl-3">
                <Search size={16} className="shrink-0 text-muted" />
                <Input
                    autoFocus
                    type="search"
                    aria-label={title}
                    placeholder="Search commands"
                    className="h-9 border-0 bg-transparent px-0 shadow-none focus-visible:ring-0"
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                    onKeyDown={(event) => {
                        if (
                            event.key === "Enter" &&
                            !event.nativeEvent.isComposing &&
                            matches.length
                        ) {
                            event.preventDefault()
                            choose(matches[0])
                        }
                    }}
                />
                <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={close}>
                    <X size={16} />
                </Button>
            </header>
            <div className="min-h-0 flex-1 scrollbar-thin overflow-x-hidden overflow-y-auto overscroll-contain p-1.5">
                {groups.map((group) => (
                    <section key={group.name} aria-label={group.name || undefined} className="py-1">
                        {group.name && (
                            <h3 className="px-2 py-1 text-xs font-medium text-muted">
                                {group.name}
                            </h3>
                        )}
                        <ul>
                            {group.commands.map((command) => (
                                <li key={command.id}>
                                    <button
                                        type="button"
                                        className="w-full rounded-md px-2 py-1.5 text-left text-sm wrap-break-word whitespace-normal outline-none hover:bg-soft focus-visible:bg-soft max-md:min-h-10"
                                        onClick={() => choose(command)}
                                    >
                                        {command.label}
                                    </button>
                                </li>
                            ))}
                        </ul>
                    </section>
                ))}
                {!matches.length && (
                    <p role="status" className="px-2 py-6 text-center text-sm text-muted">
                        No matching commands.
                    </p>
                )}
            </div>
            <footer className="flex gap-3 border-t border-line px-3 py-1.5 text-xs text-muted max-md:hidden">
                <span>↑↓ to move</span>
                <span>Enter to run</span>
                <span className="ml-auto">Esc to close</span>
            </footer>
        </dialog>
    )
}
