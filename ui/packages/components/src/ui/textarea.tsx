import * as React from "react"
import { cn } from "../lib/utils"

function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
    return (
        <textarea
            data-slot="textarea"
            className={cn(
                "flex field-sizing-content min-h-16 w-full rounded-lg border border-line-strong bg-panel px-2.5 py-2 text-sm text-ink focus-ring transition-[border-color,box-shadow] duration-120 ease-out outline-none placeholder:text-ink-faint focus-visible:border-primary disabled:cursor-not-allowed disabled:bg-sub disabled:opacity-50 aria-invalid:border-bad motion-reduce:transition-none",
                className,
            )}
            {...props}
        />
    )
}

export { Textarea }
