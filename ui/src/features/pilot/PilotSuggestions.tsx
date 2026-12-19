import { useQuery } from "@tanstack/react-query"
import { Button, Spinner } from "@kam/ui"
import { listSuggestionsOptions } from "../../shared/api/hooks/pilot"
import { ErrorText } from "../../shared/components/ErrorText"
import { useSuggestions } from "./hooks/useSuggestions"
import { SuggestionRow } from "./SuggestionRow"

/** Every card of one chat, for an answer that Pilot wrote in a comment. */
export function ChatSuggestions({ workspace, chat }: { workspace: string; chat: string }) {
    const all = useQuery(listSuggestionsOptions(workspace, chat))
    return [...new Set(all.data?.map((row) => row.call))].map((request) => (
        <Suggestions key={request} workspace={workspace} chat={chat} request={request} />
    ))
}

/** The card for one request from Pilot. It is drawn from what kam stored, which is exactly what Apply saves. */
export function Suggestions({
    workspace,
    chat,
    request,
}: {
    workspace: string
    chat: string
    request: string
}) {
    const { all, rows, ticked, problems, decide, tick, decideOn, refresh } = useSuggestions(
        workspace,
        chat,
        request,
    )
    const open = rows.filter((row) => row.status === "open" && ticked(row).length)
    if (all.error) return <ErrorText error={all.error} />
    if (!rows.length)
        return (
            <p className="text-sm text-muted" role="status">
                {all.isFetching
                    ? "Loading suggestions…"
                    : "These suggestions are no longer available."}
            </p>
        )
    const isNew = rows[0].new
    return (
        <section
            className="grid w-full gap-2.5 rounded-xl border border-line bg-panel px-3.5 py-3 text-[13px]"
            aria-label="Suggestions"
        >
            <header className="flex flex-wrap items-center justify-between gap-x-2.5 gap-y-1.5">
                <h3 className="font-semibold">
                    {isNew ? "New work in " + rows[0].projectName : "Suggested changes"}
                </h3>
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
                        chat={chat}
                        problem={problems[row.id]}
                        busy={decide.isPending}
                        ticked={ticked(row)}
                        tick={(index) => tick(row, index)}
                        decide={decideOn}
                        refresh={refresh}
                    />
                ))}
            </ul>
            <ErrorText error={decide.error} />
            {open.length > 0 && (
                <small className="text-muted">
                    Nothing is saved until you {isNew ? "create" : "apply"} it.
                </small>
            )}
        </section>
    )
}
