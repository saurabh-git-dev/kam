import { cn } from "../lib/utils"

function Kbd({ className, ...props }: React.ComponentProps<"kbd">) {
    return (
        <kbd
            data-slot="kbd"
            className={cn(
                "pointer-events-none inline-flex h-4.5 w-fit min-w-4.5 items-center justify-center gap-1 rounded-sm border border-b-2 border-line-strong bg-panel px-1 font-sans text-xs leading-none font-medium text-ink-faint select-none in-data-[slot=button]:border-transparent in-data-[slot=button]:bg-transparent in-data-[slot=button]:text-current in-data-[slot=tooltip-content]:border-transparent in-data-[slot=tooltip-content]:bg-bg/15 in-data-[slot=tooltip-content]:text-current [&_svg:not([class*='size-'])]:size-3",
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
            className={cn("inline-flex items-center gap-1", className)}
            {...props}
        />
    )
}

export { Kbd, KbdGroup }
