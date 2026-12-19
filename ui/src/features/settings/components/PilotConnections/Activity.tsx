import type { ToolCall } from "@kam/api"
import { useInfiniteQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { toolCallsOptions } from "../../../../shared/api/hooks/pilot"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fullText } from "../../../../shared/lib/dates"
import { StatusIcon, type Tone } from "../../SettingsParts"

const outcomes: Record<ToolCall["outcome"], [Tone, string]> = {
    allowed: ["ok", "Allowed"],
    refused: ["off", "Refused"],
    failed: ["failed", "Failed"],
}

/** Every call that Pilot made to a tool of another service, and every one it was refused. */
export function Activity() {
    const calls = useInfiniteQuery(toolCallsOptions())
    if (calls.isPending) return <p className="text-muted">Loading…</p>
    if (calls.isError) return <ErrorText error={calls.error} />
    const items = calls.data.pages.flatMap((page) => page.items)
    if (!items.length)
        return (
            <p>
                No calls yet. Each time Pilot uses a tool of another service, or may not, it shows
                here.
            </p>
        )
    return (
        <div className="grid gap-3">
            <small className="text-xs text-muted">
                Who asked, which tool, and what came of it. What was sent and answered is never
                kept.
            </small>
            <ul
                aria-label="Calls"
                className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel"
            >
                {items.map((call) => {
                    const [tone, label] = outcomes[call.outcome]
                    return (
                        <li key={call.id} className="flex items-center gap-3 px-3 py-2">
                            <span className="grid min-w-0 flex-1">
                                <strong className="truncate">
                                    {call.connectionName} · {call.toolTitle || call.tool}
                                </strong>
                                <small className="text-xs text-muted">
                                    {call.personName || "A removed person"} · {fullText(call.at)}
                                </small>
                            </span>
                            <StatusIcon tone={tone} label={label} />
                        </li>
                    )
                })}
            </ul>
            {calls.hasNextPage && (
                <Button
                    variant="outline"
                    className="justify-self-start"
                    disabled={calls.isFetchingNextPage}
                    onClick={() => calls.fetchNextPage()}
                >
                    {calls.isFetchingNextPage ? "Loading…" : "Show older"}
                </Button>
            )}
        </div>
    )
}
