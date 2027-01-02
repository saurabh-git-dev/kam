"use client"

import * as React from "react"
import * as DialogPrimitive from "@ui-sdk/react/dialog"
import { cn } from "../lib/utils"

import { Button } from "./button"
import { IconButton } from "./icon-button"
import { XIcon } from "lucide-react"

function Dialog({ ...props }: React.ComponentProps<typeof DialogPrimitive.Dialog>) {
    return <DialogPrimitive.Dialog {...props} />
}

function DialogTrigger({ ...props }: React.ComponentProps<typeof DialogPrimitive.DialogTrigger>) {
    return <DialogPrimitive.DialogTrigger {...props} />
}

function DialogClose({ ...props }: React.ComponentProps<typeof DialogPrimitive.DialogClose>) {
    return <DialogPrimitive.DialogClose {...props} />
}

function DialogOverlay({
    className,
    ...props
}: React.ComponentProps<typeof DialogPrimitive.DialogBackdrop>) {
    return (
        <DialogPrimitive.DialogBackdrop
            className={cn(
                "fixed inset-0 bg-(--k-overlay) duration-180 data-open:animate-in data-open:fade-in-0 data-closed:animate-out data-closed:fade-out-0 data-closed:fill-mode-forwards",
                className,
            )}
            {...props}
        />
    )
}

const dialogSizes = {
    sm: "sm:max-w-dialog-sm",
    md: "sm:max-w-dialog-md",
    lg: "sm:max-w-dialog-lg",
}

// A flex column no taller than the window (R39). DialogHeader and DialogFooter stay put, and DialogBody is the only
// part that scrolls. A dialog without a DialogBody scrolls as a whole, with its header and footer kept in view; its
// other parts get the body's side padding. A dialog of steps (one with a Stepper) is pinned to a fixed top instead of
// centred, so the header and the step line stay put while each step has its own height.
function DialogContent({
    className,
    children,
    overlayClassName,
    showCloseButton = true,
    size,
    ...props
}: Omit<React.ComponentProps<typeof DialogPrimitive.DialogContent>, "children"> & {
    children?: React.ReactNode
    showCloseButton?: boolean
    overlayClassName?: string
    /** The width (R24): 420, 600 or 800. Without it the dialog is narrow until a screen sets its own width. */
    size?: keyof typeof dialogSizes
}) {
    return (
        <>
            <DialogOverlay className={overlayClassName} />
            <DialogPrimitive.DialogContent
                data-slot="dialog-content"
                className={cn(
                    "fixed top-1/2 left-1/2 slim-scrollbar flex max-h-dialog-max w-full max-w-[calc(100%-2rem)] -translate-1/2 flex-col overflow-y-auto rounded-xl border border-line bg-panel text-sm whitespace-normal text-ink shadow-float duration-180 ease-out outline-none *:not-data-slot:px-5 *:not-data-[slot=dialog-body]:shrink-0 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:fill-mode-forwards data-closed:zoom-out-95",
                    size ? dialogSizes[size] : "sm:max-w-sm",
                    "sm:has-data-[slot=stepper]:top-dialog-top sm:has-data-[slot=stepper]:max-h-dialog-max-pinned sm:has-data-[slot=stepper]:translate-y-0",
                    className,
                )}
                {...props}
            >
                {children}
                {showCloseButton && (
                    <DialogPrimitive.DialogClose
                        render={
                            <IconButton
                                label="Close"
                                variant="ghost"
                                size="sm"
                                className="absolute top-4.5 right-4 z-20"
                            />
                        }
                    >
                        <XIcon />
                    </DialogPrimitive.DialogClose>
                )}
            </DialogPrimitive.DialogContent>
        </>
    )
}

function DialogHeader({ className, ...props }: React.ComponentProps<"div">) {
    return (
        <div
            data-slot="dialog-header"
            className={cn(
                "flex flex-col gap-1 not-[.sr-only]:sticky not-[.sr-only]:top-0 not-[.sr-only]:z-10 not-[.sr-only]:bg-panel not-[.sr-only]:px-5 not-[.sr-only]:pt-5 not-[.sr-only]:pb-4",
                className,
            )}
            {...props}
        />
    )
}

/** The part of a dialog that scrolls when its content is taller than the window. */
function DialogBody({ className, ...props }: React.ComponentProps<"div">) {
    return (
        <div
            data-slot="dialog-body"
            className={cn(
                "slim-scrollbar flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-5 pt-0.5 pb-5",
                className,
            )}
            {...props}
        />
    )
}

function DialogFooter({
    className,
    showCloseButton = false,
    children,
    ...props
}: React.ComponentProps<"div"> & {
    showCloseButton?: boolean
}) {
    return (
        <div
            data-slot="dialog-footer"
            className={cn(
                // R9: a dialog's actions are the large control, its primary and the Cancel beside it alike.
                "sticky bottom-0 z-10 mt-auto flex flex-col-reverse gap-2 border-t border-line bg-panel px-5 py-4 *:data-[slot=button]:h-ctl-lg sm:flex-row sm:items-center sm:justify-end",
                className,
            )}
            {...props}
        >
            {children}
            {showCloseButton && (
                <DialogPrimitive.DialogClose render={<Button variant="secondary" />}>
                    Close
                </DialogPrimitive.DialogClose>
            )}
        </div>
    )
}

function DialogTitle({
    className,
    ...props
}: React.ComponentProps<typeof DialogPrimitive.DialogTitle>) {
    return (
        <DialogPrimitive.DialogTitle
            className={cn("pr-8 font-heading text-lg/snug font-semibold text-ink", className)}
            {...props}
        />
    )
}

function DialogDescription({
    className,
    ...props
}: React.ComponentProps<typeof DialogPrimitive.DialogDescription>) {
    return (
        <DialogPrimitive.DialogDescription
            className={cn(
                "text-sm text-ink-faint *:[a]:underline *:[a]:underline-offset-3 *:[a]:hover:text-ink",
                className,
            )}
            {...props}
        />
    )
}

export {
    Dialog,
    DialogBody,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogOverlay,
    DialogTitle,
    DialogTrigger,
}
