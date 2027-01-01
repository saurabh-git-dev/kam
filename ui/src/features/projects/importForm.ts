/** What the form offers. A file goes to the importer that reads it, so a run's source can be another word. */
export type Source = "linear" | "jira" | "github" | "file"
type Last = { source: string; inputs?: Typed }
export type Typed = Partial<Record<"site" | "team" | "project" | "repository" | "api", string>>

const trackers: string[] = ["linear", "jira", "github"] satisfies Source[]

const sourceOf = (last: Last): Source =>
    trackers.includes(last.source) ? (last.source as Source) : "file"

export const firstSource = (last?: Last): Source => (last ? sourceOf(last) : "linear")

/** What a field of the form starts with: what was typed for the last import, only for the same tracker. Tokens,
 *  emails and files are never kept, so they always start empty. */
export function typedBefore(last: Last | undefined, source: Source, name: keyof Typed) {
    return last && sourceOf(last) === source ? last.inputs?.[name] : undefined
}
