import type { BackupRun, Settings, SettingsInput } from "@kam/api"
import type { Storage } from "./StorageFields"

export type Run = BackupRun

export const running = (run: Run) =>
    !!run.requestedAt || (!!run.startedAt && (!run.finishedAt || run.finishedAt < run.startedAt))

export const failing = (run: Run) => !!run.error && !running(run)

export function runState(run: Run, on: boolean) {
    if (running(run)) return "Running"
    if (failing(run)) return "Failing"
    return on ? "On" : "Off"
}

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
