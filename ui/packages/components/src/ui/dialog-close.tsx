import * as DialogPrimitive from "@ui-sdk/react/dialog"
import { XIcon } from "lucide-react"

import { Button } from "./button"
import { IconButton } from "./icon-button"
import { Tooltip, TooltipContent, TooltipTrigger } from "./tooltip"

/** The ✕ at the top right. While the dialog saves it is off, and says why. */
function CloseButton({ busy }: { busy: boolean }) {
    const button = (
        <DialogPrimitive.DialogClose
            disabled={busy}
            render={
                <IconButton
                    label="Close"
                    variant="ghost"
                    size="sm"
                    data-dialog-close={busy ? undefined : ""}
                    className={busy ? undefined : "absolute top-4.5 right-4 z-20"}
                />
            }
        >
            <XIcon />
        </DialogPrimitive.DialogClose>
    )
    if (!busy) return button
    return (
        <Tooltip>
            <TooltipTrigger
                render={<span data-dialog-close="" className="absolute top-4.5 right-4 z-20" />}
            >
                {button}
            </TooltipTrigger>
            <TooltipContent>Wait until it has saved</TooltipContent>
        </Tooltip>
    )
}

/** In a dirty dialog's footer, in place of its actions: keep editing, or close and drop the changes. */
function DiscardQuestion({ keep }: { keep: () => void }) {
    return (
        <div role="alert" className="contents">
            <span className="mr-auto text-sm font-medium">Discard changes?</span>
            <Button variant="secondary" autoFocus onClick={keep}>
                Keep editing
            </Button>
            <DialogPrimitive.DialogClose render={<Button variant="danger" />}>
                Discard
            </DialogPrimitive.DialogClose>
        </div>
    )
}

export { CloseButton, DiscardQuestion }
