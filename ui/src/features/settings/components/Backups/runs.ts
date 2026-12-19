import type { BackupRun, Settings, SettingsInput } from "@kam/api"
import type { Storage } from "./StorageFields"

// What the parts of the backups page read from the settings and the runs.

export type Run = BackupRun

export const running = (run: Run) =>
    !!run.requestedAt || (!!run.startedAt && (!run.finishedAt || run.finishedAt < run.startedAt))

export const failing = (run: Run) => !!run.error && !running(run)

/** How a kind of backup is now, in one word. */
export function runState(run: Run, on: boolean) {
    if (running(run)) return "Running"
    if (failing(run)) return "Failing"
    return on ? "On" : "Off"
}

/** The body that saves the settings as they are, with some parts changed. */
export const saving = (
    saved: Settings,
    change: Partial<Omit<Settings, "database" | "files">> & {
        database?: Storage | null
        files?: Storage | null
        passphrase?: string
    },
) => {
    const next = { ...saved, passphrase: "", ...change }
    return { ...next, files: next.filesSameStorage ? null : next.files } as SettingsInput
}
