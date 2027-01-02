import * as React from "react"
import {
    PopoverContent as PopoverContentPrimitive,
    PopoverDescription as PopoverDescriptionPrimitive,
    Popover as PopoverPrimitive,
    PopoverTitle as PopoverTitlePrimitive,
    PopoverTrigger as PopoverTriggerPrimitive,
} from "@ui-sdk/react/popover"
import { cn } from "../lib/utils"

/** The look every anchored surface shares: the Popover, the Menu, the Picker and their submenus (R8, R13, R14). */
const popoverSurface =
    "max-h-(--available-height) max-w-(--available-width) origin-(--transform-origin) rounded-xl border border-line bg-panel text-ink shadow-float duration-180 ease-out"

function Popover({ ...props }: React.ComponentProps<typeof PopoverPrimitive>) {
    return <PopoverPrimitive {...props} />
}

function PopoverTrigger({ ...props }: React.ComponentProps<typeof PopoverTriggerPrimitive>) {
    return <PopoverTriggerPrimitive {...props} />
}

function PopoverContent({
    className,
    align = "center",
    alignOffset = 0,
    side = "bottom",
    sideOffset = 4,
    ...props
}: React.ComponentProps<typeof PopoverContentPrimitive>) {
    return (
        <PopoverContentPrimitive
            collisionPadding={10}
            align={align}
            alignOffset={alignOffset}
            side={side}
            sideOffset={sideOffset}
            className={cn(
                popoverSurface,
                "slim-scrollbar flex w-72 flex-col gap-2.5 overflow-y-auto p-2.5 text-sm outline-hidden " +
                    "data-starting-style:opacity-0 data-[side=bottom]:slide-in-from-top-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:fill-mode-forwards data-closed:zoom-out-95",
                className,
            )}
            {...props}
        />
    )
}

function PopoverHeader({ className, ...props }: React.ComponentProps<"div">) {
    return (
        <div
            data-slot="popover-header"
            className={cn("flex flex-col gap-0.5 text-sm", className)}
            {...props}
        />
    )
}

function PopoverTitle({ className, ...props }: React.ComponentProps<typeof PopoverTitlePrimitive>) {
    return <PopoverTitlePrimitive className={cn("font-medium", className)} {...props} />
}

function PopoverDescription({
    className,
    ...props
}: React.ComponentProps<typeof PopoverDescriptionPrimitive>) {
    return <PopoverDescriptionPrimitive className={cn("text-ink-faint", className)} {...props} />
}

export {
    popoverSurface,
    Popover,
    PopoverContent,
    PopoverDescription,
    PopoverHeader,
    PopoverTitle,
    PopoverTrigger,
}
