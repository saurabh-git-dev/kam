import { cn } from "../lib/utils"

/**
 * A key cap. It looks the same in a row, a button, a tooltip and a sheet. A touch screen has no keys to press, so it
 * hides there, except inside data-keys-shown, where the keys are the content, such as the list of shortcuts.
 */
function Kbd({ className, ...props }: React.ComponentProps<"kbd">) {
    return (
        <kbd
            data-slot="kbd"
            className={cn(
                "pointer-events-none inline-flex h-4.5 w-fit min-w-4.5 items-center justify-center gap-1 rounded-sm border border-b-2 border-line-strong bg-panel px-1 font-sans text-xs leading-none font-medium text-ink-faint select-none pointer-coarse:not-in-data-keys-shown:hidden [&_svg:not([class*='size-'])]:size-3",
                className,
            )}
            {...props}
        />
    )
}

function KbdGroup({ className, ...props }: React.ComponentProps<"div">) {
    return (
        <kbd
            data-slot="kbd-group"
            className={cn(
                "inline-flex items-center gap-1 font-sans pointer-coarse:not-in-data-keys-shown:hidden",
                className,
            )}
            {...props}
        />
    )
}

export { Kbd, KbdGroup }
