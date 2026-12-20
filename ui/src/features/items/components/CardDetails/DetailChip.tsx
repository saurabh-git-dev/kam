import { Popover, PopoverContent, PopoverTrigger, cn } from "@kam/ui"
import { useState, type ReactNode } from "react"

const chip = cn(
    "inline-flex max-w-full items-center gap-1 rounded-[5px] border py-0.5 text-[11px]/4 font-medium whitespace-nowrap hover:border-line hover:bg-soft hover:text-foreground focus-visible:bg-soft aria-expanded:border-line aria-expanded:bg-soft aria-expanded:text-foreground [&_svg]:shrink-0",
)

/** How a chip sits: with a border among the labels, or plain among the counts of a card. */
export const chipLooks = {
    bordered: chip + "border-line px-1.25",
    plain: chip + "border-transparent px-0.75",
}

/** One line of a chip's popup: an icon, words with a small line above or below, maybe an icon at the end. */
export const popupRow = cn(
    "flex items-center gap-2 rounded-[5px] p-1.5 text-left wrap-anywhere hover:bg-soft [&_small]:block [&_small]:text-[11px] [&_small]:text-muted-foreground [&_svg]:shrink-0",
)

const stop = (event: { stopPropagation: () => void }) => event.stopPropagation()

/** A small chip of a card that opens a popup with more about it. */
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
