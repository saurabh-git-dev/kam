export type Source = "linear" | "jira" | "github" | "csv"
export type Typed = Partial<Record<"site" | "team" | "project" | "repository" | "api", string>>

/** The tracker the import form starts with: the one of the last import, else Linear. */
export const firstSource = (last?: { source: Source }): Source => last?.source ?? "linear"

/** What a field of the form starts with: what was typed for the last import, only for the same tracker. Tokens,
 *  emails and files are never kept, so they always start empty. */
export function typedBefore(
    last: { source: Source; inputs?: Typed } | undefined,
    source: Source,
    name: keyof Typed,
) {
    return last && last.source === source ? last.inputs?.[name] : undefined
}
