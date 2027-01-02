import { Button, cn, Spinner, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Paperclip, SendPlane, X } from "@kam/ui/icons"
import type { ReactNode, RefObject } from "react"
import { keysText } from "../keyboard/keys"

// As small as a row of text, with a finger-sized target around it on a touch screen.
const cornerLook =
    "relative size-7.5 rounded-lg pointer-coarse:min-h-0 pointer-coarse:min-w-0 pointer-coarse:after:absolute pointer-coarse:after:-inset-1.5"

/** Sends a comment box: kam's paper plane in its bottom corner, grey while there is nothing to send. */
export function SendButton({
    label,
    icon = <SendPlane size={16} />,
    busy,
    disabled,
}: {
    label: string
    icon?: ReactNode
    busy: boolean
    disabled: boolean
}) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <Button
                        type="submit"
                        size="icon-sm"
                        // oxlint-disable-next-line better-tailwindcss/no-unknown-classes -- its colours are in comment-box.css
                        className={cn(cornerLook, "send-button")}
                        aria-label={label}
                        disabled={disabled}
                        aria-busy={busy}
                    />
                }
            >
                {busy ? <Spinner className="size-3.5" /> : icon}
            </TooltipTrigger>
            <TooltipContent>{label + " · " + keysText("mod+enter")}</TooltipContent>
        </Tooltip>
    )
}

export function CancelButton({ busy, cancel }: { busy: boolean; cancel: () => void }) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <Button
                        type="button"
                        variant="ghost"
                        size="icon-sm"
                        className={cornerLook}
                        aria-label="Cancel"
                        disabled={busy}
                        onClick={cancel}
                    />
                }
            >
                <X size={15} />
            </TooltipTrigger>
            <TooltipContent>Cancel</TooltipContent>
        </Tooltip>
    )
}

/** Where files to attach below the text are picked; `button` opens it from the row under a Markdown box. */
export function FilePicker({
    input,
    label,
    busy,
    button,
    add,
}: {
    input: RefObject<HTMLInputElement | null>
    label: string
    busy: boolean
    button: boolean
    add: (files: Iterable<File>) => void
}) {
    return (
        <>
            {button && (
                <Tooltip>
                    <TooltipTrigger
                        render={
                            <Button
                                type="button"
                                variant="ghost"
                                size="icon-sm"
                                aria-label={"Attach files to " + label.toLowerCase()}
                                disabled={busy}
                                onClick={() => input.current?.click()}
                            />
                        }
                    >
                        <Paperclip size={15} />
                    </TooltipTrigger>
                    <TooltipContent>Attach files below the text</TooltipContent>
                </Tooltip>
            )}
            <input
                ref={input}
                type="file"
                hidden
                multiple
                aria-label={"Files for " + label.toLowerCase()}
                onChange={(event) => {
                    add(event.target.files ?? [])
                    event.target.value = ""
                }}
            />
        </>
    )
}

/** The row under a Markdown box: attach, what is happening, then Cancel and the button that saves. */
export function FormRow({
    picker,
    status,
    busy,
    disabled,
    cancel,
    submit,
}: {
    picker: ReactNode
    status: ReactNode
    busy: boolean
    disabled: boolean
    cancel?: () => void
    submit: ReactNode
}) {
    return (
        <div className="mt-2 flex items-center justify-between gap-2">
            <span className="flex items-center gap-2">
                {picker}
                <small className="text-ink-faint" role="status">
                    {status || (
                        <span className="not-can-hover:hidden max-md:hidden">
                            {keysText("mod+enter")}
                        </span>
                    )}
                </small>
            </span>
            <span className="flex gap-2">
                {cancel && (
                    <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        disabled={busy}
                        onClick={cancel}
                    >
                        Cancel
                    </Button>
                )}
                <Button type="submit" disabled={disabled} size="sm" aria-busy={busy}>
                    {busy && <Spinner className="size-3.5" />}
                    {submit}
                </Button>
            </span>
        </div>
    )
}
