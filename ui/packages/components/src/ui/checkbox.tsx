"use client"

import * as React from "react"
import { CheckboxIndicator, Checkbox as CheckboxPrimitive } from "@ui-sdk/react/checkbox"
import { cn } from "../lib/utils"
import { CheckIcon, MinusIcon } from "lucide-react"

function Checkbox({ className, ...props }: React.ComponentProps<typeof CheckboxPrimitive>) {
    return (
        <CheckboxPrimitive
            className={cn(
                "peer relative flex size-4 shrink-0 items-center justify-center rounded-sm border border-line-strong bg-panel text-primary-ink focus-ring transition-colors duration-120 ease-out group-has-disabled/field:opacity-50 after:absolute after:-inset-x-3 after:-inset-y-2 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-bad data-indeterminate:border-primary data-indeterminate:bg-primary motion-reduce:transition-none data-checked:border-primary data-checked:bg-primary",
                className,
            )}
            {...props}
        >
            <CheckboxIndicator className="grid place-content-center text-current transition-none [&>svg]:size-3 [&>svg]:stroke-3">
                {(state) => (state.indeterminate ? <MinusIcon /> : <CheckIcon />)}
            </CheckboxIndicator>
        </CheckboxPrimitive>
    )
}

/** A checkbox of a form: its label on the right and a hint under the label. */
function CheckboxField({
    label,
    hint,
    className,
    onCheckedChange,
    ...props
}: Omit<React.ComponentProps<typeof CheckboxPrimitive>, "onCheckedChange"> & {
    label: React.ReactNode
    hint?: React.ReactNode
    onCheckedChange?: (checked: boolean) => void
}) {
    return (
        <label
            data-slot="checkbox-field"
            className={cn(
                "flex items-start gap-2.5 text-sm font-medium text-ink has-data-disabled:opacity-60",
                className,
            )}
        >
            <Checkbox
                className="mt-px"
                onCheckedChange={(checked) => onCheckedChange?.(checked === true)}
                {...props}
            />
            <span className="min-w-0">
                {label}
                {hint && (
                    <span className="mt-0.5 block text-xs font-normal text-ink-faint">{hint}</span>
                )}
            </span>
        </label>
    )
}

export { Checkbox, CheckboxField }
