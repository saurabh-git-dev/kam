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
                    className="absolute top-1/2 left-1/2 size-1.5 -translate-1/2 rounded-full bg-primary-ink"
                    aria-hidden
                />
            </RadioIndicator>
        </Radio>
    )
}

/** A choice shown as a card: an icon, a label and one line about it. The chosen card takes the accent. */
function RadioCard({
    icon,
    label,
    hint,
    className,
    ...props
}: Omit<React.ComponentProps<typeof Radio>, "children"> & {
    icon?: React.ReactNode
    label: React.ReactNode
    hint?: React.ReactNode
}) {
    return (
        <Radio
            data-slot="radio-card"
            className={cn(
                "group/radio-card flex w-full items-start gap-3 rounded-lg border border-line bg-panel p-3 text-left focus-ring transition-colors duration-120 ease-out hover:bg-hover disabled:cursor-not-allowed disabled:opacity-50 motion-reduce:transition-none data-checked:border-primary data-checked:bg-primary-soft data-checked:hover:bg-primary-soft",
                className,
            )}
            {...props}
        >
            {icon && (
                <span className="mt-px text-ink-faint group-data-checked/radio-card:text-primary-text [&_svg]:size-4">
                    {icon}
                </span>
            )}
            <span className="min-w-0">
                <span className="block text-sm font-medium text-ink">{label}</span>
                {hint && <span className="mt-0.5 block text-xs text-ink-soft">{hint}</span>}
            </span>
        </Radio>
    )
}

export { RadioCard, RadioGroup, RadioGroupItem }
