import { Button, NativeSelect, NativeSelectOption, Progress } from "@kam/ui"
import { useState } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useImportRun } from "../../hooks/useImports"
import { plural, type Run, type State } from "./types"

/** Progress, or the status mapping the import waits for. */
export function Running({
    projectKey,
    run,
    states,
}: {
    projectKey: string
    run: Run
    states: State[]
}) {
    const { stop, confirm } = useImportRun(projectKey)
    const name = run.label || "the other tracker"
    if (run.phase === "mapping")
        return <Mapping run={run} name={name} states={states} stop={stop} confirm={confirm} />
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
            <p className="text-sm text-muted">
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

type Actions = ReturnType<typeof useImportRun>

/** Which status each status of the other tracker gets here, before anything is imported. */
function Mapping({
    run,
    name,
    states,
    stop,
    confirm,
}: { run: Run; name: string; states: State[] } & Actions) {
    const [mapping, setMapping] = useState<Record<string, string>>(() =>
        Object.fromEntries(run.statuses.map((one) => [one.name, one.state])),
    )
    const busy = confirm.isPending || stop.isPending
    return (
        <div className="grid max-w-2xl gap-5">
            <div>
                <h3 className="text-base font-semibold">
                    Found {plural(run.found, "item")} in {name}
                </h3>
                <p className="text-sm text-muted">
                    Choose the status each one gets here. Items brought over before are updated, not
                    added twice.
                </p>
            </div>
            {run.found > 0 && (
                <table className="w-full text-sm">
                    <thead>
                        <tr className="text-left text-muted">
                            <th className="py-1 font-normal">In {name}</th>
                            <th className="py-1 font-normal">In this project</th>
                        </tr>
                    </thead>
                    <tbody>
                        {run.statuses.map((one) => (
                            <tr key={one.name} className="border-t border-line">
                                <td className="py-2 pr-4">
                                    {one.name} <span className="text-muted">({one.count})</span>
                                </td>
                                <td className="py-2">
                                    <NativeSelect
                                        aria-label={"Status for " + one.name}
                                        value={mapping[one.name] ?? one.state}
                                        onChange={(event) =>
                                            setMapping({
                                                ...mapping,
                                                [one.name]: event.target.value,
                                            })
                                        }
                                    >
                                        {states.map((state) => (
                                            <NativeSelectOption key={state.id} value={state.id}>
                                                {state.name}
                                            </NativeSelectOption>
                                        ))}
                                    </NativeSelect>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}
            {run.peopleMissing.length > 0 && (
                <p className="text-sm">
                    <span className="font-medium">
                        Not found in this project, so left unassigned:{" "}
                    </span>
                    <span className="text-muted">{run.peopleMissing.join(", ")}</span>
                </p>
            )}
            {run.columns && (
                <p className="text-sm text-muted">
                    Columns used: {Object.values(run.columns.used).join(", ")}.
                    {run.columns.unused?.length
                        ? " Left out: " + run.columns.unused.join(", ") + "."
                        : ""}
                </p>
            )}
            <ErrorText error={confirm.error ?? stop.error} />
            <div className="flex flex-wrap items-center gap-3">
                {run.found > 0 && (
                    <Button
                        disabled={busy}
                        onClick={() => confirm.mutate({ id: run.id, body: { mapping } })}
                    >
                        Import {plural(run.found, "item")}
                    </Button>
                )}
                <Button variant="outline" disabled={busy} onClick={() => stop.mutate(run.id)}>
                    {run.found > 0 ? "Cancel" : "Close"}
                </Button>
            </div>
        </div>
    )
}
