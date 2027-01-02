import type { Settings } from "@kam/api"
import { Badge, Button } from "@kam/ui"
import { backUpNowOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { dayOf, fullText, timeText, today } from "../../../../shared/lib/dates"
import { when } from "../../RestoreSteps"
import { useSettingsChange } from "../../hooks/useSettingsChange"
import { Failure } from "../Kit/Failure"
import { List, Row } from "../Kit/Lists"
import { failing, running, runState, type Run } from "./runs"

const timeOnly = (at: Date) => (dayOf(at) === today() ? timeText(at) : fullText(at))

const names = { database: "Database", files: "Files" }

function lines(run: Run, settings: Settings, on: boolean, every: number) {
    const all: string[] = []
    if (run.okAt)
        all.push(
            "Last backup " +
                when(run.okAt) +
                (run.detail && !failing(run) ? " · " + run.detail : ""),
        )
    else if (on) all.push("No backup yet")
    if (on && !running(run)) {
        const next = run.startedAt
            ? new Date(Date.parse(run.startedAt) + every * 3600e3)
            : new Date()
        all.push(next <= new Date() ? "Next one soon" : "Next around " + timeOnly(next))
    }
    if (!on)
        all.push(
            run.kind === "files" && !settings.fileStorage
                ? "This server keeps no files"
                : "Turned off",
        )
    return all.join(" · ")
}

export function Status({ runs, settings }: { runs: Run[]; settings: Settings }) {
    const now = useSettingsChange(backUpNowOptions())
    const on = { database: settings.databaseOn, files: settings.filesOn }
    const every = { database: settings.databaseEveryHours, files: settings.filesEveryHours }
    const busy = runs.some(running)
    // A refusal shows below as now.error, so it needs no handling here.
    const backUpNow = () =>
        Promise.all(
            runs.filter((run) => on[run.kind]).map((run) => now.mutateAsync({ kind: run.kind })),
        ).catch(() => undefined)
    return (
        <section aria-label="Status" className="grid gap-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h3 className="font-semibold">Status</h3>
                <Button
                    type="button"
                    disabled={busy || now.isPending || !(on.database || on.files)}
                    onClick={backUpNow}
                >
                    {busy ? "Backing up…" : "Back up now"}
                </Button>
            </div>
            <List label="Backups now">
                {runs.map((run) => (
                    <Row key={run.kind}>
                        <span className="min-w-0 flex-1">
                            {names[run.kind]}
                            <small className="block text-xs text-ink-faint">
                                {lines(run, settings, on[run.kind], every[run.kind])}
                            </small>
                            {failing(run) && (
                                <Failure
                                    doing={"Backing up the " + names[run.kind].toLowerCase()}
                                    at={run.finishedAt}
                                    error={run.error}
                                />
                            )}
                        </span>
                        <Badge variant={failing(run) ? "destructive" : "secondary"}>
                            {runState(run, on[run.kind])}
                        </Badge>
                    </Row>
                ))}
            </List>
            <ErrorText error={now.error} />
        </section>
    )
}
