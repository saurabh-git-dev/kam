"use client"

import * as React from "react"
import * as DialogPrimitive from "@ui-sdk/react/dialog"
import { cn } from "../lib/utils"

import { Button } from "./button"
import { Tooltip, TooltipContent, TooltipTrigger } from "./tooltip"
import { CloseButton, DiscardQuestion } from "./dialog-close"
import { useBodyScroll, useClamped, useNarrowerThan, useSurface } from "./dialog-frame"
import type { DialogBreakpoint } from "./dialog-frame"

type DialogState = { busy: boolean; asking: boolean; setAsking: (asking: boolean) => void }
const DialogStateContext = React.createContext<DialogState>({
    busy: false,
    asking: false,
    setAsking: () => {},
})

/**
 * A dialog. `dirty` says it holds unsaved changes: Esc and a press outside then ask "Discard changes?" in its footer
 * instead of closing. `busy` says it is saving: nothing closes it until it is done.
 */
function Dialog({
    dirty = false,
    busy = false,
    dismissible = true,
    onDismissAttempt,
    children,
    ...props
}: React.ComponentProps<typeof DialogPrimitive.Dialog> & { dirty?: boolean; busy?: boolean }) {
    const [asking, setAsking] = React.useState(false)
    const state = React.useMemo(() => ({ busy, asking, setAsking }), [busy, asking])
    return (
        <DialogPrimitive.Dialog
            dismissible={dismissible && !dirty && !busy}
            onDismissAttempt={(details) => {
                onDismissAttempt?.(details)
                if (dirty && !busy) setAsking(true)
            }}
            {...props}
        >
            <DialogStateContext.Provider value={state}>{children}</DialogStateContext.Provider>
        </DialogPrimitive.Dialog>
    )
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

/** What a dialog is for. It sets the defaults below; each can still be given. */
type DialogKind = "form" | "steps" | "sections" | "list" | "command" | "editor"
type DialogSize = "sm" | "md" | "lg" | "xl" | "full"

const kinds: Record<
    DialogKind,
    { size: DialogSize; fixedHeight?: boolean | string; pinned?: boolean }
> = {
    form: { size: "md" },
    steps: { size: "md", fixedHeight: true, pinned: true },
    sections: { size: "lg", pinned: true },
    list: { size: "md", fixedHeight: "35rem", pinned: true },
    command: { size: "md", pinned: true },
    editor: { size: "xl", fixedHeight: "44rem", pinned: true },
}

/**
 * The one frame of a dialog (R39): DialogHeader and DialogFooter stay put and DialogBody is the only part that
 * scrolls, inside the part of the screen you can see, above an on-screen keyboard.
 *
 * - `kind`: form (the default), steps, sections, list (a search and its list), command (Cmd+K) or editor (the big
 *   editor: the editor is the body, its attachments and Send the footer). It sets the size, height and placement.
 * - `size`: sm 440, md 560, lg 720, xl 880, or full, the whole screen less its gutter.
 * - `fixedHeight`: keeps one height, the tallest the content has been, so the frame doesn't jump between steps or
 *   tabs; or a length such as "32rem" to start from. Never past the screen.
 * - `pinned`: keeps the top in one place rather than centred. A Stepper or tabs pin it, and so does growing past half
 *   the screen.
 * - `fullScreenBelow`: the breakpoint under which it fills the screen, md by default; false never.
 */
function DialogContent({
    className,
    children,
    overlayClassName,
    showCloseButton = true,
    kind = "form",
    size,
    fixedHeight,
    pinned,
    fullScreenBelow = "md",
    style,
    ref,
    ...props
}: Omit<React.ComponentProps<typeof DialogPrimitive.DialogContent>, "children" | "ref"> & {
    ref?: React.Ref<HTMLDivElement>
    children?: React.ReactNode
    showCloseButton?: boolean
    overlayClassName?: string
    kind?: DialogKind
    size?: DialogSize
    fixedHeight?: boolean | string
    pinned?: boolean
    fullScreenBelow?: DialogBreakpoint | false
}) {
    const defaults = kinds[kind]
    const keep = fixedHeight ?? defaults.fixedHeight
    const fullScreen = useNarrowerThan(fullScreenBelow)
    const [surface, tallest, tall] = useSurface(!!keep && !fullScreen)
    const frame = React.useCallback(
        (node: HTMLDivElement | null) => {
            surface(node)
            if (typeof ref === "function") ref(node)
            else if (ref) ref.current = node
        },
        [surface, ref],
    )
    const { busy } = React.useContext(DialogStateContext)
    const least = {
        "--dialog-least": typeof keep === "string" ? keep : undefined,
        "--dialog-tallest": tallest ? `${tallest}px` : undefined,
    }
    return (
        <>
            <DialogOverlay className={overlayClassName} />
            <DialogPrimitive.DialogContent
                ref={frame}
                data-slot="dialog-content"
                data-dialog-frame=""
                data-kind={kind}
                data-size={size ?? defaults.size}
                data-pinned={(pinned ?? (defaults.pinned || tall)) && !fullScreen ? "" : undefined}
                data-full-screen={fullScreen ? "" : undefined}
                style={{ ...least, ...style } as React.CSSProperties}
                className={cn(
                    "rounded-xl border border-line bg-panel text-sm whitespace-normal text-ink shadow-float duration-180 ease-out outline-none *:not-data-slot:px-5 *:not-data-[slot=dialog-body]:shrink-0 data-full-screen:rounded-none data-full-screen:border-0 data-open:animate-in data-open:fade-in-0 data-closed:animate-out data-closed:fade-out-0 data-closed:fill-mode-forwards",
                    className,
                )}
                {...props}
            >
                {children}
                {showCloseButton && <CloseButton busy={busy} />}
            </DialogPrimitive.DialogContent>
        </>
    )
}

function DialogHeader({ className, ...props }: React.ComponentProps<"div">) {
    return (
        <div
            data-slot="dialog-header"
            className={cn(
                "flex flex-col gap-1 not-[.sr-only]:sticky not-[.sr-only]:top-0 not-[.sr-only]:z-10 not-[.sr-only]:border-b not-[.sr-only]:bg-panel not-[.sr-only]:px-5 not-[.sr-only]:pt-5 not-[.sr-only]:pb-4",
                className,
            )}
            {...props}
        />
    )
}

/** The one part of a dialog that scrolls. */
function DialogBody({ className, ...props }: React.ComponentProps<"div">) {
    const body = useBodyScroll()
    return (
        <div
            ref={body}
            data-slot="dialog-body"
            className={cn(
                "slim-scrollbar flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto overscroll-contain px-5 pt-0.5 pb-5",
                className,
            )}
            {...props}
        />
    )
}

/**
 * The actions at the bottom (R9: the large size, Cancel beside the one primary). While a dirty dialog asks whether to
 * drop its changes, the question takes their place.
 */
function DialogFooter({
    className,
    showCloseButton = false,
    children,
    ...props
}: React.ComponentProps<"div"> & {
    showCloseButton?: boolean
}) {
    const { asking, setAsking } = React.useContext(DialogStateContext)
    return (
        <div
            data-slot="dialog-footer"
            className={cn(
                "sticky bottom-0 z-10 mt-auto flex flex-col-reverse gap-2 border-t bg-panel px-5 py-4 *:data-[slot=button]:h-ctl-lg sm:flex-row sm:items-center sm:justify-end",
                className,
            )}
            {...props}
        >
            {asking ? <DiscardQuestion keep={() => setAsking(false)} /> : children}
            {!asking && showCloseButton && (
                <DialogPrimitive.DialogClose render={<Button variant="secondary" />}>
                    Close
                </DialogPrimitive.DialogClose>
            )}
        </div>
    )
}

/** The title: it wraps to two lines, and a longer one shows whole in a tooltip. */
function DialogTitle({
    className,
    ...props
}: React.ComponentProps<typeof DialogPrimitive.DialogTitle>) {
    const [ref, clamped] = useClamped<HTMLHeadingElement>()
    const title = (
        <DialogPrimitive.DialogTitle
            ref={ref}
            className={cn(
                "line-clamp-2 pr-8 font-heading text-lg/snug font-semibold text-ink",
                className,
            )}
            {...props}
        />
    )
    if (!clamped) return title
    return (
        <Tooltip>
            <TooltipTrigger render={title} />
            <TooltipContent>{props.children as React.ReactNode}</TooltipContent>
        </Tooltip>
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
export type { DialogKind, DialogSize }
