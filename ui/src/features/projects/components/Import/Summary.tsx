import { dateText, fullText } from "../../../../shared/lib/dates"
import { plural, type Run } from "./types"

function outcome(run: Run, name: string) {
    if (run.phase === "done")
        return `From ${name}: ${plural(run.created, "item")} added, ${run.updated} updated.`
    if (run.phase === "failed") return `From ${name}: it did not finish.`
    return `From ${name}: stopped after ${run.created} added and ${run.updated} updated.`
}

/** What the last import did, and what it left out. */
export function Summary({ run }: { run: Run }) {
    const at = run.finishedAt ?? run.startedAt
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
            {run.peopleMissing.length > 0 && (
                <p className="text-sm">
                    <span className="font-medium">Left unassigned, not found here: </span>
                    <span className="text-muted">{run.peopleMissing.join(", ")}</span>
                </p>
            )}
            {run.skipped.length > 0 && (
                <details>
                    <summary className="cursor-pointer text-sm">
                        {plural(run.skipped.length, "note")} on what was left out
                    </summary>
                    <ul className="mt-2 grid gap-1 text-sm">
                        {run.skipped.map((one, index) => (
                            <li key={index}>
                                <span className="font-medium">{one.key}</span>{" "}
                                <span className="text-muted">{one.reason}</span>
                            </li>
                        ))}
                    </ul>
                </details>
            )}
        </div>
    )
}
