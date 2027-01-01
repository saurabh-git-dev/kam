import type { Choices, ImportRun, ImportsPreview, ListImportsAnswer } from "@kam/api"
import type { Source } from "../../importForm"

export type Run = Omit<ImportRun, "phase" | "startedAt"> & {
    phase: "fetching" | "mapping" | "importing" | "done" | "failed" | "stopped"
    startedAt: string
}
export type Preview = ImportsPreview
export type { Choices }
export type Member = ListImportsAnswer["members"][number]
export type State = ListImportsAnswer["states"][number]
export type Imports = Omit<ListImportsAnswer, "runs"> & { runs: Run[] }

export const sources: { id: Source; text: string }[] = [
    { id: "linear", text: "Linear" },
    { id: "jira", text: "Jira" },
    { id: "github", text: "GitHub Issues" },
    { id: "file", text: "A file (Trello, Asana, CSV)" },
]

export const running = (run?: { phase: string }) =>
    !!run && ["fetching", "mapping", "importing"].includes(run.phase)

export const plural = (n: number, word: string) => n + " " + word + (n === 1 ? "" : "s")
