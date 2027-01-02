import * as React from "react"
import * as AlertDialogPrimitive from "@ui-sdk/react/alert-dialog"
import { cn } from "../lib/utils"

import { Button } from "./button"

function AlertDialog({ ...props }: React.ComponentProps<typeof AlertDialogPrimitive.AlertDialog>) {
    return <AlertDialogPrimitive.AlertDialog {...props} />
}

function AlertDialogTrigger({
    ...props
}: React.ComponentProps<typeof AlertDialogPrimitive.AlertDialogTrigger>) {
    return <AlertDialogPrimitive.AlertDialogTrigger {...props} />
}

function AlertDialogOverlay({
    className,
    ...props
}: React.ComponentProps<typeof AlertDialogPrimitive.AlertDialogBackdrop>) {
    return (
        <AlertDialogPrimitive.AlertDialogBackdrop
            className={cn(
                "fixed inset-0 isolate z-50 bg-(--k-overlay) duration-180 data-open:animate-in data-open:fade-in-0 data-closed:animate-out data-closed:fade-out-0 data-closed:fill-mode-forwards",
                className,
            )}
            {...props}
        />
    )
}

function AlertDialogContent({
    className,
    size = "default",
    overlayClassName,
    ...props
}: React.ComponentProps<typeof AlertDialogPrimitive.AlertDialogContent> & {
    size?: "default" | "sm"
    overlayClassName?: string
}) {
    return (
        <>
            <AlertDialogOverlay className={overlayClassName} />
            <AlertDialogPrimitive.AlertDialogContent
                data-size={size}
                className={cn(
                    "group/alert-dialog-content fixed top-1/2 left-1/2 z-50 slim-scrollbar flex max-h-dialog-max w-full max-w-[calc(100%-2rem)] -translate-1/2 flex-col overflow-y-auto rounded-xl border border-line bg-panel text-sm text-ink shadow-float duration-180 ease-out outline-none *:shrink-0 *:not-data-slot:px-5 *:not-data-slot:pb-5 sm:max-w-dialog-sm data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:fill-mode-forwards data-closed:zoom-out-95",
                    className,
                )}
                {...props}
            />
        </>
    )
}

function AlertDialogHeader({ className, ...props }: React.ComponentProps<"div">) {
    return (
        <div
            data-slot="alert-dialog-header"
            className={cn(
                "grid grid-rows-[auto_1fr] items-start gap-1 px-5 pt-5 pb-4 text-left has-data-[slot=alert-dialog-media]:grid-cols-[auto_1fr] has-data-[slot=alert-dialog-media]:gap-x-4",
                className,
            )}
            {...props}
        />
    )
}

function AlertDialogFooter({ className, ...props }: React.ComponentProps<"div">) {
    return (
        <div
            data-slot="alert-dialog-footer"
            className={cn(
                "mt-auto flex flex-col-reverse gap-2 border-t border-line bg-panel px-5 py-4 sm:flex-row sm:items-center sm:justify-end",
                className,
            )}
            {...props}
        />
    )
}

function AlertDialogMedia({ className, ...props }: React.ComponentProps<"div">) {
    return (
        <div
            data-slot="alert-dialog-media"
            className={cn(
                "row-span-2 inline-flex size-10 items-center justify-center rounded-md bg-hover *:[svg:not([class*='size-'])]:size-6",
                className,
            )}
            {...props}
        />
    )
}

function AlertDialogTitle({
    className,
    ...props
}: React.ComponentProps<typeof AlertDialogPrimitive.AlertDialogTitle>) {
    return (
        <AlertDialogPrimitive.AlertDialogTitle
            className={cn("font-heading text-lg/snug font-semibold text-ink", className)}
            {...props}
        />
    )
}

function AlertDialogDescription({
    className,
    ...props
}: React.ComponentProps<typeof AlertDialogPrimitive.AlertDialogDescription>) {
    return (
        <AlertDialogPrimitive.AlertDialogDescription
            className={cn(
                "text-sm text-pretty text-ink-faint *:[a]:underline *:[a]:underline-offset-3 *:[a]:hover:text-ink",
                className,
            )}
            {...props}
        />
    )
}

function AlertDialogAction({ className, ...props }: React.ComponentProps<typeof Button>) {
    return <Button data-slot="alert-dialog-action" className={cn(className)} {...props} />
}

function AlertDialogCancel({
    className,
    variant = "secondary",
    size = "default",
    ...props
}: React.ComponentProps<typeof AlertDialogPrimitive.AlertDialogClose> &
    Pick<React.ComponentProps<typeof Button>, "variant" | "size">) {
    return (
        <AlertDialogPrimitive.AlertDialogClose
            className={cn(className)}
            render={<Button variant={variant} size={size} />}
            {...props}
        />
    )
}

export {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogMedia,
    AlertDialogOverlay,
    AlertDialogTitle,
    AlertDialogTrigger,
}
