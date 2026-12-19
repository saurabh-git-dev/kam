import { Button, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Archive, ArrowDown, ArrowUp, Pencil, Trash2 } from "@kam/ui/icons"

const icons = { up: ArrowUp, down: ArrowDown, edit: Pencil, delete: Trash2, archive: Archive }
const words = {
    up: "Move up",
    down: "Move down",
    edit: "Edit",
    delete: "Delete",
    archive: "Archive",
}

type RowAction = {
    kind: keyof typeof icons
    run: () => void
    /** Why it can't be done now, said on hover instead of the action's name. */
    why?: string
    disabled?: boolean
}

/** The icon buttons of a row: each says what it does on hover, and to a screen reader with the row's name. */
export function RowActions({ name, actions }: { name: string; actions: RowAction[] }) {
    return (
        <span className="flex flex-none">
            {actions.map(({ kind, run, why, disabled }) => {
                const Icon = icons[kind]
                const label =
                    kind === "up" || kind === "down"
                        ? "Move " + name + " " + kind
                        : words[kind] + " " + name
                return (
                    <Tooltip key={kind} delay={250}>
                        {/* A disabled button gets no pointer events, so the tooltip sits on a span around it. */}
                        <TooltipTrigger render={<span className="inline-flex" />}>
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                aria-label={label}
                                disabled={disabled || !!why}
                                onClick={run}
                            >
                                <Icon size={14} />
                            </Button>
                        </TooltipTrigger>
                        <TooltipContent>{why ?? words[kind]}</TooltipContent>
                    </Tooltip>
                )
            })}
        </span>
    )
}
