import { cn, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { states, type State } from "./states"

/** The mark of a state, with its words for whoever points at it or can't see it. */
export function SubState({
    state,
    size = 14,
    className,
}: {
    state: State
    size?: number
    className?: string
}) {
    const { Icon, label, color } = states[state]
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <span
                        role="img"
                        aria-label={label}
                        className={cn("inline-flex shrink-0", color, className)}
                    />
                }
            >
                <Icon
                    size={size}
                    aria-hidden
                    className={
                        state === "working" ? "animate-spin motion-reduce:animate-none" : undefined
                    }
                />
            </TooltipTrigger>
            <TooltipContent>{label}</TooltipContent>
        </Tooltip>
    )
}
