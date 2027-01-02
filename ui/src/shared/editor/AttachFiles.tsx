import { Button, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { useRef } from "react"
import { Paperclip } from "@kam/ui/icons"

/** The paperclip under a text field, with the hidden file input it opens. */
export function AttachFiles({
    label,
    disabled,
    add,
}: {
    label: string
    disabled: boolean
    add: (files: Iterable<File>) => void
}) {
    const input = useRef<HTMLInputElement>(null)
    return (
        <>
            <Tooltip>
                <TooltipTrigger
                    render={
                        <Button
                            type="button"
                            variant="ghost"
                            size="icon-sm"
                            aria-label={"Attach files to " + label.toLowerCase()}
                            disabled={disabled}
                            onClick={() => input.current?.click()}
                        />
                    }
                >
                    <Paperclip size={15} />
                </TooltipTrigger>
                <TooltipContent>Attach files below the text</TooltipContent>
            </Tooltip>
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
