"use client"

import * as React from "react"
import { CheckboxIndicator, Checkbox as CheckboxPrimitive } from "@ui-sdk/react/checkbox"
import { cn } from "../lib/utils"
import { CheckIcon } from "lucide-react"

function Checkbox({ className, ...props }: React.ComponentProps<typeof CheckboxPrimitive>) {
    return (
        <CheckboxPrimitive
            className={cn(
                "peer relative flex size-4 shrink-0 items-center justify-center rounded-sm border border-line-strong bg-panel text-primary-foreground focus-ring transition-colors duration-120 ease-out group-has-disabled/field:opacity-50 after:absolute after:-inset-x-3 after:-inset-y-2 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-bad data-indeterminate:border-primary data-indeterminate:bg-primary motion-reduce:transition-none data-checked:border-primary data-checked:bg-primary",
                className,
            )}
            {...props}
        >
            <CheckboxIndicator className="grid place-content-center text-current transition-none [&>svg]:size-3 [&>svg]:stroke-3">
                <CheckIcon />
            </CheckboxIndicator>
        </CheckboxPrimitive>
    )
}

export { Checkbox }
