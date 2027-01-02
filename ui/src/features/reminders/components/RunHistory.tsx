import type { Run } from "@kam/api"
import { Button } from "@kam/ui"
import { useInfiniteQuery } from "@tanstack/react-query"
import { reminderRunsOptions } from "../../../shared/api/hooks/reminders"
import { ErrorText } from "../../../shared/components/ErrorText"
import { LoadingRows } from "../../../shared/components/Loading"
import { LongText } from "../../../shared/components/LongText"
import { fullText } from "../../../shared/lib/dates"
import { StatusIcon, type Tone } from "../../settings/SettingsParts"

export const tones: Record<string, [Tone, string]> = {
    running: ["waiting", "Running"],
    sent: ["ok", "Sent"],
    skipped: ["off", "Skipped"],
    failed: ["failed", "Failed"],
}

export const dollars = (cost: number) => "$" + cost.toFixed(cost < 0.01 ? 4 : 2)

function RunLine({ run, chatId }: { run: Run; chatId?: string | null }) {
    const [tone, label] = tones[run.status]
    return (
        <li className="grid gap-1 py-2">
            <span className="flex items-center gap-2 text-xs text-ink-faint">
                <StatusIcon tone={tone} label={label} size={14} />
                <time dateTime={run.dueAt}>{fullText(run.dueAt)}</time>
                {run.cost > 0 && <span>· {dollars(run.cost)}</span>}
            </span>
            {run.status === "sent" ? (
                <div>
                    <LongText text={run.body} chatId={chatId} />
                    {run.reason && <p className="mt-1 text-xs text-ink-faint">{run.reason}</p>}
                </div>
            ) : (
                <p className="text-sm text-ink-faint">{run.reason || run.body}</p>
            )}
        </li>
    )
}

/** What each run sent, the newest first. */
export function RunHistory({
    workspace,
    reminder,
    chatId,
}: {
    workspace: string
    reminder: string
    chatId?: string | null
}) {
    const runs = useInfiniteQuery(reminderRunsOptions(workspace, reminder))
    if (runs.isPending) return <LoadingRows label="Loading runs" />
    if (runs.error) return <ErrorText error={runs.error} />
    const items = runs.data.pages.flatMap((page) => page.items)
    if (!items.length) return <p className="text-sm text-ink-faint">It has not run yet.</p>
    return (
        <div>
            <ol className="divide-y divide-line" aria-label="Runs">
                {items.map((run) => (
                    <RunLine key={run.id} run={run} chatId={chatId} />
                ))}
            </ol>
            {runs.hasNextPage && (
                <Button
                    variant="outline"
                    size="sm"
                    disabled={runs.isFetchingNextPage}
                    onClick={() => void runs.fetchNextPage()}
                >
                    Older runs
                </Button>
            )}
        </div>
    )
}
