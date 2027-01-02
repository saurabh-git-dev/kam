import { Popover, PopoverContent, PopoverTrigger, cn } from "@kam/ui"
import { useState, type ReactNode } from "react"

const chip = cn(
    "inline-flex h-5.5 max-w-full items-center gap-1 rounded-md border align-middle text-xs leading-none font-medium whitespace-nowrap hover:border-line hover:bg-hover hover:text-ink focus-visible:bg-hover aria-expanded:border-line aria-expanded:bg-hover aria-expanded:text-ink [&_svg]:shrink-0",
)

// On a card and a row, meta is an icon and text, with no border (R19), at the size of a chip (R18). A touch screen
// reaches it through a larger area around it.
export const chipLooks = {
    bordered: chip + "border-line px-1.25",
    plain: cn(
        "relative inline-flex h-5.5 max-w-full items-center gap-1 rounded-md px-0.5 text-sm whitespace-nowrap text-ink-faint hover:bg-hover hover:text-ink focus-visible:bg-hover aria-expanded:bg-hover aria-expanded:text-ink pointer-coarse:after:absolute pointer-coarse:after:-inset-x-1 pointer-coarse:after:-inset-y-2 [&_svg]:size-3.5 [&_svg]:shrink-0",
    ),
}

export const popupRow = cn(
    "flex items-center gap-2 rounded-[5px] p-1.5 text-left wrap-anywhere hover:bg-hover [&_small]:block [&_small]:text-[11px] [&_small]:text-ink-faint [&_svg]:shrink-0",
)

const stop = (event: { stopPropagation: () => void }) => event.stopPropagation()

export function DetailChip({
    label,
    icon,
    value,
    children,
    look = "bordered",
    className = "",
}: {
    label: string
    icon: ReactNode
    value: ReactNode
    children: ReactNode
    look?: keyof typeof chipLooks
    className?: string
}) {
    const [open, setOpen] = useState(false)
    return (
        <Popover open={open} onOpenChange={setOpen}>
            <PopoverTrigger
                type="button"
                title={label}
                className={chipLooks[look] + " " + className}
                aria-label={label}
            >
                {icon}
                <span className="truncate">{value}</span>
            </PopoverTrigger>
            <PopoverContent
                // The popup and what opens from it, such as a file's view, are in the card in React's tree though
                // not on the page: their clicks, presses and keys must not reach the card and open or drag it.
                onClick={stop}
                onPointerDown={stop}
                onKeyDown={stop}
                aria-label={label}
                align="start"
                className="z-60 w-[min(310px,calc(100vw-24px))] gap-1 text-[13px] [&>strong]:px-1.5 [&>strong]:pt-0.75 [&>strong]:pb-1.5"
            >
                {open && children}
            </PopoverContent>
        </Popover>
    )
}
