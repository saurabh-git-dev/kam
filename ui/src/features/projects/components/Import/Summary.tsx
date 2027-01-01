import { dateText, fullText } from "../../../../shared/lib/dates"
import { SkippedNotes } from "./SkippedNotes"
import { plural, type Run } from "./types"

function outcome(run: Run, name: string) {
    if (run.phase === "done")
        return `From ${name}: ${plural(run.created, "item")} added, ${run.updated} updated.`
    if (run.phase === "failed") return `From ${name}: it did not finish.`
    return `From ${name}: stopped after ${run.created} added and ${run.updated} updated.`
}

export function Summary({ run }: { run: Run }) {
    const at = run.finishedAt ?? run.startedAt
    const left = (run.preview?.people ?? [])
        .filter((one) => !one.member && one.items > 0)
        .map((one) => one.name)
    return (
        <div className="grid max-w-2xl gap-2 rounded-xl border border-line bg-panel p-4">
            <h3 className="text-base font-semibold">Last import</h3>
            <p className="text-sm">
                {outcome(run, run.label || "another tracker")}{" "}
                <span className="text-muted">
                    {run.startedBy},{" "}
                    <time dateTime={at} title={fullText(at)}>
                        {dateText(at)}
                    </time>
                </span>
            </p>
            {run.error && (
                <p role={run.phase === "failed" ? "alert" : undefined} className="text-sm">
                    {run.error}
                </p>
            )}
            {left.length > 0 && (
                <p className="text-sm">
                    <span className="font-medium">Not found here by name or email: </span>
                    <span className="text-muted">{left.join(", ")}</span>
                </p>
            )}
            <SkippedNotes skipped={run.skipped} />
        </div>
    )
}
