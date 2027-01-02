import { Button } from "@kam/ui"
import { Sparkles } from "@kam/ui/icons"
import { ErrorText } from "../../../../../shared/components/ErrorText"
import { useImportReview, type ImportReview } from "../../../hooks/useImportReview"
import { usePilotStatus } from "../../../../pilot/usePilotStatus"
import { SkippedNotes } from "../SkippedNotes"
import { plural, type Member, type Preview, type Run, type State } from "../types"
import { Columns, DateOrder } from "./Columns"
import { People } from "./People"
import { Sample } from "./Sample"
import { Statuses } from "./Statuses"

/** What the import found, for the person to check before anything is added. */
export function Review({
    workspace,
    projectKey,
    run,
    preview,
    states,
    members,
}: {
    workspace: string
    projectKey: string
    run: Run
    preview: Preview
    states: State[]
    members: Member[]
}) {
    const review = useImportReview(projectKey, run, preview)
    const pilot = usePilotStatus(workspace).data
    const pilotReady =
        !!pilot?.enabled &&
        pilot.projects.some((one) => one.key === projectKey && one.mode !== "off")
    const { stop, confirm, save, suggest, reading } = review
    const busy = confirm.isPending || stop.isPending || run.stopAsked
    return (
        <div className="grid max-w-2xl gap-6">
            <div className="grid gap-3">
                <div aria-live="polite">
                    <h3 className="text-base font-semibold">
                        Found {plural(run.found, "item")} in {run.label || "the other tracker"}
                    </h3>
                    <p className="text-sm text-ink-faint">{state(run, preview, review)}</p>
                </div>
                <div className="flex flex-wrap items-center gap-3">
                    {run.found > 0 && (
                        <Button
                            disabled={busy || reading || suggest.isPending}
                            onClick={review.start}
                        >
                            Import {plural(run.found, "item")}
                        </Button>
                    )}
                    {pilotReady && somethingOpen(preview, review) && (
                        <Button
                            variant="outline"
                            disabled={busy || reading || suggest.isPending}
                            onClick={() => suggest.mutate(run.id)}
                        >
                            <Sparkles className="text-primary-text" aria-hidden />
                            {suggest.isPending ? "Matching…" : "Match with Pilot"}
                        </Button>
                    )}
                    <Button variant="ghost" disabled={busy} onClick={() => stop.mutate(run.id)}>
                        Cancel
                    </Button>
                </div>
                {review.byPilot.size > 0 && (
                    <p role="status" className="text-sm text-ink-faint">
                        Pilot filled in what is marked Pilot below. Check it before you import.
                    </p>
                )}
                {review.foundNothing && (
                    <p role="status" className="text-sm text-ink-faint">
                        Pilot found nothing it was sure of.
                    </p>
                )}
                <ErrorText error={confirm.error ?? suggest.error ?? stop.error} />
                {save.error && (
                    <div className="flex flex-wrap items-center gap-2">
                        <ErrorText error={save.error} />
                        <Button variant="link" className="h-auto p-0" onClick={review.saveAgain}>
                            Try again
                        </Button>
                    </div>
                )}
            </div>
            {preview.table && <Columns table={preview.table} review={review} />}
            {preview.table?.datesOpen && <DateOrder review={review} />}
            <Statuses preview={preview} states={states} review={review} />
            <People preview={preview} members={members} review={review} />
            <Sample preview={preview} states={states} members={members} review={review} />
            <SkippedNotes skipped={run.skipped} />
        </div>
    )
}

function state(run: Run, preview: Preview, review: ImportReview) {
    if (review.reading) return "Reading the file again with what you chose…"
    if (preview.table && !review.columns.title) return "Choose the column with the title first."
    if (!run.found) return "There is nothing to import."
    if (!preview.known) return "Nothing is added until you import."
    return `${preview.new} new. ${preview.known} came with an earlier import and will be updated.`
}

/** Whether the rules left something that nobody has chosen yet. */
function somethingOpen(preview: Preview, review: ImportReview) {
    return (
        preview.statuses.some((one) => one.guessed && !(one.name in review.statuses)) ||
        preview.people.some((one) => !one.member && !(one.name in review.people)) ||
        (!!preview.table?.datesOpen && review.dayFirst === null) ||
        !!preview.table?.columns.some((one) => !one.field)
    )
}
