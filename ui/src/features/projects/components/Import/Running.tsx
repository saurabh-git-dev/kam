import { Button, Progress } from "@kam/ui"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useImportRun } from "../../hooks/useImports"
import { plural, type Run } from "./types"

export function Running({ projectKey, run }: { projectKey: string; run: Run }) {
    const { stop } = useImportRun(projectKey)
    const name = run.label || "the other tracker"
    const importing = run.phase === "importing"
    return (
        <div className="grid max-w-xl gap-4" aria-live="polite">
            <Progress
                value={importing && run.found ? Math.round((100 * run.done) / run.found) : null}
            >
                <span className="text-sm">
                    {importing
                        ? `Importing from ${name}: ${run.done} of ${run.found}`
                        : `Reading ${name}${run.found ? `: ${plural(run.found, "item")} so far` : "…"}`}
                </span>
            </Progress>
            <p className="text-sm text-ink-faint">
                You can leave this page; the import goes on.{" "}
                {importing && "Items brought over stay if you stop it."}
            </p>
            <ErrorText error={stop.error} />
            <Button
                variant="outline"
                className="w-fit"
                disabled={stop.isPending || run.stopAsked}
                onClick={() => stop.mutate(run.id)}
            >
                {run.stopAsked ? "Stopping…" : "Stop"}
            </Button>
        </div>
    )
}
