import * as React from "react"
import * as CommandPrimitive from "@ui-sdk/react/command"
import { cn } from "../lib/utils"

import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "./dialog"
import { InputGroup, InputGroupAddon } from "./input-group"
import { SearchIcon, CheckIcon } from "lucide-react"

function Command({ className, ...props }: React.ComponentProps<typeof CommandPrimitive.Command>) {
    return (
        <CommandPrimitive.Command
            className={cn(
                "flex size-full flex-col overflow-hidden rounded-xl! bg-panel p-1 text-ink",
                className,
            )}
            {...props}
        />
    )
}

function CommandDialog({
    title = "Command Palette",
    description = "Search for a command to run...",
    children,
    className,
    showCloseButton = false,
    ...props
}: Omit<React.ComponentProps<typeof Dialog>, "children"> & {
    title?: string
    description?: string
    className?: string
    showCloseButton?: boolean
    children: React.ReactNode
}) {
    return (
        <Dialog {...props}>
            <DialogContent
                className={cn("top-1/3 translate-y-0 overflow-hidden rounded-xl! p-0", className)}
                showCloseButton={showCloseButton}
            >
                <DialogHeader className="sr-only">
                    <DialogTitle>{title}</DialogTitle>
                    <DialogDescription>{description}</DialogDescription>
                </DialogHeader>
                {children}
            </DialogContent>
        </Dialog>
    )
}

function CommandInput({
    className,
    ...props
}: React.ComponentProps<typeof CommandPrimitive.CommandInput>) {
    return (
        <div data-slot="command-input-wrapper" className="p-1 pb-0">
            <InputGroup className="h-8! rounded-lg! border-line bg-sub shadow-none! *:data-[slot=input-group-addon]:pl-2!">
                <CommandPrimitive.CommandInput
                    aria-label={props.placeholder || "Search"}
                    className={cn(
                        "w-full text-sm outline-hidden disabled:cursor-not-allowed disabled:opacity-50",
                        className,
                    )}
                    {...props}
                />
                <InputGroupAddon>
                    <SearchIcon className="size-4 shrink-0 opacity-50" />
                </InputGroupAddon>
            </InputGroup>
        </div>
    )
}

function CommandList({
    className,
    ...props
}: React.ComponentProps<typeof CommandPrimitive.CommandList>) {
    return (
        <CommandPrimitive.CommandList
            className={cn(
                "slim-scrollbar no-scrollbar max-h-72 scroll-py-1 overflow-x-hidden overflow-y-auto outline-none",
                className,
            )}
            {...props}
        />
    )
}

function CommandEmpty({
    className,
    ...props
}: React.ComponentProps<typeof CommandPrimitive.CommandEmpty>) {
    return (
        <CommandPrimitive.CommandEmpty
            className={cn("py-6 text-center text-sm not-data-empty:py-0", className)}
            {...props}
        />
    )
}

function CommandGroup({
    className,
    heading,
    children,
    ...props
}: Omit<React.ComponentProps<typeof CommandPrimitive.CommandGroup>, "children"> & {
    children?: React.ReactNode
} & {
    heading?: React.ReactNode
}) {
    return (
        <CommandPrimitive.CommandGroup
            className={cn(
                "overflow-hidden p-1 text-ink **:[[cmdk-group-heading]]:px-2 **:[[cmdk-group-heading]]:py-1.5 **:[[cmdk-group-heading]]:text-xs **:[[cmdk-group-heading]]:font-medium **:[[cmdk-group-heading]]:text-ink-faint",
                className,
            )}
            {...props}
        >
            {heading && (
                <CommandPrimitive.CommandGroupLabel cmdk-group-heading="">
                    {heading}
                </CommandPrimitive.CommandGroupLabel>
            )}
            {children}
        </CommandPrimitive.CommandGroup>
    )
}

function CommandSeparator({
    className,
    ...props
}: React.ComponentProps<typeof CommandPrimitive.CommandSeparator>) {
    return (
        <CommandPrimitive.CommandSeparator
            className={cn("-mx-1 h-px bg-line", className)}
            {...props}
        />
    )
}

function CommandItem({
    className,
    children,
    ...props
}: Omit<React.ComponentProps<typeof CommandPrimitive.CommandItem>, "children"> & {
    children?: React.ReactNode
}) {
    return (
        <CommandPrimitive.CommandItem
            className={cn(
                "group/command-item relative flex cursor-default items-center gap-2 rounded-sm px-2 py-1.5 text-sm outline-hidden select-none not-last:mb-0.5 in-data-[slot=dialog-content]:rounded-lg! data-highlighted:bg-hover data-highlighted:text-ink data-selected:bg-hover data-selected:text-ink data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 data-highlighted:*:[svg]:text-ink data-selected:*:[svg]:text-ink",
                className,
            )}
            {...props}
        >
            {children}
            <CheckIcon className="ml-auto opacity-0 group-has-data-[slot=command-shortcut]/command-item:hidden group-data-[checked=true]/command-item:opacity-100" />
        </CommandPrimitive.CommandItem>
    )
}

function CommandShortcut({
    className,
    ...props
}: React.ComponentProps<typeof CommandPrimitive.CommandShortcut>) {
    return (
        <CommandPrimitive.CommandShortcut
            className={cn(
                "ml-auto text-xs tracking-widest text-ink-faint group-data-highlighted/command-item:text-ink group-data-selected/command-item:text-ink",
                className,
            )}
            {...props}
        />
    )
}

export {
    Command,
    CommandDialog,
    CommandInput,
    CommandList,
    CommandEmpty,
    CommandGroup,
    CommandItem,
    CommandShortcut,
    CommandSeparator,
}
