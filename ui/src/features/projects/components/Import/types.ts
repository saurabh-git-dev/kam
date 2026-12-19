import type { Source, Typed } from "../../importForm"

type Choice = { name: string; kind: string; count: number; state: string }
export type Run = {
    id: string
    source: Source
    label: string
    phase: "fetching" | "mapping" | "importing" | "done" | "failed" | "stopped"
    found: number
    done: number
    created: number
    updated: number
    statuses: Choice[]
    peopleMissing: string[]
    skipped: { key: string; reason: string }[]
    columns: { used: Record<string, string>; unused: string[] | null } | null
    error: string
    stopAsked: boolean
    startedAt: string
    finishedAt: string | null
    startedBy: string
    /** What was typed for this import apart from secrets, to fill in the next one. */
    inputs: Typed
}
export type State = { id: string; name: string; stateGroup: string }
export type Imports = { runs: Run[]; states: State[]; canImport: boolean }

export const sources: [Source, string][] = [
    ["linear", "Linear"],
    ["jira", "Jira"],
    ["github", "GitHub Issues"],
    ["csv", "CSV file"],
]

export const running = (run?: { phase: string }) =>
    !!run && ["fetching", "mapping", "importing"].includes(run.phase)

export const plural = (n: number, word: string) => n + " " + word + (n === 1 ? "" : "s")
