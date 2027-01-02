import type { AIUsageCallsRow } from "@kam/api"
import { useState } from "react"
import {
    DialogDescription,
    DialogTitle,
    DialogHeader,
    DialogBody,
    Tooltip,
    TooltipContent,
    TooltipTrigger,
    cn,
} from "@kam/ui"
import { KeyRound } from "@kam/ui/icons"
import { EffortIcon, ProviderMark, effortName } from "../../../../shared/components/ModelSelect"
import { dayOnly, fullText, timeText } from "../../../../shared/lib/dates"
import { Popup } from "../Kit/Dialog"
import { count, dollars, failures, nameOf } from "../PilotSettings/providers"

const seconds = (ms: number | null) => (ms == null ? "–" : (ms / 1000).toFixed(1) + " s")
const number = (n: number | null) => (n == null ? "–" : count(n))

const note = "block text-xs text-ink-faint"

const badge =
    "inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap"

/** Done in green, stopped in grey, failed in red; a failure opens what is known of it. */
function Outcome({ call, open }: { call: AIUsageCallsRow; open: () => void }) {
    if (call.status === "done")
        return (
            <span className={cn(badge, "bg-green-500/10 text-green-700 dark:text-green-400")}>
                Done
            </span>
        )
    if (call.status === "stopped")
        return <span className={cn(badge, "bg-hover text-ink-faint")}>Stopped</span>
    return (
        <button
            type="button"
            onClick={open}
            className={cn(
                badge,
                "bg-red-500/10 text-red-700 hover:bg-red-500/20 dark:text-red-400",
            )}
        >
            Failed
        </button>
    )
}

function Failure({ call }: { call: AIUsageCallsRow }) {
    const why = failures[call.failure as keyof typeof failures]
    return (
        <>
            <DialogHeader>
                <DialogTitle>The call failed</DialogTitle>
                <DialogDescription>
                    {call.modelName} through {call.account || "a removed account"} of{" "}
                    {nameOf(call.provider)}
                    {call.createdAt && ", " + fullText(call.createdAt)}.
                </DialogDescription>
            </DialogHeader>
            <DialogBody>
                {why && <p>{why}</p>}
                <div className="grid gap-1">
                    <strong className="font-medium">What the provider said</strong>
                    <p className="rounded-md bg-hover/50 px-3 py-2 font-mono text-xs wrap-anywhere">
                        {call.failureDetail || "Nothing more is known."}
                    </p>
                    {!why && (
                        <small>
                            When a provider refuses the request itself, only its status and request
                            number are kept, because its words can quote what someone wrote.
                        </small>
                    )}
                </div>
            </DialogBody>
        </>
    )
}

/** The newest calls, one row each. */
export function Calls({ calls }: { calls: AIUsageCallsRow[] }) {
    const [shown, setShown] = useState<AIUsageCallsRow | null>(null)
    return (
        <section aria-labelledby="usage-calls" className="grid gap-2">
            <h3 id="usage-calls" className="font-semibold">
                Newest calls
            </h3>
            <div className="overflow-x-auto">
                <table className="w-full min-w-134 table-fixed">
                    <colgroup>
                        <col className="w-18" />
                        <col />
                        <col className="w-20" />
                        <col className="w-28" />
                        <col className="w-14" />
                        <col className="w-18" />
                    </colgroup>
                    <thead>
                        <tr className="border-b text-left text-ink-faint">
                            <th className="py-1 font-normal">When</th>
                            <th className="py-1 font-normal">Model</th>
                            <th className="py-1 font-normal">Outcome</th>
                            <th className="py-1 text-right font-normal">Tokens in → out</th>
                            <th className="py-1 text-right font-normal">Tools</th>
                            <th className="py-1 text-right font-normal">Cost</th>
                        </tr>
                    </thead>
                    <tbody>
                        {calls.map((one) => (
                            <tr key={one.id} className="border-b border-line align-top">
                                <td
                                    className="py-1.5"
                                    title={one.createdAt ? fullText(one.createdAt) : undefined}
                                >
                                    {one.createdAt && (
                                        <>
                                            {timeText(one.createdAt)}
                                            <small className={note}>{dayOnly(one.createdAt)}</small>
                                        </>
                                    )}
                                </td>
                                <td className="py-1.5 pr-3">
                                    <span className="flex min-w-0 items-center gap-2">
                                        <ProviderMark provider={one.provider} />
                                        <span className="truncate" title={one.model}>
                                            {one.modelName}
                                        </span>
                                    </span>
                                    <small className={cn(note, "flex flex-wrap gap-x-2 pl-5.5")}>
                                        <span className="inline-flex items-center gap-1">
                                            <KeyRound aria-hidden className="size-3 shrink-0" />
                                            <span className="sr-only">Account: </span>
                                            {one.account || "A removed account"}
                                        </span>
                                        {one.effort && (
                                            <span className="inline-flex items-center gap-1">
                                                <EffortIcon level={one.effort} />
                                                <span className="sr-only">Effort: </span>
                                                {effortName(one.effort)}
                                            </span>
                                        )}
                                    </small>
                                </td>
                                <td className="py-1.5">
                                    <Outcome call={one} open={() => setShown(one)} />
                                </td>
                                <td className="py-1.5 text-right tabular-nums">
                                    {one.inputTokens == null && one.outputTokens == null
                                        ? "–"
                                        : number(one.inputTokens) +
                                          " → " +
                                          number(one.outputTokens)}
                                </td>
                                <td className="py-1.5 text-right tabular-nums">
                                    <ToolCalls call={one} />
                                </td>
                                <td className="py-1.5 text-right tabular-nums">
                                    {one.cost == null ? "–" : dollars(one.cost)}
                                    <small className={note}>{seconds(one.durationMs)}</small>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Popup value={shown} onClose={() => setShown(null)}>
                {(call) => <Failure call={call} />}
            </Popup>
        </section>
    )
}

/** How many tools the provider ran for a call, such as web searches; pointing at the number names them. */
function ToolCalls({ call }: { call: { webSearches: number; webFetches: number } }) {
    const used: [string, number][] = (
        [
            ["Web search", call.webSearches],
            ["Web page read", call.webFetches],
        ] as [string, number][]
    ).filter(([, calls]) => calls > 0)
    if (!used.length) return <span className="text-ink-faint">–</span>
    const all = used.map(([name, calls]) => name + ": " + calls).join(", ")
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <button
                        type="button"
                        aria-label={all}
                        className="cursor-default tabular-nums underline decoration-dotted underline-offset-2"
                    />
                }
            >
                {used.reduce((sum, [, calls]) => sum + calls, 0)}
            </TooltipTrigger>
            <TooltipContent className="flex-col items-start gap-0.5">
                {used.map(([name, calls]) => (
                    <span key={name}>
                        {name}: {calls}
                    </span>
                ))}
            </TooltipContent>
        </Tooltip>
    )
}
