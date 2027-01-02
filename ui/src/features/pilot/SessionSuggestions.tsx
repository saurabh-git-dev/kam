import type { ShownAction } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { Button, Spinner } from "@kam/ui"
import { listActionsOptions } from "../../shared/api/hooks/pilot"
import { ErrorText } from "../../shared/components/ErrorText"
import { useSuggestions } from "./hooks/useSuggestions"
import { SuggestionRow } from "./SuggestionRow"

/** One plan block for each answer of the session. */
export function SessionSuggestions({ workspace, chat }: { workspace: string; chat: string }) {
    const all = useQuery(listActionsOptions(workspace, chat))
    const plans = new Map<string, ShownAction[]>()
    for (const row of all.data ?? []) {
        const plan = String(row.request ?? row.call)
        plans.set(plan, [...(plans.get(plan) ?? []), row])
    }
    return [...plans.values()].map((rows) => (
        <Suggestions
            key={rows[0].id}
            workspace={workspace}
            chat={chat}
            calls={[...new Set(rows.map((row) => row.call))]}
        />
    ))
}

/** The plan of one answer: every action its calls made, drawn from what kam stored, which is exactly what Apply saves. */
export function Suggestions({
    workspace,
    chat,
    calls,
}: {
    workspace: string
    chat: string
    calls: string[]
}) {
    const { all, rows, ticked, problems, offers, forget, decide, tick, decideOn } = useSuggestions(
        workspace,
        chat,
        calls,
    )
    const open = rows.filter((row) => row.status === "open" && ticked(row).length)
    if (all.error) return <ErrorText error={all.error} />
    if (!rows.length)
        return (
            <p className="text-sm text-ink-faint" role="status">
                {all.isFetching
                    ? "Loading suggestions…"
                    : "These suggestions are no longer available."}
            </p>
        )
    const isNew = rows.every((row) => row.new)
    const title =
        isNew && new Set(rows.map((row) => row.project)).size === 1
            ? "New work in " + rows[0].projectName
            : rows.some((row) => row.new)
              ? "Pilot's plan"
              : "Suggested changes"
    return (
        <section
            className="grid w-full gap-2.5 rounded-xl border border-line bg-panel px-3.5 py-3 text-[13px]"
            aria-label="Suggestions"
        >
            <header className="flex flex-wrap items-center justify-between gap-x-2.5 gap-y-1.5">
                <h3 className="font-semibold">{title}</h3>
                {open.length > 1 && (
                    <Button
                        size="sm"
                        variant="outline"
                        disabled={decide.isPending}
                        onClick={() =>
                            decideOn(
                                "apply",
                                open.map((row) => row.id),
                            )
                        }
                    >
                        {decide.isPending && <Spinner aria-hidden />}
                        {(isNew ? "Create all " : "Apply all ") + open.length}
                    </Button>
                )}
            </header>
            <ul>
                {rows.map((row) => (
                    <SuggestionRow
                        key={row.id}
                        suggestion={row}
                        workspace={workspace}
                        chat={chat}
                        problem={problems[row.id]}
                        offer={offers[row.id]}
                        forget={() => forget([row.id])}
                        busy={decide.isPending}
                        ticked={ticked(row)}
                        tick={(index) => tick(row, index)}
                        decide={decideOn}
                    />
                ))}
            </ul>
            <ErrorText error={decide.error} />
            {open.length > 0 && (
                <small className="text-ink-faint">
                    Nothing is saved until you {isNew ? "create" : "apply"} it.
                </small>
            )}
        </section>
    )
}
