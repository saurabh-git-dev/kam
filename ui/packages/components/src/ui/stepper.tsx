import * as React from "react"
import { CheckIcon } from "lucide-react"
import { cn } from "../lib/utils"

const circle =
    "grid size-6 shrink-0 place-items-center rounded-full border text-xs font-semibold tabular-nums transition-colors duration-120 ease-out motion-reduce:transition-none data-[state=current]:border-primary data-[state=current]:bg-primary data-[state=current]:text-primary-ink data-[state=done]:border-primary data-[state=done]:text-primary-text data-[state=later]:border-line-strong data-[state=later]:text-ink-faint"

/**
 * The steps of a create flow, under a dialog's title: numbered circles joined by a line. A done step shows a check
 * and can be clicked to go back to it, as can any step up to `reached`; later ones wait.
 */
function Stepper({
    steps,
    current,
    reached = current,
    onStep,
    className,
}: {
    steps: readonly string[]
    current: number
    /** The furthest step that may be opened. */
    reached?: number
    onStep?: (step: number) => void
    className?: string
}) {
    return (
        <ol
            aria-label="Steps"
            data-slot="stepper"
            className={cn("flex items-center gap-2", className)}
        >
            {steps.map((name, i) => {
                let state = "later"
                if (i === current) state = "current"
                else if (i < current) state = "done"
                const open = !!onStep && i !== current && i <= reached
                return (
                    <li key={name} className="flex min-w-0 items-center gap-2 not-last:flex-1">
                        <button
                            type="button"
                            aria-current={i === current ? "step" : undefined}
                            disabled={!open}
                            onClick={() => onStep?.(i)}
                            className="flex min-w-0 items-center gap-2 rounded-md text-sm font-medium focus-ring enabled:hover:text-ink disabled:cursor-default disabled:opacity-100"
                        >
                            <span data-state={state} className={circle}>
                                {state === "done" ? (
                                    <CheckIcon className="size-3.5" strokeWidth={3} aria-hidden />
                                ) : (
                                    i + 1
                                )}
                            </span>
                            <span
                                className={cn(
                                    "truncate",
                                    state === "later" ? "text-ink-faint" : "text-ink",
                                )}
                            >
                                {name}
                            </span>
                        </button>
                        {i < steps.length - 1 && (
                            <span
                                aria-hidden
                                className={cn(
                                    "h-px min-w-4 flex-1",
                                    i < current ? "bg-primary" : "bg-line-strong",
                                )}
                            />
                        )}
                    </li>
                )
            })}
        </ol>
    )
}

export { Stepper }
