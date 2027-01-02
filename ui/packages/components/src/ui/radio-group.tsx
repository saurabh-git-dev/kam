"use client"

import * as React from "react"
import { Radio, RadioGroup as RadioGroupPrimitive, RadioIndicator } from "@ui-sdk/react/radio"
import { cn } from "../lib/utils"

function RadioGroup({ className, ...props }: React.ComponentProps<typeof RadioGroupPrimitive>) {
    return <RadioGroupPrimitive className={cn("grid w-full gap-2", className)} {...props} />
}

function RadioGroupItem({ className, ...props }: React.ComponentProps<typeof Radio>) {
    return (
        <Radio
            className={cn(
                "group/radio-group-item peer relative flex aspect-square size-4 shrink-0 rounded-full border border-line-strong bg-panel focus-ring transition-colors duration-120 ease-out after:absolute after:-inset-x-3 after:-inset-y-2 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-bad motion-reduce:transition-none data-checked:border-primary data-checked:bg-primary",
                className,
            )}
            {...props}
        >
            <RadioIndicator className="flex size-4 items-center justify-center">
                <span
                    className="absolute top-1/2 left-1/2 size-1.5 -translate-1/2 rounded-full bg-primary-foreground"
                    aria-hidden
                />
            </RadioIndicator>
        </Radio>
    )
}

export { RadioGroup, RadioGroupItem }
