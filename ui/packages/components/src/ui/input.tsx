import * as React from "react"
import { Input as InputPrimitive } from "@ui-sdk/react/input"
import { cn } from "../lib/utils"

function Input({ className, type, ...props }: React.ComponentProps<typeof InputPrimitive>) {
    return (
        <InputPrimitive
            type={type}
            className={cn(
                "h-ctl w-full min-w-0 rounded-lg border border-line-strong bg-panel px-2.5 text-sm text-ink focus-ring transition-[border-color,box-shadow] duration-120 ease-out outline-none file:inline-flex file:h-6 file:border-0 file:bg-transparent file:text-sm file:font-medium file:text-ink placeholder:text-ink-faint focus-visible:border-primary disabled:cursor-not-allowed disabled:bg-sub disabled:opacity-50 aria-invalid:border-bad motion-reduce:transition-none",
                className,
            )}
            {...props}
        />
    )
}

export { Input }
