import * as React from "react"
import { Switch as SwitchPrimitive, SwitchThumb } from "@ui-sdk/react/switch"
import { cn } from "../lib/utils"

function Switch({
    className,
    size = "default",
    ...props
}: React.ComponentProps<typeof SwitchPrimitive> & {
    size?: "sm" | "default"
}) {
    return (
        <SwitchPrimitive
            data-size={size}
            className={cn(
                "peer group/switch relative inline-flex shrink-0 items-center rounded-full p-0.5 focus-ring transition-colors duration-120 ease-out after:absolute after:-inset-x-3 after:-inset-y-2 data-[size=default]:h-4 data-[size=default]:w-7 data-[size=sm]:h-3.5 data-[size=sm]:w-6 motion-reduce:transition-none data-checked:bg-primary data-unchecked:bg-line-strong aria-invalid:data-unchecked:bg-bad data-disabled:cursor-not-allowed data-disabled:opacity-50",
                className,
            )}
            {...props}
        >
            <SwitchThumb className="pointer-events-none block rounded-full bg-bg shadow-raised transition-transform duration-120 ease-out group-data-[size=default]/switch:size-3 group-data-[size=sm]/switch:size-2.5 motion-reduce:transition-none data-checked:translate-x-full data-unchecked:translate-x-0" />
        </SwitchPrimitive>
    )
}

export { Switch }
