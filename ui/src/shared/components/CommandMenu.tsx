import { Button } from "@kam/ui"
import { cloneElement, lazy, Suspense, useEffect, useState, type ReactNode } from "react"
import { Command } from "@kam/ui/icons"
import type { ShortcutId } from "../keyboard/shortcuts"
import { ariaKeys } from "../keyboard/keys"
import { useShortcutKeys } from "../keyboard/keyMap"
import { useShortcuts } from "../keyboard/useShortcuts"

export type ProjectCommand = {
    id: string
    label: string
    group?: string
    run: () => void
    /** The mark the same thing has elsewhere: a page's icon, a project's tile, an item's status. */
    icon?: ReactNode
    /** The shortcut that does the same, shown on the row. */
    shortcut?: ShortcutId
}

/** Opens the command menu from a page that keeps Ctrl+K from reaching it, such as the developer docs. */
export const openCommandMenu = () => window.dispatchEvent(new Event("kam:command-menu"))

const CommandDialog = lazy(() =>
    import("./CommandDialog").then((m) => ({ default: m.CommandDialog })),
)
const CommandButtonTip = lazy(() =>
    import("./CommandButtonTip").then((m) => ({ default: m.CommandButtonTip })),
)

type CommandProps = { title: string; commands: () => ProjectCommand[] }

export function CommandMenu({ title, commands }: CommandProps) {
    const [open, setOpen] = useState(false)
    useShortcuts({ "command-menu": () => setOpen(true) })
    useEffect(() => {
        const show = () => setOpen(true)
        window.addEventListener("kam:command-menu", show)
        return () => window.removeEventListener("kam:command-menu", show)
    }, [])
    const keys = useShortcutKeys("command-menu")
    const button = (
        <Button
            variant="outline"
            size="icon-sm"
            aria-haspopup="dialog"
            aria-keyshortcuts={ariaKeys(keys) || undefined}
            onClick={() => setOpen(true)}
            aria-label={title}
        />
    )
    return (
        <>
            <Suspense fallback={cloneElement(button, {}, <Command size={16} />)}>
                <CommandButtonTip title={title} button={button} />
            </Suspense>
            {open && (
                <Suspense>
                    <CommandDialog
                        title={title}
                        commands={commands()}
                        onDismiss={() => setOpen(false)}
                    />
                </Suspense>
            )}
        </>
    )
}
