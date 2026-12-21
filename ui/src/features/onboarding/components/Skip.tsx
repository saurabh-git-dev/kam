import { Button } from "@kam/ui"
import { ErrorText } from "../../../shared/components/ErrorText"
import type { StepProps } from "../hooks/useSetupStep"

export function Skip({ steps }: StepProps) {
    return (
        // Closer to the main action than the other parts of the page.
        <div className="-mt-2 grid gap-2">
            {!steps.last && (
                <Button
                    variant="outline"
                    size="lg"
                    className="w-full"
                    disabled={steps.busy}
                    onClick={steps.next}
                >
                    Skip this step
                </Button>
            )}
            <Button
                variant={steps.last ? "outline" : "ghost"}
                size="lg"
                className="w-full"
                disabled={steps.busy}
                onClick={steps.leave}
            >
                Skip and go to dashboard
            </Button>
            <ErrorText error={steps.error} />
        </div>
    )
}

/** The page's main action once its work is done. */
export function Next({ steps, children }: StepProps & { children: string }) {
    return (
        <div className="grid gap-2">
            <Button size="lg" className="w-full" disabled={steps.busy} onClick={steps.next}>
                {children}
            </Button>
            <ErrorText error={steps.error} />
        </div>
    )
}
